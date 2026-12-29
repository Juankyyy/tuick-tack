package tray

import (
	"errors"
	"fmt"
	"log"
	"sync/atomic"
	"unsafe"

	"fyne.io/systray"
	"golang.org/x/sys/windows"

	"tuick-tack/internal/config"
	"tuick-tack/internal/duration"
	"tuick-tack/internal/engine"
	uicopy "tuick-tack/internal/tui/copy"
)

func init() {
	newCompactTooltip = bindWindowsTooltip
}

// The pinned fyne.io/systray Windows backend owns the icon but does not expose
// its HWND or hover callbacks. Adapt its same-process window here, keeping all
// icon and click handling in systray. Recheck this contract when bumping it.
const (
	trayIconID         = 100
	trayIconMessage    = 0x0401 // WM_USER + 1
	trayTooltipRefresh = 0x8041 // private WM_APP message
	trayHoverTimer     = 1      // No other timer runs on the systray HWND.
)

var (
	trayFindWindow        = menuUser32.NewProc("FindWindowExW")
	trayWindowProcess     = menuUser32.NewProc("GetWindowThreadProcessId")
	trayGetWindowProc     = menuUser32.NewProc("GetWindowLongPtrW")
	traySetWindowProc     = menuUser32.NewProc("SetWindowLongPtrW")
	trayCallWindowProc    = menuUser32.NewProc("CallWindowProcW")
	trayRegisterMessage   = menuUser32.NewProc("RegisterWindowMessageW")
	trayShell             = windows.NewLazySystemDLL("shell32.dll")
	trayGetIconRect       = trayShell.NewProc("Shell_NotifyIconGetRect")
	trayGetPhysicalCursor = menuUser32.NewProc("GetPhysicalCursorPos")
	trayWindowAtCursor    = menuUser32.NewProc("WindowFromPhysicalPoint")
	trayKillTimer         = menuUser32.NewProc("KillTimer")
	trayTooltipProc       = windows.NewCallback(trayTooltipWindowProc)
	trayTooltipController atomic.Pointer[windowsTooltip]
)

type trayIconIdentifier struct {
	size   uint32
	window uintptr
	id     uint32
	guid   windows.GUID
}

// State below is owned by the systray window thread after installation.
type windowsTooltip struct {
	window, original, taskbarCreated uintptr
	actions                          Actions
	logger                           *log.Logger
	mode, nativeText                 string
	custom, failed, nativeSet        bool
	opened                           bool
	hover                            trayHover
	popup                            *trayTooltipPopup
}

type trayHover struct {
	surface uintptr
	anchor  menuRect
}

func (h trayHover) contains(surface uintptr, point menuPoint) bool {
	return h.surface != 0 && h.surface == surface &&
		point.x >= h.anchor.left && point.x < h.anchor.right &&
		point.y >= h.anchor.top && point.y < h.anchor.bottom
}

func bindWindowsTooltip(actions Actions, logger *log.Logger) func(engine.State) {
	fallback := func(reason error) func(engine.State) {
		logger.Printf("tray tooltip: using native tooltip: %v", reason)
		return func(st engine.State) { systray.SetTooltip(tooltipContent(st).native) }
	}
	if trayGetWindowProc.Find() != nil {
		// Win32 exposes the non-Ptr entry points on 32-bit Windows.
		trayGetWindowProc = menuUser32.NewProc("GetWindowLongW")
		traySetWindowProc = menuUser32.NewProc("SetWindowLongW")
	}
	class := windows.StringToUTF16Ptr("SystrayClass")
	var window uintptr
	for {
		window, _, _ = trayFindWindow.Call(0, window, uintptr(unsafe.Pointer(class)), 0)
		if window == 0 {
			return fallback(errors.New("systray window not found in this process"))
		}
		var pid uint32
		trayWindowProcess.Call(window, uintptr(unsafe.Pointer(&pid)))
		if pid == windows.GetCurrentProcessId() {
			break
		}
	}
	const wndProcIndex = ^uintptr(3) // GWLP_WNDPROC (-4)
	original, _, err := trayGetWindowProc.Call(window, wndProcIndex)
	if original == 0 {
		return fallback(fmt.Errorf("read systray window procedure: %w", err))
	}
	message, _, _ := trayRegisterMessage.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("TaskbarCreated"))))
	controller := &windowsTooltip{window: window, original: original, taskbarCreated: message, actions: actions, logger: logger}
	// Publish the old procedure before installing the callback: onReady runs
	// off the owner thread and that thread may already be dispatching messages.
	trayTooltipController.Store(controller)
	if old, _, err := traySetWindowProc.Call(window, wndProcIndex, trayTooltipProc); old == 0 {
		trayTooltipController.Store(nil)
		return fallback(fmt.Errorf("attach to systray window: %w", err))
	}
	return func(engine.State) { menuPostMessage.Call(window, trayTooltipRefresh, 0, 0) }
}

func trayTooltipWindowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	t := trayTooltipController.Load()
	switch message {
	case trayTooltipRefresh:
		t.refresh()
		return 0
	case 0x0113: // WM_TIMER
		if wParam == trayHoverTimer {
			t.checkHover()
			return 0
		}
	case trayIconMessage:
		switch lParam {
		case 0x0200: // WM_MOUSEMOVE
			if t.custom {
				t.beginHover()
			}
		case 0x0201, 0x0202, 0x0204, 0x0205: // Left/right mouse down/up
			t.endHover()
		}
	case 0x001A: // WM_SETTINGCHANGE (including High Contrast)
		t.endHover()
		// Don't send a synchronous shell update while handling a broadcast.
		menuPostMessage.Call(hwnd, trayTooltipRefresh, 0, 0)
	case 0x007E: // WM_DISPLAYCHANGE
		t.endHover()
	case 0x0082: // WM_NCDESTROY
		t.endHover()
	}
	result, _, _ := trayCallWindowProc.Call(t.original, hwnd, uintptr(message), wParam, lParam)
	if message != 0 && uintptr(message) == t.taskbarCreated {
		t.endHover()
		t.nativeSet, t.failed, t.opened = false, false, false
		menuPostMessage.Call(hwnd, trayTooltipRefresh, 0, 0)
	}
	if message == 0x0082 {
		trayTooltipController.Store(nil)
	}
	return result
}

func (t *windowsTooltip) refresh() {
	mode := t.actions.Config().TrayTooltip
	modeChanged := mode != t.mode
	if modeChanged {
		t.endHover()
		t.mode, t.failed, t.opened = mode, false, false
		t.logger.Printf("tray tooltip: selected %s", mode)
	}
	personalized := mode == config.TrayTooltipCompact || mode == config.TrayTooltipDetailed
	highContrast := personalized && !t.failed && systemHighContrast()
	if highContrast && (modeChanged || t.custom || !t.nativeSet) {
		t.logger.Printf("tray tooltip: using native tooltip in high contrast")
	}
	t.custom = personalized && !t.failed && !highContrast
	content := tooltipContent(t.actions.Snapshot())
	if !t.custom {
		t.endHover()
		t.writeNative(content.native)
	} else if t.popup != nil && !t.popup.update(content) {
		t.useNative(errors.New("resize the custom popup"))
	} else {
		// Let systray store the blank tip in the icon data it also uses on
		// icon changes and Explorer restarts. Keep its original callback
		// version, including mouse movement and all click behavior.
		t.writeNative("")
	}
}

func (t *windowsTooltip) writeNative(text string) {
	if !t.nativeSet || text != t.nativeText {
		systray.SetTooltip(text)
		t.nativeSet, t.nativeText = true, text
	}
}

func (t *windowsTooltip) beginHover() {
	point, surface := trayPointer()
	if surface == 0 || t.hover.contains(surface, point) {
		return
	}
	t.endHover()
	t.hover = trayIconHover(t.window, point, surface)
	if timer, _, err := menuSetTimer.Call(t.window, trayHoverTimer, 400, 0); timer == 0 {
		t.useNative(fmt.Errorf("start hover timer: %w", err))
	}
}

func (t *windowsTooltip) checkHover() {
	point, surface := trayPointer()
	if !t.hover.contains(surface, point) {
		t.endHover()
		return
	}
	if t.popup != nil {
		return
	}
	popup, err := openTrayTooltipPopup(t.window, t.mode, t.hover.anchor, tooltipContent(t.actions.Snapshot()))
	if err != nil {
		t.useNative(err)
		return
	}
	t.popup = popup
	if timer, _, err := menuSetTimer.Call(t.window, trayHoverTimer, 100, 0); timer == 0 {
		t.useNative(fmt.Errorf("track visible hover: %w", err))
		return
	}
	if !t.opened {
		t.logger.Printf("tray tooltip: opened %s popup", t.mode)
		t.opened = true
	}
}

func (t *windowsTooltip) endHover() {
	if t.hover.surface != 0 {
		trayKillTimer.Call(t.window, trayHoverTimer)
		t.hover = trayHover{}
	}
	if t.popup != nil {
		t.popup.close()
		t.popup = nil
	}
}

func (t *windowsTooltip) useNative(err error) {
	t.logger.Printf("tray tooltip: %s failed, using native tooltip: %v", t.mode, err)
	t.endHover()
	t.failed = true
	t.refresh()
}

func trayPointer() (menuPoint, uintptr) {
	var point menuPoint
	if ok, _, _ := trayGetPhysicalCursor.Call(uintptr(unsafe.Pointer(&point))); ok == 0 {
		return point, 0
	}
	x, y := uint32(point.x), uint32(point.y)
	var surface uintptr
	if unsafe.Sizeof(uintptr(0)) == 8 {
		surface, _, _ = trayWindowAtCursor.Call(uintptr(uint64(y)<<32 | uint64(x)))
	} else {
		surface, _, _ = trayWindowAtCursor.Call(uintptr(x), uintptr(y))
	}
	return point, surface
}

func trayIconHover(owner uintptr, point menuPoint, surface uintptr) trayHover {
	if previous := trayPerMonitorDPI(); previous != 0 {
		defer menuSetThreadDPI.Call(previous)
	}
	id := trayIconIdentifier{window: owner, id: trayIconID}
	id.size = uint32(unsafe.Sizeof(id))
	hover := trayHover{surface: surface}
	result, _, _ := trayGetIconRect.Call(uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&hover.anchor)))
	if int32(result) < 0 || !hover.contains(surface, point) {
		// Overflow implementations may report the chevron or no rectangle.
		// WM_MOUSEMOVE identifies the hovered icon; use a small cursor anchor.
		const radius = 3
		hover.anchor = menuRect{point.x - radius, point.y - radius, point.x + radius + 1, point.y + radius + 1}
	}
	return hover
}

type trayTooltipContent struct {
	native, primary, status, context string
	progress                         int
	state                            engine.Status
	hasProgress                      bool
}

func tooltipContent(st engine.State) trayTooltipContent {
	c := trayTooltipContent{state: st.Status}
	total := duration.Short(st.Duration)
	switch st.Status {
	case engine.Running, engine.Paused:
		c.primary = duration.Format(st.Remaining)
		c.status = uicopy.T(uicopy.TrayHoverRunning)
		c.native = uicopy.T(uicopy.TrayHoverLeft, c.primary)
		c.context = uicopy.T(uicopy.TrayHoverTotal, total)
		if st.Status == engine.Paused {
			c.status = uicopy.T(uicopy.TrayHoverPaused)
			c.native = uicopy.T(uicopy.TrayHoverStatusLine, c.primary, c.status)
		} else if !st.EndAt.IsZero() {
			c.context = uicopy.T(uicopy.TrayHoverEnds, c.context, st.EndAt.Local().Format("15:04"))
		}
		if st.Duration > 0 {
			c.hasProgress = true
			fraction := 1 - float64(st.Remaining)/float64(st.Duration)
			c.progress = int(100 * min(1, max(0, fraction)))
		}
	case engine.Finished:
		c.primary = uicopy.T(uicopy.TrayHoverDone)
		c.status = uicopy.T(uicopy.TrayHoverFinished)
		c.native = c.primary
		c.context = uicopy.T(uicopy.TrayHoverCompleted, total)
		c.progress, c.hasProgress = 100, true
	default:
		c.primary = uicopy.T(uicopy.TrayHoverReady)
		c.native = c.primary
	}
	return c
}

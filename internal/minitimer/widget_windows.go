//go:build windows

package minitimer

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"tuick-tack/internal/buildinfo"
	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/copy"
	"tuick-tack/internal/tui/theme"
)

const (
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmPaint         = 0x000F
	wmEraseBkgnd    = 0x0014
	wmMouseMove     = 0x0200
	wmTimer         = 0x0113
	wmLButtonUp     = 0x0202
	wmRButtonUp     = 0x0205
	wmMouseLeave    = 0x02A3
	wmDisplayChange = 0x007E
	wmSettingChange = 0x001A
	wmDPIChanged    = 0x02E0
	wmDWMChanged    = 0x031E // WM_DWMCOMPOSITIONCHANGED
	wmNull          = 0x0000

	wsPopup        = 0x80000000
	wsExToolWindow = 0x00000080
	wsExTopmost    = 0x00000008
	wsExNoActivate = 0x08000000
	wsExLayered    = 0x00080000

	swShowNoActivate = 4
	swHide           = 0

	lwaAlpha = 0x00000002

	spiGetClientAreaAnimation = 0x1042

	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpNoZOrder   = 0x0004
	swpNoActivate = 0x0010
	swpNoOwnerZ   = 0x0200

	mfString    = 0x00000000
	mfGrayed    = 0x00000001
	mfSeparator = 0x00000800

	tpmRightButton = 0x0002
	tpmNoNotify    = 0x0080
	tpmReturnCmd   = 0x0100

	timerID        = 1
	timerInterval  = 250
	burstInterval  = 33
	fadeInterval   = 16
	pollInterval   = 500 * time.Millisecond
	hideAfterClick = 1500 * time.Millisecond

	monitorDefaultToNull = 0
	monitorInfoPrimary   = 1
	dcBrush              = 18
	nullPen              = 8
	idcHand              = 32649
	tmeLeave             = 0x00000002

	menuOpenID  = 1
	menuPauseID = 2
	menuStopID  = 3
	menuHideID  = 4
	menuSepID   = 0

	dpiFallback = 96
	widgetClass = "TuickTackMiniTimer"

	consoleWindowClass  = "ConsoleWindowClass"
	terminalWindowClass = "CASCADIA_HOSTING_WINDOW_CLASS"

	processQueryLimitedInformation = 0x1000

	srcCopy = 0x00CC0020
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	shcore   = windows.NewLazySystemDLL("shcore.dll")

	procRegisterClassExW             = user32.NewProc("RegisterClassExW")
	procCreateWindowExW              = user32.NewProc("CreateWindowExW")
	procDefWindowProcW               = user32.NewProc("DefWindowProcW")
	procDestroyWindow                = user32.NewProc("DestroyWindow")
	procShowWindow                   = user32.NewProc("ShowWindow")
	procSetWindowPos                 = user32.NewProc("SetWindowPos")
	procGetMessageW                  = user32.NewProc("GetMessageW")
	procTranslateMessage             = user32.NewProc("TranslateMessage")
	procDispatchMessageW             = user32.NewProc("DispatchMessageW")
	procPostMessageW                 = user32.NewProc("PostMessageW")
	procPostQuitMessage              = user32.NewProc("PostQuitMessage")
	procSetTimer                     = user32.NewProc("SetTimer")
	procKillTimer                    = user32.NewProc("KillTimer")
	procInvalidateRect               = user32.NewProc("InvalidateRect")
	procBeginPaint                   = user32.NewProc("BeginPaint")
	procEndPaint                     = user32.NewProc("EndPaint")
	procGetClientRect                = user32.NewProc("GetClientRect")
	procGetWindowRect                = user32.NewProc("GetWindowRect")
	procGetWindowTextW               = user32.NewProc("GetWindowTextW")
	procFindWindowW                  = user32.NewProc("FindWindowW")
	procFindWindowExW                = user32.NewProc("FindWindowExW")
	procIsWindowVisible              = user32.NewProc("IsWindowVisible")
	procIsIconic                     = user32.NewProc("IsIconic")
	procIsZoomed                     = user32.NewProc("IsZoomed")
	procGetCursorPos                 = user32.NewProc("GetCursorPos")
	procLoadCursorW                  = user32.NewProc("LoadCursorW")
	procTrackMouseEvent              = user32.NewProc("TrackMouseEvent")
	procMonitorFromWindow            = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW              = user32.NewProc("GetMonitorInfoW")
	procCreatePopupMenu              = user32.NewProc("CreatePopupMenu")
	procAppendMenuW                  = user32.NewProc("AppendMenuW")
	procDestroyMenu                  = user32.NewProc("DestroyMenu")
	procTrackPopupMenu               = user32.NewProc("TrackPopupMenu")
	procSetForegroundWindow          = user32.NewProc("SetForegroundWindow")
	procGetDpiForWindow              = user32.NewProc("GetDpiForWindow")
	procGetDpiForSystem              = user32.NewProc("GetDpiForSystem")
	procSetThreadDpiAwarenessContext = user32.NewProc("SetThreadDpiAwarenessContext")
	procFillRect                     = user32.NewProc("FillRect")
	procSetWindowRgn                 = user32.NewProc("SetWindowRgn")
	procSetLayeredWindowAttributes   = user32.NewProc("SetLayeredWindowAttributes")
	procGetLayeredWindowAttributes   = user32.NewProc("GetLayeredWindowAttributes")
	procSystemParametersInfoW        = user32.NewProc("SystemParametersInfoW")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")

	procGetStockObject  = gdi32.NewProc("GetStockObject")
	procSetDCBrushColor = gdi32.NewProc("SetDCBrushColor")

	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
	procBitBlt                 = gdi32.NewProc("BitBlt")
	procGdiFlush               = gdi32.NewProc("GdiFlush")
	procCreateRoundRectRgn     = gdi32.NewProc("CreateRoundRectRgn")
	procRoundRect              = gdi32.NewProc("RoundRect")

	procSHQueryUserNotificationState = shell32.NewProc("SHQueryUserNotificationState")
	procSHAppBarMessage              = shell32.NewProc("SHAppBarMessage")
	procDwmGetWindowAttribute        = dwmapi.NewProc("DwmGetWindowAttribute")
	procGetScaleFactorForMonitor     = shcore.NewProc("GetScaleFactorForMonitor")
)

// Widget is the taskbar overlay. All window state is owned by the goroutine
// that calls Run; Close only posts a message.
type Widget struct {
	actions Actions
	logger  *log.Logger

	mu         sync.Mutex
	hwnd       windows.Handle
	closed     bool
	done       chan struct{}
	closeOnce  sync.Once
	finishOnce sync.Once

	// Owned by the message-loop goroutine.
	layout         Layout
	haveLayout     bool
	visible        bool
	pace           uintptr
	fade           fadeState
	animations     bool
	alpha          uint8
	alphaSet       bool
	acrylic        bool
	acrylicTried   bool
	hover          bool
	hoverFade      fadeState
	placed         rect // widget bounds used for the last placement
	dockSlide      dockSlide
	menuOpen       bool
	hiddenUntil    time.Time
	finishWin      finishWindow
	desktop        desktopInfo
	enumWindow     uintptr
	windows        []desktopWindow
	dockWindows    []dockWindow
	rustyProcesses map[uint32]bool
	tray           trayInfo
	envAt          time.Time

	// Off-screen frame reused between paints; see frameDC/releaseFrame.
	memDC     windows.Handle
	memBMP    windows.Handle
	memOld    windows.Handle
	memW      int
	memH      int
	memPixels []uint32 // only set for the premultiplied acrylic frame
}

type point struct {
	X, Y int32
}

type rect struct {
	Left, Top, Right, Bottom int32
}

type msg struct {
	Hwnd     windows.HWND
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       point
	LPrivate uint32
}

// trackMouseEvent mirrors TRACKMOUSEEVENT for WM_MOUSELEAVE tracking.
type trackMouseEvent struct {
	Size      uint32
	Flags     uint32
	HwndTrack windows.Handle
	HoverTime uint32
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

type paintStruct struct {
	Hdc       windows.Handle
	Erase     int32
	Paint     rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

type appBarData struct {
	Size            uint32
	Hwnd            windows.Handle
	CallbackMessage uint32
	Edge            uint32
	Rect            rect
	LParam          uintptr
}

// New returns a widget bound to the daemon actions. Run creates the window.
func New(actions Actions) *Widget {
	return &Widget{actions: actions, done: make(chan struct{})}
}

// SetLogger routes widget errors to the daemon log. Call before Run.
func (w *Widget) SetLogger(logger *log.Logger) { w.logger = logger }

// Supported reports whether this build draws the taskbar widget.
func Supported() bool { return true }

func (w *Widget) logf(format string, args ...any) {
	if w.logger != nil {
		w.logger.Printf(format, args...)
		return
	}
	log.Printf(format, args...)
}

// Run creates the popup and blocks on its message loop. The Win32 window must
// live on one OS thread, so this goroutine locks itself before creating it.
func (w *Widget) Run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer perMonitorDPI()()

	if w.actions == nil {
		w.finish()
		return
	}
	if w.isClosed() {
		w.finish()
		return
	}
	if err := w.create(); err != nil {
		w.logf("mini timer: %v", err)
		w.finish()
		return
	}
	w.messageLoop()
	w.finish()
}

// Close asks the message loop to exit and waits briefly for it. It is safe from
// any goroutine and safe to call twice.
func (w *Widget) Close() {
	w.closeOnce.Do(func() {
		w.mu.Lock()
		w.closed = true
		hwnd := w.hwnd
		w.mu.Unlock()
		if hwnd != 0 {
			procPostMessageW.Call(uintptr(hwnd), wmClose, 0, 0)
		}
		select {
		case <-w.done:
		case <-time.After(2 * time.Second):
		}
	})
}

func (w *Widget) isClosed() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.closed
}

func (w *Widget) finish() {
	w.finishOnce.Do(func() { close(w.done) })
}

func (w *Widget) create() error {
	module, _, _ := procGetModuleHandleW.Call(0)
	if module == 0 {
		return fmt.Errorf("GetModuleHandleW failed")
	}
	className, err := windows.UTF16PtrFromString(widgetClass)
	if err != nil {
		return err
	}
	windowName, err := windows.UTF16PtrFromString("Tuick-Tack mini timer")
	if err != nil {
		return err
	}
	cursor, _, _ := procLoadCursorW.Call(0, idcHand)
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		Style:     0x0002 | 0x0001, // CS_HREDRAW | CS_VREDRAW
		WndProc:   windows.NewCallback(w.wndProc),
		Instance:  windows.Handle(module),
		Cursor:    windows.Handle(cursor),
		ClassName: className,
	}
	atom, _, regErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	_ = atom // already-exists is fine; CreateWindowEx below reports a real failure

	hwnd, _, createErr := procCreateWindowExW.Call(
		wsExToolWindow|wsExTopmost|wsExNoActivate|wsExLayered,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windowName)),
		wsPopup,
		0, 0, 0, 0,
		0, 0, module, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW: %v (register: %v)", createErr, regErr)
	}

	w.mu.Lock()
	w.hwnd = windows.Handle(hwnd)
	closed := w.closed
	w.mu.Unlock()

	w.animations = systemAnimations()
	w.enumWindow = windows.NewCallback(w.collectWindow)
	if !w.setAlpha(0) {
		w.logf("mini timer: SetLayeredWindowAttributes failed")
	}
	procSetTimer.Call(hwnd, timerID, timerInterval, 0)
	w.pace = timerInterval
	if closed {
		procPostMessageW.Call(hwnd, wmClose, 0, 0)
		return nil
	}
	w.tick()
	return nil
}

func (w *Widget) messageLoop() {
	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		switch int32(r) {
		case -1:
			return
		case 0:
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func (w *Widget) wndProc(hwnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
		if hdc != 0 {
			w.paint(windows.Handle(hdc))
			procEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
		}
		return 0
	case wmEraseBkgnd:
		return 1
	case wmTimer:
		w.tick()
		return 0
	case wmMouseMove:
		if !w.hover {
			w.hover = true
			w.setHover(true, time.Now())
			w.trackLeave()
			procInvalidateRect.Call(uintptr(hwnd), 0, 0)
		}
		return 0
	case wmMouseLeave:
		if w.hover {
			w.hover = false
			w.setHover(false, time.Now())
			procInvalidateRect.Call(uintptr(hwnd), 0, 0)
		}
		return 0
	case wmLButtonUp:
		w.leftClick()
		return 0
	case wmRButtonUp:
		w.rightClick()
		return 0
	case wmClose:
		procDestroyWindow.Call(uintptr(hwnd))
		return 0
	case wmDestroy:
		procKillTimer.Call(uintptr(hwnd), timerID)
		w.releaseFrame()
		procPostQuitMessage.Call(0)
		return 0
	case wmDPIChanged:
		// SetWindowPos can send this synchronously during a monitor switch.
		// The next tick reconciles the layout without re-entering placement.
		w.haveLayout = false
		return 0
	case wmDisplayChange, wmSettingChange, wmDWMChanged:
		if message == wmSettingChange {
			w.refreshAnimations()
		}
		w.acrylicTried = false
		w.envAt = time.Time{}
		w.haveLayout = false
		w.tick()
		return 0
	default:
		return defWindowProc(hwnd, message, wParam, lParam)
	}
}

func defWindowProc(hwnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(message), wParam, lParam)
	return r
}

func (w *Widget) tick() {
	if w.hwnd == 0 || w.menuOpen {
		return
	}
	now := time.Now()
	st := w.actions.Snapshot()
	cfg := w.actions.Config()
	settings := cfg.MiniTimerSettings()
	probeInterval := pollInterval
	if w.visible && w.tray.dock != nil && settings.Enabled && st.Status != engine.Idle {
		probeInterval = dockPollInterval * time.Millisecond
	}
	probed := w.envAt.IsZero() || now.Sub(w.envAt) >= probeInterval
	if probed {
		w.desktop = w.probeDesktop()
		w.envAt = now
	}

	w.finishWin.observe(st, now)
	target := w.desktop.selectTray(w.tray.monitor, st, settings)
	show := target.monitor != 0 && now.After(w.hiddenUntil) &&
		!w.finishWin.closed(now)
	switching := target.monitor != w.tray.monitor || (target.dock == nil) != (w.tray.dock == nil)
	if w.visible && (!show || switching) {
		w.dockSlide = dockSlide{}
		if w.sourcePlacementAvailable(settings.AllowFullscreen) {
			w.beginHide(now)
			w.advanceFade(now)
		} else {
			w.fade.snap(0)
			w.setAlpha(0)
			w.hideWindow()
		}
		// Keep the source geometry until the fade completes. The next tick
		// selects again, so a recovered source can reverse the fade and a
		// disconnected or newly blocked destination is never queued.
		if w.visible {
			w.setPace(w.paceFor(now, cfg.ReduceMotion))
			return
		}
	}
	if !show {
		w.setPace(w.paceFor(now, cfg.ReduceMotion))
		return
	}

	wasAcrylic := w.acrylic
	w.syncAcrylic(settings.Background == config.MiniTimerBackgroundAcrylic)
	if w.acrylic != wasAcrylic {
		w.haveLayout = false
	}
	if switching {
		// Move the hidden window into the target DPI context before measuring.
		procSetWindowPos.Call(uintptr(w.hwnd), 0,
			uintptr(target.rect.Left), uintptr(target.rect.Top), 1, 1,
			swpNoActivate|swpNoOwnerZ|swpNoZOrder)
	}
	w.tray = target
	cell := w.cellSize()
	if target.dock != nil {
		cell = CellForDPI(target.dpi)
	}
	layout := target.layout(cell, st)
	destination := target.widgetRect(layout)
	sliding := false
	if w.visible && w.haveLayout && layout == w.layout && destination != w.placed &&
		target.dock != nil && w.animations && !cfg.ReduceMotion {
		origin := w.desktop.dockSlideOrigin(target.dock, w.placed, destination)
		if origin != w.placed {
			w.dockSlide = dockSlide{}
		}
		next := w.dockSlide.step(origin, destination, now)
		if next != w.placed && w.moveTo(int(next.Left), int(next.Top)) {
			w.placed = next
		}
		sliding = true
	}
	if !sliding {
		w.dockSlide = dockSlide{}
	}
	if !w.visible {
		w.animations = systemAnimations()
		w.layout = layout
		rise := 0
		if w.animations {
			rise = riseOffset(0, layout, w.trayHeight())
		}
		w.place(layout, rise)
	} else if !sliding && (!w.haveLayout || layout != w.layout || destination != w.placed) {
		w.layout = layout
		rise := 0
		if w.fade.active {
			rise = riseOffset(w.fade.value, layout, w.trayHeight())
		}
		w.place(layout, rise)
	}
	w.haveLayout = true
	w.beginShow(now)
	animatedPaint := w.hoverFade.active || !cfg.ReduceMotion && w.bursting(now)
	if w.fade.active {
		w.advanceFade(now)
	}
	if w.hoverFade.active {
		w.hoverFade.step(now)
	}
	w.setPace(w.paceFor(now, cfg.ReduceMotion))
	if probed || !sliding {
		w.raise()
	}
	if probed || !sliding || animatedPaint {
		procInvalidateRect.Call(uintptr(w.hwnd), 0, 0)
	}
}

// sourcePlacementAvailable lets the old placement fade only while it is safe.
// In particular, a dock that moved or hid must not leave a floating widget.
func (w *Widget) sourcePlacementAvailable(allowFullscreen bool) bool {
	if w.tray.dock != nil {
		if w.desktop.env.DesktopUnavailable || w.placed.overlaps(w.desktop.shellBounds) {
			return false
		}
		for _, tray := range w.desktop.trays {
			if tray.monitor != w.tray.monitor || tray.dock == nil || tray.fullscreen && !allowFullscreen {
				continue
			}
			return w.desktop.dockSpaceFree(tray.dock, w.placed)
		}
		return false
	}
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ := procGetMonitorInfoW.Call(w.tray.monitor, uintptr(unsafe.Pointer(&info)))
	return ok != 0 && w.tray.widgetRect(w.layout).overlaps(info.Monitor)
}

// bursting reports whether the finish confetti is still on screen for the
// current finish.
func (w *Widget) bursting(now time.Time) bool {
	return burstActive(w.finishWin.elapsed(now))
}

// paceFor returns the tick interval: about 60 fps for motion and fades,
// 30 fps for the finish burst and the idle cadence otherwise.
func (w *Widget) paceFor(now time.Time, reduceMotion bool) uintptr {
	if w.fade.active || w.hoverFade.active || !w.dockSlide.at.IsZero() {
		return fadeInterval
	}
	if w.visible && !reduceMotion && w.bursting(now) {
		return burstInterval
	}
	if w.visible && w.tray.dock != nil {
		return dockPollInterval
	}
	return timerInterval
}

// setPace switches the timer cadence. SetTimer keeps the ID but resets the
// interval, so only call it when the pace really changes.
func (w *Widget) setPace(interval uintptr) {
	if w.pace == interval {
		return
	}
	w.pace = interval
	procSetTimer.Call(uintptr(w.hwnd), timerID, interval, 0)
}

// trayHeight returns the current taskbar height, or zero when it is unknown.
func (w *Widget) trayHeight() int {
	if w.tray.dock != nil {
		// Dock slots are fitted exactly. Animate opacity without leaving the slot.
		return w.layout.Height
	}
	return w.tray.rect.height()
}

func (w *Widget) cellSize() int {
	return CellForDPI(windowDPI(windows.HWND(w.hwnd)))
}

func windowDPI(hwnd windows.HWND) int {
	var dpi int
	if err := procGetDpiForWindow.Find(); err == nil {
		r, _, _ := procGetDpiForWindow.Call(uintptr(hwnd))
		dpi = int(r)
	}
	if dpi == 0 {
		if err := procGetDpiForSystem.Find(); err == nil {
			r, _, _ := procGetDpiForSystem.Call()
			dpi = int(r)
		}
	}
	if dpi == 0 {
		dpi = dpiFallback
	}
	return dpi
}

// place sizes and shapes the window and puts it at the current animation
// offset. It is only called when the layout or the taskbar changes.
func (w *Widget) place(layout Layout, dy int) {
	if w.hwnd == 0 {
		return
	}
	x, y := w.position(layout, dy)
	procSetWindowPos.Call(
		uintptr(w.hwnd), ^uintptr(0),
		uintptr(x), uintptr(y), uintptr(layout.Width), uintptr(layout.Height),
		swpNoActivate)
	w.placed = w.tray.widgetRect(layout)
	w.shape(layout)
	w.raise()
}

// move slides the already-sized window during the open/close animation. It
// leaves the region alone so the 60 fps frames stay cheap.
func (w *Widget) move(layout Layout, dy int) {
	x, y := w.position(layout, dy)
	w.moveTo(x, y)
}

func (w *Widget) moveTo(x, y int) bool {
	if w.hwnd == 0 {
		return false
	}
	ok, _, _ := procSetWindowPos.Call(
		uintptr(w.hwnd), ^uintptr(0),
		uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoActivate|swpNoZOrder)
	return ok != 0
}

// position returns the window origin for a layout and a vertical animation
// offset.
func (w *Widget) position(layout Layout, dy int) (int, int) {
	r := w.tray.widgetRect(layout)
	return int(r.Left), int(r.Top) + dy
}

// shape rounds the window corners with a per-window region. The region clips
// the frame, so the taskbar shows through the corners; paint draws the 1 px
// border following the same radius.
func (w *Widget) shape(layout Layout) {
	if w.hwnd == 0 {
		return
	}
	if w.acrylic {
		if w.setRegion(acrylicWindowRegion(layout)) {
			return
		}
		w.disableAcrylic()
	}
	radius := uintptr(2 * cornerRadius(layout.Cell))
	rgn, _, _ := procCreateRoundRectRgn.Call(
		0, 0, uintptr(layout.Width), uintptr(layout.Height), radius, radius)
	if !w.setRegion(rgn) {
		procSetWindowRgn.Call(uintptr(w.hwnd), 0, 1)
	}
}

func (w *Widget) setRegion(rgn uintptr) bool {
	if rgn == 0 {
		return false
	}
	if ok, _, _ := procSetWindowRgn.Call(uintptr(w.hwnd), rgn, 1); ok == 0 {
		procDeleteObject.Call(rgn)
		return false
	}
	return true
}

// raise re-asserts the topmost position without moving or resizing. The shell
// can bring its own topmost windows forward after a taskbar refresh.
func (w *Widget) raise() {
	if w.hwnd == 0 {
		return
	}
	procSetWindowPos.Call(
		uintptr(w.hwnd), ^uintptr(0),
		0, 0, 0, 0,
		swpNoMove|swpNoSize|swpNoActivate|swpNoOwnerZ)
}

// beginShow makes the window visible and starts the open fade. Reversing a
// close fade resumes from the current opacity and position.
func (w *Widget) beginShow(now time.Time) {
	if w.hwnd == 0 {
		return
	}
	if !w.visible {
		alpha := float64(0)
		if !w.animations {
			alpha = 1
		}
		w.setAlpha(alpha)
		procShowWindow.Call(uintptr(w.hwnd), swShowNoActivate)
		w.visible = true
		if w.animations {
			w.fade.snap(0)
		}
	}
	if w.animations {
		w.fade.toward(1, now)
		return
	}
	w.fade.snap(1)
	w.setAlpha(1)
}

// beginHide starts the close fade. With animations disabled, or when the fade
// is already at zero, it hides at once.
func (w *Widget) beginHide(now time.Time) {
	if w.hwnd == 0 || !w.visible {
		return
	}
	w.animations = systemAnimations()
	if !w.animations {
		w.fade.snap(0)
		w.setAlpha(0)
		w.hideWindow()
		return
	}
	w.fade.toward(0, now)
	if !w.fade.active {
		w.setAlpha(0)
		w.hideWindow()
		return
	}
	w.setPace(fadeInterval)
}

// advanceFade applies one animation frame: opacity, vertical position and the
// final hide when a close fade reaches zero.
func (w *Widget) advanceFade(now time.Time) {
	if !w.visible || !w.fade.active {
		return
	}
	v := w.fade.step(now)
	w.setAlpha(v)
	// Display changes can invalidate the next layout while the current
	// placement is still usable for the closing slide.
	if w.tray.dock == nil && !w.placed.empty() {
		w.move(w.layout, riseOffset(v, w.layout, w.trayHeight()))
	}
	if !w.fade.active && v <= 0 {
		w.setAlpha(0)
		w.hideWindow()
	}
}

// refreshAnimations re-reads the Windows animation setting. Turning it off
// finishes any running fade immediately.
func (w *Widget) refreshAnimations() {
	enabled := systemAnimations()
	if enabled == w.animations {
		return
	}
	w.animations = enabled
	if enabled {
		return
	}
	if w.hoverFade.active {
		w.hoverFade.snap(w.hoverFade.to)
		if w.visible {
			procInvalidateRect.Call(uintptr(w.hwnd), 0, 0)
		}
	}
	if !w.fade.active {
		return
	}
	target := w.fade.to
	w.fade.snap(target)
	if !w.visible {
		return
	}
	if target <= 0 {
		w.setAlpha(0)
		w.hideWindow()
		return
	}
	w.setAlpha(1)
	if w.tray.dock == nil && !w.placed.empty() {
		w.move(w.layout, 0)
	}
}

func (w *Widget) hideWindow() {
	if w.hwnd == 0 {
		return
	}
	procShowWindow.Call(uintptr(w.hwnd), swHide)
	w.visible = false
	w.acrylicTried = false
	w.hover = false
	w.hoverFade.snap(0)
}

// trackLeave arms WM_MOUSELEAVE for the hover the window just entered. It is
// only called on entry, so the leave notification is not re-armed every move.
func (w *Widget) trackLeave() {
	tme := trackMouseEvent{
		Size:      uint32(unsafe.Sizeof(trackMouseEvent{})),
		Flags:     tmeLeave,
		HwndTrack: w.hwnd,
	}
	procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
}

// setHover starts the hover transition. With Windows animations disabled it
// switches instantly.
func (w *Widget) setHover(hover bool, now time.Time) {
	target := 0.0
	if hover {
		target = 1
	}
	if !w.animations {
		w.hoverFade.snap(target)
		return
	}
	w.hoverFade.toward(target, now)
	if w.hoverFade.active {
		w.setPace(fadeInterval)
	}
}

// setAlpha applies the window opacity through the layered-window attribute.
func (w *Widget) setAlpha(v float64) bool {
	if w.hwnd == 0 {
		return true
	}
	a := uint8(math.Round(clamp01(v) * 255))
	if w.alphaSet && a == w.alpha {
		return true
	}
	ok, _, _ := procSetLayeredWindowAttributes.Call(
		uintptr(w.hwnd), 0, uintptr(a), lwaAlpha)
	if ok == 0 {
		return false
	}
	w.alpha = a
	w.alphaSet = true
	return true
}

func (w *Widget) leftClick() {
	now := time.Now()
	w.hiddenUntil = now.Add(hideAfterClick)
	w.beginHide(now)
	w.actions.OpenTUI()
}

func (w *Widget) rightClick() {
	st := w.actions.Snapshot()
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	appendMenu(menu, mfString, menuOpenID, copy.T(copy.TrayOpen))
	appendMenu(menu, mfSeparator, menuSepID, "")
	switch st.Status {
	case engine.Running:
		appendMenu(menu, mfString, menuPauseID, copy.T(copy.TrayPause))
	case engine.Paused:
		appendMenu(menu, mfString, menuPauseID, copy.T(copy.TrayResume))
	default:
		appendMenu(menu, mfString|mfGrayed, menuPauseID, copy.T(copy.TrayPause))
	}
	flags := uintptr(mfString)
	if st.Status == engine.Idle {
		flags |= mfGrayed
	}
	appendMenu(menu, flags, menuStopID, copy.T(copy.TrayStop))
	appendMenu(menu, mfSeparator, menuSepID, "")
	appendMenu(menu, mfString, menuHideID, copy.T(copy.MiniTimerHide))

	var pt point
	if !getCursorPos(&pt) {
		return
	}
	w.menuOpen = true
	defer func() {
		w.menuOpen = false
		w.envAt = time.Time{}
		w.tick()
	}()
	procSetForegroundWindow.Call(uintptr(w.hwnd))
	cmd, _, _ := procTrackPopupMenu.Call(
		menu,
		tpmReturnCmd|tpmRightButton|tpmNoNotify,
		uintptr(int32(pt.X)), uintptr(int32(pt.Y)),
		0,
		uintptr(w.hwnd),
		0,
	)
	procPostMessageW.Call(uintptr(w.hwnd), wmNull, 0, 0)

	switch cmd {
	case menuOpenID:
		now := time.Now()
		w.hiddenUntil = now.Add(hideAfterClick)
		w.beginHide(now)
		w.actions.OpenTUI()
	case menuPauseID:
		w.actions.TogglePause()
	case menuStopID:
		w.actions.Stop()
	case menuHideID:
		w.actions.SetMiniTimer(false)
	}
}

func appendMenu(menu uintptr, flags uintptr, id uintptr, text string) {
	var ptr *uint16
	if text != "" {
		ptr, _ = windows.UTF16PtrFromString(text)
	}
	procAppendMenuW.Call(menu, flags, id, uintptr(unsafe.Pointer(ptr)))
}

func (w *Widget) paint(hdc windows.Handle) {
	l := w.layout
	if w.placed.empty() {
		l = w.tray.layout(w.cellSize(), w.actions.Snapshot())
	}
	cfg := w.actions.Config()
	st := w.actions.Snapshot()
	pal := theme.Get(ThemeName(cfg))
	now := time.Now()
	age := -time.Second
	if !cfg.ReduceMotion && st.Status == engine.Finished {
		if d, ok := w.finishWin.elapsed(now); ok {
			age = d
		}
	}
	phase := float64(now.UnixMilli()) / 260
	if cfg.ReduceMotion {
		phase = 0
	}
	grid := RenderBurstAt(st, pal, phase, l.Cells, age)

	panel, border := pal.Panel, pal.Border
	if glow := burstGlow(age); glow > 0 {
		panel = theme.Lerp(panel, pal.Danger, 0.45*glow)
		border = theme.Lerp(border, pal.Warn, glow)
	}
	if w.acrylic {
		acrylicBorder := theme.Lerp(border, pal.Accent, 0.30*clamp01(w.hoverFade.value))
		if w.paintAcrylic(hdc, l, grid, acrylicBorder) {
			return
		}
		w.disableAcrylic()
		w.shape(l)
	}
	panel, border = hoverFrame(panel, border, pal.Accent, w.hoverFade.value)

	// Paint the whole frame off-screen and present it with one BitBlt: drawing
	// straight to the window DC can expose the bare panel for a moment at the
	// 30 fps cadence, which reads as a black flicker.
	target := hdc
	if mem := w.frameDC(hdc, l.Width, l.Height); mem != 0 {
		target = mem
	}

	brush, _, _ := procGetStockObject.Call(dcBrush)
	fillRect(target, brush, 0, 0, l.Width, l.Height, panel)

	// 1 px rounded border: the outer RoundRect paints the ring and the inset
	// one restores the panel, so the border follows the corner arcs.
	pen, _, _ := procGetStockObject.Call(nullPen)
	procSelectObject.Call(uintptr(target), brush)
	procSelectObject.Call(uintptr(target), pen)
	radius := uintptr(2 * cornerRadius(l.Cell))
	inner := radius - 2
	if inner < 2 {
		inner = 2
	}
	procSetDCBrushColor.Call(uintptr(target), colorRef(border))
	procRoundRect.Call(uintptr(target), 0, 0, uintptr(l.Width), uintptr(l.Height), radius, radius)
	procSetDCBrushColor.Call(uintptr(target), colorRef(panel))
	procRoundRect.Call(uintptr(target), 1, 1, uintptr(l.Width-1), uintptr(l.Height-1), inner, inner)

	paintWidgetPixels(l, grid, func(x, y, size int, ink color.RGBA) {
		fillRect(target, brush, x, y, size, size, ink)
	})

	if target != hdc {
		procGdiFlush.Call()
		ok, _, _ := procBitBlt.Call(
			uintptr(hdc), 0, 0, uintptr(l.Width), uintptr(l.Height),
			uintptr(target), 0, 0, srcCopy)
		if ok == 0 {
			// The next paint falls back to drawing straight to the window.
			w.releaseFrame()
		}
	}
}

// paintWidgetPixels sends the visible pixels to either native frame renderer.
func paintWidgetPixels(l Layout, grid *canvas.Canvas, draw func(x, y, size int, ink color.RGBA)) {
	x0, y0 := l.ContentX(), l.ContentY()
	for y := 0; y < grid.H; y++ {
		for x := 0; x < grid.W; x++ {
			cell := grid.At(x, y)
			px, py := x0+x*l.Cell, y0+y*l.Cell
			switch {
			case cell.HasFG:
				draw(px, py, l.Cell, cell.FG)
			case cell.HasBG:
				draw(px, py, l.Cell, cell.BG)
			}
		}
	}
}

// frameDC returns the off-screen DC for the current frame and recreates it
// when the window size changed. A zero result means the caller must paint
// directly to the window.
func (w *Widget) frameDC(hdc windows.Handle, width, height int) windows.Handle {
	if width <= 0 || height <= 0 {
		return 0
	}
	if w.memDC != 0 && w.memW == width && w.memH == height {
		return w.memDC
	}
	w.releaseFrame()

	mem, _, _ := procCreateCompatibleDC.Call(uintptr(hdc))
	if mem == 0 {
		return 0
	}
	var bmp uintptr
	var pixels []uint32
	if w.acrylic {
		bmp, pixels = createAcrylicBitmap(hdc, width, height)
	} else {
		bmp, _, _ = procCreateCompatibleBitmap.Call(uintptr(hdc), uintptr(width), uintptr(height))
	}
	if bmp == 0 {
		procDeleteDC.Call(mem)
		return 0
	}
	old, _, _ := procSelectObject.Call(mem, bmp)
	if old == 0 || old == uintptr(windows.InvalidHandle) {
		procDeleteObject.Call(bmp)
		procDeleteDC.Call(mem)
		return 0
	}

	w.memDC = windows.Handle(mem)
	w.memBMP = windows.Handle(bmp)
	w.memOld = windows.Handle(old)
	w.memW, w.memH = width, height
	w.memPixels = pixels
	return w.memDC
}

// releaseFrame frees the off-screen frame. It must run on the message-loop
// thread, like every other paint resource.
func (w *Widget) releaseFrame() {
	if w.memDC != 0 {
		if w.memOld != 0 {
			procSelectObject.Call(uintptr(w.memDC), uintptr(w.memOld))
		}
		procDeleteDC.Call(uintptr(w.memDC))
	}
	if w.memBMP != 0 {
		procDeleteObject.Call(uintptr(w.memBMP))
	}
	w.memDC, w.memBMP, w.memOld = 0, 0, 0
	w.memW, w.memH = 0, 0
	w.memPixels = nil
}

func fillRect(hdc windows.Handle, brush uintptr, x, y, w, h int, c color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	r := rect{Left: int32(x), Top: int32(y), Right: int32(x + w), Bottom: int32(y + h)}
	procSetDCBrushColor.Call(uintptr(hdc), colorRef(c))
	procFillRect.Call(uintptr(hdc), uintptr(unsafe.Pointer(&r)), brush)
}

func colorRef(c color.RGBA) uintptr {
	return uintptr(uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16)
}

func getWindowRect(hwnd windows.Handle, r *rect) bool {
	ok, _, _ := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(r)))
	return ok != 0
}

func isWindowVisible(hwnd windows.Handle) bool {
	ok, _, _ := procIsWindowVisible.Call(uintptr(hwnd))
	return ok != 0
}

func taskbarAutoHide() bool {
	abd := appBarData{Size: uint32(unsafe.Sizeof(appBarData{}))}
	r, _, _ := procSHAppBarMessage.Call(0x00000004, uintptr(unsafe.Pointer(&abd))) // ABM_GETSTATE
	return r&1 != 0                                                                // ABS_AUTOHIDE
}

// systemAnimations reports whether Windows should animate client areas. A
// failed query keeps the animation enabled.
func systemAnimations() bool {
	var enabled int32
	ok, _, _ := procSystemParametersInfoW.Call(
		spiGetClientAreaAnimation, 0, uintptr(unsafe.Pointer(&enabled)), 0)
	if ok == 0 {
		return true
	}
	return enabled != 0
}

func notificationState() uint32 {
	if err := procSHQueryUserNotificationState.Find(); err != nil {
		return 0
	}
	var state uint32
	hr, _, _ := procSHQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&state)))
	if int32(hr) != 0 {
		return 0
	}
	return state
}

func shellOverlay(hwnd windows.HWND, class string) bool {
	switch class {
	case "StartMenuExperienceHost",
		"XamlExplorerHostIslandWindow",
		"Windows.Internal.Shell.TabProxyWindow",
		"NotifyIconOverflowWindow",
		"TopLevelWindowForOverflowXamlIsland",
		"#32768":
		return true
	case "Windows.UI.Core.CoreWindow":
		// Many UWP apps use this class too (Calculator, Settings, Photos...).
		// Only the shell windows should hide the widget.
		return shellProcess(windowProcessName(hwnd))
	default:
		return false
	}
}

func shellProcess(name string) bool {
	switch name {
	case "explorer.exe",
		"shellexperiencehost.exe",
		"startmenuexperiencehost.exe",
		"searchhost.exe",
		"searchui.exe",
		"textinputhost.exe":
		return true
	default:
		return false
	}
}

// tuiFocused identifies the foreground TUI by its title and console class.
func tuiFocused(hwnd windows.HWND, class string) bool {
	if hwnd == 0 || windowText(hwnd) != buildinfo.Name {
		return false
	}
	switch class {
	case consoleWindowClass, terminalWindowClass:
		return true
	default:
		return false
	}
}

func windowText(hwnd windows.HWND) string {
	var buf [256]uint16
	n, _, _ := procGetWindowTextW.Call(
		uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:int(n)])
}

func windowClass(hwnd windows.HWND) string {
	var class [128]uint16
	n, err := windows.GetClassName(hwnd, &class[0], int32(len(class)))
	if err != nil || n == 0 {
		return ""
	}
	return windows.UTF16ToString(class[:n])
}

func windowProcessName(hwnd windows.HWND) string {
	var pid uint32
	_, _ = windows.GetWindowThreadProcessId(hwnd, &pid)
	return processName(pid)
}

func processName(pid uint32) string {
	if pid == 0 {
		return ""
	}
	h, err := windows.OpenProcess(processQueryLimitedInformation, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	var buf [1024]uint16
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return ""
	}
	return strings.ToLower(filepath.Base(windows.UTF16ToString(buf[:size])))
}

func getCursorPos(pt *point) bool {
	ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(pt)))
	return ok != 0
}

func pointInRect(pt point, r rect) bool {
	return pt.X >= r.Left && pt.X < r.Right && pt.Y >= r.Top && pt.Y < r.Bottom
}

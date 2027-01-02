package minitimer

import (
	"unsafe"

	"golang.org/x/sys/windows"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
)

const (
	dwmExtendedFrameBounds = 9
	dwmCloaked             = 14

	gwlStyle     = ^uintptr(15) // -16
	wsCaption    = 0x00C00000
	wsThickFrame = 0x00040000

	notificationNotPresent   = 1
	notificationPresentation = 4
	notificationQuietTime    = 6
)

var (
	primaryTrayClass   = windows.StringToUTF16Ptr("Shell_TrayWnd")
	secondaryTrayClass = windows.StringToUTF16Ptr("Shell_SecondaryTrayWnd")
	procGetWindowLongW = user32.NewProc("GetWindowLongW")
)

type trayInfo struct {
	monitor    uintptr
	rect       rect
	primary    bool
	visible    bool
	onScreen   bool
	horizontal bool
	fullscreen bool
	dpi        int
	dock       *dockSurface
}

type desktopWindow struct {
	hwnd      windows.HWND
	frame     rect
	maximized bool
	style     uint32
}

func (w desktopWindow) fullscreenOn(info monitorInfo) bool {
	if !w.frame.covers(info.Monitor) {
		return false
	}
	if !w.maximized {
		return true
	}
	// Some browsers keep the maximized state in fullscreen but remove their
	// caption and resize frame. Only count those windows when they extend
	// past the work area; a normal borderless maximization can fill it.
	return !info.Work.empty() && !info.Work.covers(info.Monitor) &&
		w.style != 0 && w.style&wsCaption != wsCaption && w.style&wsThickFrame == 0
}

type desktopInfo struct {
	trays       []trayInfo
	shellBounds rect
	env         Environment
}

// selectTray prefers the primary display, then the current secondary and
// finally the first eligible secondary. A blocked tray never becomes a target.
func (d desktopInfo) selectTray(current uintptr, st engine.State, settings config.MiniTimerSettings) trayInfo {
	env := d.env
	var fallback trayInfo
	for _, tray := range d.trays {
		if settings.PrimaryOnly && !tray.primary {
			continue
		}
		env.TaskbarHorizontal = tray.horizontal
		env.TaskbarVisible = tray.visible
		env.Fullscreen = tray.fullscreen && !settings.AllowFullscreen
		layout := tray.layout(CellForDPI(tray.dpi), st)
		if tray.dock != nil {
			tray.rect = tray.dock.slot(layout)
			if tray.rect.empty() {
				continue
			}
		}
		slot := tray.widgetRect(layout)
		env.ShellOverlay = slot.overlaps(d.shellBounds)
		if !ShouldShow(settings.Enabled, st, env) ||
			slot.Right > tray.rect.Right || slot.Bottom > tray.rect.Bottom {
			continue
		}
		if tray.primary {
			return tray
		}
		if fallback.monitor == 0 || tray.monitor == current && fallback.monitor != current {
			fallback = tray
		}
	}
	return fallback
}

func (w *Widget) probeDesktop() desktopInfo {
	desktop := desktopInfo{trays: w.desktop.trays[:0]}
	w.dockWindows = w.dockWindows[:0]
	clear(w.rustyProcesses)
	if desktopUnavailable(notificationState()) {
		desktop.env.DesktopUnavailable = true
		return desktop
	}

	foreground := windows.GetForegroundWindow()
	if foreground != 0 {
		class := windowClass(foreground)
		desktop.env.TUIFocused = tuiFocused(foreground, class)
		if shellOverlay(foreground, class) {
			desktop.shellBounds = windowFrame(foreground)
		}
	}

	// SHQueryUserNotificationState is desktop-wide. Use window geometry
	// for fullscreen so focusing Start on another screen cannot move the
	// fullscreen state to that screen.
	w.windows = w.windows[:0]
	_ = windows.EnumWindows(w.enumWindow, nil)

	autoHide := taskbarAutoHide()
	var cursor point
	cursorKnown := autoHide && getCursorPos(&cursor)
	appendTray := func(hwnd windows.HWND) {
		var bar rect
		monitor := monitorHandle(hwnd)
		if monitor == 0 || !getWindowRect(windows.Handle(hwnd), &bar) || bar.empty() {
			return
		}
		info, dpi, ok := probeMonitor(monitor, hwnd)
		if !ok {
			return
		}
		visible := isWindowVisible(windows.Handle(hwnd))
		onScreen := visible
		fullscreen := fullscreenOverTray(w.windows, hwnd, foreground, info, bar)
		// An auto-hidden bar can leave a sliver on screen or extend into an
		// adjacent display. The slot must fit inside the visible portion.
		bar = bar.intersect(info.Monitor)
		if autoHide {
			visible = visible && cursorKnown && pointInRect(cursor, bar)
		} else if fullscreen {
			// A fullscreen app can hide the taskbar window. Keep its slot
			// available for users who explicitly opt in to the overlay.
			visible = true
		}
		desktop.trays = append(desktop.trays, trayInfo{
			monitor: monitor, rect: bar, primary: info.Flags&monitorInfoPrimary != 0,
			visible: visible, onScreen: onScreen && (!autoHide || visible),
			horizontal: !bar.empty() && int(bar.Right-bar.Left) >= bar.height(),
			fullscreen: fullscreen, dpi: dpi,
		})
	}

	if hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(primaryTrayClass)), 0); hwnd != 0 {
		appendTray(windows.HWND(hwnd))
	}
	for after := uintptr(0); ; {
		hwnd, _, _ := procFindWindowExW.Call(0, after, uintptr(unsafe.Pointer(secondaryTrayClass)), 0)
		if hwnd == 0 {
			break
		}
		appendTray(windows.HWND(hwnd))
		after = hwnd
	}
	desktop.trays = w.appendRustyDocks(desktop.trays, foreground, probeMonitor)
	return desktop
}

func desktopUnavailable(state uint32) bool {
	return state == notificationNotPresent || state == notificationPresentation || state == notificationQuietTime
}

// fullscreenOverTray walks the desktop's top-to-bottom window order. A
// background fullscreen window only blocks a taskbar when it is above that
// bar and still exposed over its left side. The active fullscreen window
// also counts when Explorer keeps the taskbar window above it in the list.
func fullscreenOverTray(windowsInZOrder []desktopWindow, tray, foreground windows.HWND, info monitorInfo, bar rect) bool {
	leftSlot := bar.intersect(info.Monitor)
	leftSlot.Right = min(leftSlot.Right, leftSlot.Left+int32(LayoutFor(6).Width)+16)
	return fullscreenOverSlot(windowsInZOrder, tray, foreground, info, leftSlot)
}

func fullscreenOverSlot(windowsInZOrder []desktopWindow, tray, foreground windows.HWND, info monitorInfo, slot rect) bool {
	covered := false
	for _, win := range windowsInZOrder {
		if win.hwnd == tray {
			covered = true
			continue
		}
		if win.fullscreenOn(info) && (win.hwnd == foreground || !covered) {
			return true
		}
		if !slot.empty() && win.frame.covers(slot) {
			covered = true
		}
	}
	return false
}

// collectWindow is registered once on the widget thread. Its window order
// lets selection distinguish an exposed fullscreen window from one beneath
// an ordinary window or a taskbar.
func (w *Widget) collectWindow(hwnd windows.HWND, _ uintptr) uintptr {
	if hwnd == windows.HWND(w.hwnd) || !isWindowVisible(windows.Handle(hwnd)) {
		return 1
	}
	if minimized, _, _ := procIsIconic.Call(uintptr(hwnd)); minimized != 0 {
		return 1
	}
	frame := windowFrame(hwnd)
	if frame.empty() {
		return 1
	}
	class := windowClass(hwnd)
	switch class {
	case "Progman", "WorkerW":
		return 1
	case "Shell_TrayWnd", "Shell_SecondaryTrayWnd":
		w.windows = append(w.windows, desktopWindow{hwnd: hwnd})
		return 1
	}
	var cloaked uint32
	procDwmGetWindowAttribute.Call(uintptr(hwnd), dwmCloaked,
		uintptr(unsafe.Pointer(&cloaked)), unsafe.Sizeof(cloaked))
	if cloaked != 0 {
		return 1
	}
	// A fullscreen-sized HUD can stay visible to Win32 at zero opacity.
	var alpha byte
	var flags uint32
	ok, _, _ := procGetLayeredWindowAttributes.Call(uintptr(hwnd), 0,
		uintptr(unsafe.Pointer(&alpha)), uintptr(unsafe.Pointer(&flags)))
	if ok != 0 && flags&lwaAlpha != 0 && alpha == 0 {
		return 1
	}
	if w.collectRustyWindow(hwnd, class) {
		w.windows = append(w.windows, desktopWindow{hwnd: hwnd})
		return 1
	}
	maximized, _, _ := procIsZoomed.Call(uintptr(hwnd))
	win := desktopWindow{hwnd: hwnd, frame: frame, maximized: maximized != 0}
	if win.maximized {
		style, _, _ := procGetWindowLongW.Call(uintptr(hwnd), gwlStyle)
		win.style = uint32(style)
	}
	w.windows = append(w.windows, win)
	return 1
}

func windowFrame(hwnd windows.HWND) rect {
	var bounds rect
	procDwmGetWindowAttribute.Call(uintptr(hwnd), dwmExtendedFrameBounds,
		uintptr(unsafe.Pointer(&bounds)), unsafe.Sizeof(bounds))
	if bounds.empty() {
		getWindowRect(windows.Handle(hwnd), &bounds)
	}
	return bounds
}

func monitorHandle(hwnd windows.HWND) uintptr {
	monitor, _, _ := procMonitorFromWindow.Call(uintptr(hwnd), monitorDefaultToNull)
	return monitor
}

func probeMonitor(monitor uintptr, hwnd windows.HWND) (monitorInfo, int, bool) {
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if ok, _, _ := procGetMonitorInfoW.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return monitorInfo{}, 0, false
	}
	return info, monitorDPI(monitor, hwnd), true
}

func monitorDPI(monitor uintptr, tray windows.HWND) int {
	var scale uint32
	if procGetScaleFactorForMonitor.Find() == nil {
		hr, _, _ := procGetScaleFactorForMonitor.Call(monitor, uintptr(unsafe.Pointer(&scale)))
		if int32(hr) == 0 && scale != 0 {
			return int(scale) * dpiFallback / 100
		}
	}
	return windowDPI(tray)
}

// perMonitorDPI keeps all rectangles in screen pixels and makes the widget
// window adopt the target monitor's DPI without changing other daemon threads.
func perMonitorDPI() func() {
	if procSetThreadDpiAwarenessContext.Find() == nil {
		previous, _, _ := procSetThreadDpiAwarenessContext.Call(^uintptr(3)) // PER_MONITOR_AWARE_V2
		if previous == 0 {
			previous, _, _ = procSetThreadDpiAwarenessContext.Call(^uintptr(2)) // PER_MONITOR_AWARE
		}
		if previous != 0 {
			return func() { procSetThreadDpiAwarenessContext.Call(previous) }
		}
	}
	return func() {}
}

func (t trayInfo) widgetRect(layout Layout) rect {
	if t.dock != nil {
		return t.rect
	}
	x := t.rect.Left + int32(8*layout.Cell/3)
	y := t.rect.Top + int32(max(0, (t.rect.height()-layout.Height)/2))
	return rect{x, y, x + int32(layout.Width), y + int32(layout.Height)}
}

func (t trayInfo) layout(cell int, st engine.State) Layout {
	if t.dock != nil {
		return LayoutForTray(cell, st, t.dock.layoutHeight())
	}
	return LayoutForTray(cell, st, t.rect.height())
}

func (r rect) height() int { return int(r.Bottom - r.Top) }

func (r rect) empty() bool { return r.Right <= r.Left || r.Bottom <= r.Top }

func (r rect) intersect(s rect) rect {
	return rect{max(r.Left, s.Left), max(r.Top, s.Top), min(r.Right, s.Right), min(r.Bottom, s.Bottom)}
}

func (r rect) overlaps(s rect) bool { return !r.intersect(s).empty() }

func (r rect) covers(s rect) bool {
	return !r.empty() && r.Left <= s.Left+1 && r.Top <= s.Top+1 &&
		r.Right >= s.Right-1 && r.Bottom >= s.Bottom-1
}

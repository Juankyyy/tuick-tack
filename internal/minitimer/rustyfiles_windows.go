package minitimer

import (
	"slices"
	"sort"
	"unsafe"

	"golang.org/x/sys/windows"
)

const dockPollInterval = 80 // milliseconds; dock icons and panels can move between desktop probes

var (
	procGetWindowLongW  = user32.NewProc("GetWindowLongW")
	procGetWindowRgnBox = user32.NewProc("GetWindowRgnBox")
)

type dockWindow struct {
	hwnd     windows.HWND
	monitor  uintptr
	bounds   rect
	window   rect
	island   bool
	backdrop bool
}

// rustyfiles 1.3.5 uses GPUI popups for the islands and separate Win32
// windows for the joined glass/bar. The GPUI class alone is not an identity.
func (w *Widget) collectRustyWindow(hwnd windows.HWND, class string) bool {
	backdrop := class == "rustyfiles.DockBackdropGlass" || class == "rustyfiles.DockBackdropLayered"
	if class != "GPUI::Window" && !backdrop {
		return false
	}
	const gwlExStyle = ^uintptr(19) // -20
	style, _, _ := procGetWindowLongW.Call(uintptr(hwnd), gwlExStyle)
	if style&(wsExTopmost|wsExToolWindow) != wsExTopmost|wsExToolWindow {
		return false
	}
	var pid uint32
	_, _ = windows.GetWindowThreadProcessId(hwnd, &pid)
	if w.rustyProcesses == nil {
		w.rustyProcesses = make(map[uint32]bool)
	}
	rusty, known := w.rustyProcesses[pid]
	if !known {
		rusty = processName(pid) == "rustyfiles.exe"
		w.rustyProcesses[pid] = rusty
	}
	if !rusty {
		return false
	}
	monitor := monitorHandle(hwnd)
	var window, region rect
	if monitor == 0 || !getWindowRect(windows.Handle(hwnd), &window) {
		return true
	}
	bounds := window
	// The island HWND includes transparent headroom for growing icons. Its
	// region gives us the actual glass and the icons that currently protrude.
	kind, _, _ := procGetWindowRgnBox.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&region)))
	switch kind {
	case 1: // NULLREGION
		return true
	case 2, 3: // SIMPLEREGION, COMPLEXREGION
		bounds = region.offset(bounds.Left, bounds.Top)
	}
	if !bounds.empty() {
		w.dockWindows = append(w.dockWindows, dockWindow{
			hwnd: hwnd, monitor: monitor, bounds: bounds, window: window, backdrop: backdrop,
			island: !backdrop && kind >= 2 && style&wsExNoActivate != 0,
		})
	}
	return true
}

func (w *Widget) appendRustyDocks(trays []trayInfo, foreground windows.HWND, monitorDetails func(uintptr, windows.HWND) (monitorInfo, int, bool)) []trayInfo {
	if len(w.dockWindows) == 0 {
		return trays
	}
	sort.SliceStable(w.dockWindows, func(i, j int) bool {
		return w.dockWindows[i].monitor < w.dockWindows[j].monitor
	})
	for start := 0; start < len(w.dockWindows); {
		monitor := w.dockWindows[start].monitor
		end := start + 1
		for end < len(w.dockWindows) && w.dockWindows[end].monitor == monitor {
			end++
		}
		windowsOnMonitor := w.dockWindows[start:end]
		start = end
		info, dpi, ok := monitorDetails(monitor, windowsOnMonitor[0].hwnd)
		if !ok {
			continue
		}
		area := info.Monitor
		native := -1
		for i, tray := range trays {
			if tray.monitor == monitor {
				native = i
				if tray.onScreen && !tray.rect.empty() {
					area = outsideTaskbar(area, tray.rect, tray.horizontal)
				}
				break
			}
		}
		dock := findDockSurface(area, windowsOnMonitor, dpi)
		if dock == nil {
			continue
		}
		fullscreen := fullscreenOverSlot(w.windows, dock.anchor, foreground, info.Monitor, dock.edge.unproject(dock.band))
		target := trayInfo{
			monitor: monitor, primary: info.Flags&monitorInfoPrimary != 0, visible: true,
			horizontal: true, fullscreen: fullscreen, dpi: dpi, dock: dock,
		}
		if native >= 0 {
			trays = slices.Insert(trays, native, target)
		} else {
			trays = append(trays, target)
		}
	}
	return trays
}

func outsideTaskbar(area, bar rect, horizontal bool) rect {
	if horizontal {
		if bar.Top == area.Top {
			area.Top = bar.Bottom
		} else if bar.Bottom == area.Bottom {
			area.Bottom = bar.Top
		}
	} else if bar.Left == area.Left {
		area.Left = bar.Right
	} else if bar.Right == area.Right {
		area.Right = bar.Left
	}
	return area
}

// Project each edge onto the bottom edge: X runs along the dock and Y
// increases towards the screen edge. Widget text always stays horizontal.
type dockEdge struct{ vertical, reversed bool }

func (e dockEdge) project(r rect) rect {
	if e.vertical {
		r = r.transpose()
	}
	if e.reversed {
		r.Top, r.Bottom = -r.Bottom, -r.Top
	}
	return r
}

func (e dockEdge) unproject(r rect) rect {
	if e.reversed {
		r.Top, r.Bottom = -r.Bottom, -r.Top
	}
	if e.vertical {
		r = r.transpose()
	}
	return r
}

type dockSurface struct {
	edge       dockEdge
	area, band rect // projected coordinates
	first      rect
	obstacles  []rect
	gap        int32
	anchor     windows.HWND
}

func findDockSurface(area rect, windows []dockWindow, dpi int) *dockSurface {
	var best *dockSurface
	var bestCount int
	var bestSpan int32
	margin := int32(32 * dpi / 96)
	maxThickness := int32(128 * dpi / 96)
	for _, edge := range [...]dockEdge{{}, {reversed: true}, {vertical: true}, {vertical: true, reversed: true}} {
		bounds := edge.project(area)
		dock := dockSurface{edge: edge, area: bounds, gap: int32(max(4, 8*dpi/96))}
		count := 0
		var span int32
		firstIsland := false
		for _, win := range windows {
			r := edge.project(win.bounds)
			if !r.overlaps(bounds) || (!win.island && !win.backdrop) ||
				r.Bottom > bounds.Bottom+2 || r.Bottom < bounds.Bottom-margin ||
				int32(r.height()) > maxThickness {
				continue
			}
			r = r.intersect(bounds)
			if r.Right-r.Left < margin/2 {
				continue
			}
			dock.band = dock.band.union(r)
			count++
			span += r.Right - r.Left
			if dock.first.empty() || win.island && (!firstIsland || r.Left < dock.first.Left) {
				dock.first, dock.anchor = r, win.hwnd
				firstIsland = win.island
			}
		}
		if count > bestCount || count == bestCount && span > bestSpan {
			best, bestCount, bestSpan = &dock, count, span
		}
	}
	if best == nil {
		return nil
	}
	for _, win := range windows {
		r := best.edge.project(win.bounds).intersect(best.area)
		// A full-width backdrop is the bar's background, so the space
		// between its controls is usable. A joined pill is occupied.
		if !r.empty() && !(win.backdrop && (r.Right-r.Left)*10 >= (best.area.Right-best.area.Left)*9) {
			if win.island && !win.window.empty() {
				// Keep the horizontal growth reserve free even between probes.
				outer := best.edge.project(win.window).intersect(best.area)
				r.Left, r.Right = outer.Left, outer.Right
			}
			best.obstacles = append(best.obstacles, r)
		}
	}
	sort.Slice(best.obstacles, func(i, j int) bool { return best.obstacles[i].Left < best.obstacles[j].Left })
	return best
}

func (d dockSurface) layoutHeight() int {
	if d.edge.vertical {
		return 0
	}
	return d.first.height()
}

func (d dockSurface) slot(layout Layout) rect {
	width, height := int32(layout.Width), int32(layout.Height)
	if d.edge.vertical {
		width, height = height, width
	}
	y := d.first.Bottom - (int32(d.first.height())+height)/2
	if y >= d.band.Top && y+height <= d.area.Bottom {
		if slot := d.freeSlot(d.first.Right+d.gap, y, width, height); !slot.empty() {
			return d.edge.unproject(slot)
		}
		if slot := d.freeSlot(d.area.Left+d.gap, y, width, height); !slot.empty() {
			return d.edge.unproject(slot)
		}
	}
	// A crowded or narrow dock can still have space immediately inward of it.
	y = d.band.Top - d.gap - height
	if slot := d.freeSlot(d.first.Left, y, width, height); !slot.empty() {
		return d.edge.unproject(slot)
	}
	return d.edge.unproject(d.freeSlot(d.area.Left+d.gap, y, width, height))
}

func (d dockSurface) freeSlot(x, y, width, height int32) rect {
	if y < d.area.Top || y+height > d.area.Bottom {
		return rect{}
	}
	x = max(x, d.area.Left+d.gap)
	for _, obstacle := range d.obstacles {
		if y >= obstacle.Bottom+d.gap || y+height <= obstacle.Top-d.gap {
			continue
		}
		if x+width <= obstacle.Left-d.gap {
			break
		}
		x = max(x, obstacle.Right+d.gap)
	}
	if x+width > d.area.Right-d.gap {
		return rect{}
	}
	return rect{x, y, x + width, y + height}
}

func (r rect) offset(x, y int32) rect {
	return rect{r.Left + x, r.Top + y, r.Right + x, r.Bottom + y}
}

func (r rect) transpose() rect { return rect{r.Top, r.Left, r.Bottom, r.Right} }

func (r rect) union(s rect) rect {
	if r.empty() {
		return s
	}
	return rect{min(r.Left, s.Left), min(r.Top, s.Top), max(r.Right, s.Right), max(r.Bottom, s.Bottom)}
}

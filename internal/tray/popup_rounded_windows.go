package tray

import (
	"unsafe"

	"golang.org/x/sys/windows"

	"tuick-tack/internal/engine"
)

var (
	menuMonitorFromWindow = menuUser32.NewProc("MonitorFromWindow")
	menuGetMonitorInfo    = menuUser32.NewProc("GetMonitorInfoW")
	menuSetRegion         = menuUser32.NewProc("SetWindowRgn")
	menuPosition          = menuUser32.NewProc("SetWindowPos")
	menuShowWindow        = menuUser32.NewProc("ShowWindow")
	menuGetForeground     = menuUser32.NewProc("GetForegroundWindow")
	menuSetFocus          = menuUser32.NewProc("SetFocus")
	menuBeginPaint        = menuUser32.NewProc("BeginPaint")
	menuEndPaint          = menuUser32.NewProc("EndPaint")
	menuInvalidate        = menuUser32.NewProc("InvalidateRect")
	menuSetTimer          = menuUser32.NewProc("SetTimer")
	menuLoadCursor        = menuUser32.NewProc("LoadCursorW")
	menuSetCursor         = menuUser32.NewProc("SetCursor")
	menuSetCapture        = menuUser32.NewProc("SetCapture")
	menuGetCapture        = menuUser32.NewProc("GetCapture")
	menuReleaseCapture    = menuUser32.NewProc("ReleaseCapture")
	menuPointInRegion     = menuGDI32.NewProc("PtInRegion")
)

type roundedPopup struct {
	root, child *roundedPane
	paint       *popupPaint
	snapshot    func() engine.State
	status      engine.Status
	active      bool
	closed      bool
}

type roundedPane struct {
	popup       *roundedPopup
	hwnd, inner uintptr
	hitRegion   uintptr
	items       []popupItem
	rows        []paintedMenuItem
	bounds      menuRect
	parentRow   int
	selected    int
	visible     bool
}

type menuPaintStruct struct {
	dc        uintptr
	erase     int32
	rect      menuRect
	restore   int32
	increment int32
	reserved  [32]byte
}

func openRoundedPopup(hwnd uintptr, cursor menuPoint, items []popupItem, status engine.Status, snapshot func() engine.State) *roundedPopup {
	var monitor struct {
		size       uint32
		rect, work menuRect
		flags      uint32
	}
	monitor.size = uint32(unsafe.Sizeof(monitor))
	handle, _, _ := menuMonitorFromWindow.Call(hwnd, 2) // MONITOR_DEFAULTTONEAREST
	if ok, _, _ := menuGetMonitorInfo.Call(handle, uintptr(unsafe.Pointer(&monitor))); ok == 0 {
		return nil
	}
	paint := newPopupPaint(hwnd)
	if paint == nil {
		return nil
	}
	popup := &roundedPopup{paint: paint, status: status, snapshot: snapshot}
	popup.root = popup.makePane(hwnd, items, -1, monitor.work, cursor)
	if popup.root == nil {
		paint.close()
		return nil
	}

	for index, item := range items {
		if len(item.children) == 0 {
			continue
		}
		child := createOwnedMenuPane(hwnd, cursor)
		if child != 0 {
			popup.child = popup.makePane(child, item.children, index, monitor.work, cursor)
		}
		if popup.child == nil {
			if child != 0 {
				menuDestroyWindow.Call(child)
			}
			popup.release(false)
			return nil
		}
		break // The tray has a single submenu: Start.
	}
	// Show without activation first, then give the root keyboard focus.
	popup.root.visible = true
	menuShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
	menuSetForeground.Call(hwnd)
	if foreground, _, _ := menuGetForeground.Call(); foreground != hwnd {
		popup.release(false)
		return nil
	}
	menuSetCapture.Call(hwnd)
	if capture, _, _ := menuGetCapture.Call(); capture != hwnd {
		popup.release(false)
		return nil
	}
	popup.active = true
	menuSetFocus.Call(hwnd)
	popup.setArrowCursor()
	menuSetTimer.Call(hwnd, 1, 1000, 0)
	return popup
}

func (p *roundedPopup) setArrowCursor() {
	// Windows does not send WM_SETCURSOR while the mouse is captured.
	if capture, _, _ := menuGetCapture.Call(); capture == p.root.hwnd {
		if cursor := popupArrowCursor(); cursor != 0 {
			menuSetCursor.Call(cursor)
		}
	}
}

func createOwnedMenuPane(owner uintptr, cursor menuPoint) uintptr {
	const wsExToolWindow, wsExNoActivate, wsPopup = 0x80, 0x08000000, 0x80000000
	hwnd, _, _ := menuCreateWindow.Call(wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(popupClassName)), 0, wsPopup,
		uintptr(cursor.x), uintptr(cursor.y), 1, 1, owner, 0, registerPopupClass(), 0)
	return hwnd
}

func (p *roundedPopup) makePane(hwnd uintptr, items []popupItem, parentRow int, work menuRect, cursor menuPoint) *roundedPane {
	pane := &roundedPane{popup: p, hwnd: hwnd, items: items, parentRow: parentRow, selected: -1}
	paint := p.paint
	pad, radius := paint.scale(5), paint.scale(8)
	var width int32
	height := 2 * pad
	for _, item := range items {
		row, ok := paint.measure(item)
		if !ok {
			return nil
		}
		pane.rows = append(pane.rows, row)
		width = max(width, int32(row.width))
		height += int32(row.height)
	}
	width = min(width+2*pad, work.right-work.left)
	if width < paint.scale(80) || height > work.bottom-work.top {
		return nil
	}
	var anchor menuRect
	if parentRow >= 0 {
		anchor = p.root.rowRect(parentRow)
		anchor.top += p.root.bounds.top
		anchor.left = p.root.bounds.left
		anchor.right = p.root.bounds.right
	}
	pane.bounds = placeMenuPane(work, cursor, anchor, parentRow >= 0, width, height)
	clip := roundMenuRegion(width, height, radius, 0)
	pane.inner = roundMenuRegion(width, height, radius, paint.scale(1))
	// SetWindowRgn takes ownership of clip. Keep a matching region for mouse
	// capture hit testing, which otherwise includes the clipped corners.
	pane.hitRegion = roundMenuRegion(width, height, radius, 0)
	if clip == 0 || pane.inner == 0 || pane.hitRegion == 0 {
		deleteMenuRegion(clip)
		pane.deleteRegions()
		return nil
	}
	// HWND_TOPMOST, SWP_NOACTIVATE. The window owns the clip region on success.
	ok, _, _ := menuPosition.Call(hwnd, ^uintptr(0), uintptr(pane.bounds.left), uintptr(pane.bounds.top),
		uintptr(width), uintptr(height), 0x0010)
	if ok == 0 {
		deleteMenuRegion(clip)
		pane.deleteRegions()
		return nil
	}
	if ok, _, _ := menuSetRegion.Call(hwnd, clip, 0); ok == 0 {
		deleteMenuRegion(clip)
		pane.deleteRegions()
		return nil
	}
	popupPanes.Store(hwnd, pane)
	return pane
}

func placeMenuPane(work menuRect, cursor menuPoint, anchor menuRect, child bool, width, height int32) menuRect {
	x, y := cursor.x, cursor.y-height
	if child {
		x, y = anchor.right, anchor.top
		if x+width > work.right {
			x = anchor.left - width
		}
	} else if y < work.top {
		y = cursor.y
	}
	x = max(work.left, min(x, work.right-width))
	y = max(work.top, min(y, work.bottom-height))
	return menuRect{x, y, x + width, y + height}
}

func deleteMenuRegion(region uintptr) {
	if region != 0 {
		menuDeleteGDI.Call(region)
	}
}

func (pane *roundedPane) deleteRegions() {
	deleteMenuRegion(pane.inner)
	deleteMenuRegion(pane.hitRegion)
}

func (p *roundedPopup) close() { p.release(true) }

// On setup failure, keep the root HWND for the native fallback.
func (p *roundedPopup) release(destroyRoot bool) {
	if p.closed {
		return
	}
	p.closed = true
	if capture, _, _ := menuGetCapture.Call(); capture == p.root.hwnd {
		menuReleaseCapture.Call()
	}
	for _, pane := range []*roundedPane{p.child, p.root} {
		if pane == nil {
			continue
		}
		popupPanes.Delete(pane.hwnd)
		pane.deleteRegions()
		if pane == p.root && !destroyRoot {
			menuShowWindow.Call(pane.hwnd, 0)
		} else {
			menuDestroyWindow.Call(pane.hwnd)
		}
	}
	p.paint.close()
}

func popupWindowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if value, ok := popupPanes.Load(hwnd); ok {
		if result, handled := value.(*roundedPane).handleMessage(message, wParam, lParam); handled {
			return result
		}
	}
	result, _, _ := menuDefWindowProc.Call(hwnd, uintptr(message), wParam, lParam)
	return result
}

func (pane *roundedPane) handleMessage(message uint32, wParam, lParam uintptr) (uintptr, bool) {
	p := pane.popup
	switch message {
	case 0x0006: // WM_ACTIVATE
		if pane == p.root && uint16(wParam) == 0 && p.active {
			p.close()
		}
	case 0x0010, 0x001F, 0x007E, 0x0215, 0x02E0: // Close, cancel, display, capture or DPI change.
		if p.active {
			p.close()
		}
	case 0x0014: // WM_ERASEBKGND: paint covers the full region.
		return 1, true
	case 0x0021: // WM_MOUSEACTIVATE
		if pane == p.child {
			return 3, true // MA_NOACTIVATE
		}
		return 0, false
	case 0x000F: // WM_PAINT
		pane.paint()
	case 0x0200, 0x0201, 0x0202, 0x0204, 0x0205, 0x0207, 0x020B: // Mouse move and button messages.
		x := pane.bounds.left + int32(int16(lParam))
		y := pane.bounds.top + int32(int16(lParam>>16))
		pane := p.paneAt(x, y)
		if pane == nil {
			if message == 0x0201 || message == 0x0204 || message == 0x0207 || message == 0x020B {
				p.close()
			}
		} else if message == 0x0200 || message == 0x0202 || message == 0x0205 {
			if message == 0x0200 {
				p.setArrowCursor()
			}
			pane.pointer(x-pane.bounds.left, y-pane.bounds.top, message != 0x0200)
		}
	case 0x0100: // WM_KEYDOWN
		p.key(wParam)
	case 0x0113: // WM_TIMER
		if pane == p.root {
			p.refreshHeading()
		}
	default:
		return 0, false
	}
	return 0, true
}

func (p *roundedPopup) paneAt(x, y int32) *roundedPane {
	// The owned submenu is above its parent if the work area makes them overlap.
	for _, pane := range []*roundedPane{p.child, p.root} {
		if pane != nil && pane.visible {
			b := pane.bounds
			if x >= b.left && x < b.right && y >= b.top && y < b.bottom {
				if inside, _, _ := menuPointInRegion.Call(pane.hitRegion, uintptr(x-b.left), uintptr(y-b.top)); inside != 0 {
					return pane
				}
			}
		}
	}
	return nil
}

func (p *roundedPopup) refreshHeading() {
	st := p.snapshot()
	if st.Status != p.status {
		p.close() // The commands in the open menu describe the old state.
		return
	}
	item := &p.root.items[0]
	if item.heading {
		if label := windowsCountdownStatus(st); label != item.label {
			item.label = label
			p.root.rows[0].text = windows.StringToUTF16Ptr(label)
			p.root.invalidate()
		}
	}
}

func (pane *roundedPane) rowRect(index int) menuRect {
	pad := pane.popup.paint.scale(5)
	top := pad
	for _, row := range pane.rows[:index] {
		top += int32(row.height)
	}
	return menuRect{pad, top, pane.bounds.right - pane.bounds.left - pad, top + int32(pane.rows[index].height)}
}

func (pane *roundedPane) pointer(x, y int32, clicked bool) {
	for i, item := range pane.items {
		r := pane.rowRect(i)
		if x >= r.left && x < r.right && y >= r.top && y < r.bottom && item.selectable() {
			pane.selectRow(i)
			if clicked {
				pane.activate(i)
			} else if len(item.children) > 0 {
				pane.popup.showChild(false)
			}
			return
		}
	}
}

func (item popupItem) selectable() bool { return item.action != nil || len(item.children) > 0 }

func (pane *roundedPane) selectRow(index int) {
	if pane.selected != index {
		pane.selected = index
		if pane == pane.popup.root {
			pane.popup.hideChild()
		}
		pane.invalidate()
	}
}

func (pane *roundedPane) activate(index int) {
	if index < 0 {
		return
	}
	if action := pane.items[index].action; action != nil {
		pane.popup.close()
		go action()
	} else if len(pane.items[index].children) > 0 {
		pane.popup.showChild(true)
	}
}

func (p *roundedPopup) showChild(keyboard bool) {
	child := p.child
	if child == nil || p.root.selected != child.parentRow {
		return
	}
	if !child.visible {
		child.visible = true
		child.selected = -1
		menuShowWindow.Call(child.hwnd, 4) // SW_SHOWNOACTIVATE
	}
	if keyboard && child.selected < 0 {
		child.selectRow(nextMenuRow(child.items, -1, 1))
	}
}

func (p *roundedPopup) hideChild() {
	if p.child != nil && p.child.visible {
		p.child.visible = false
		menuShowWindow.Call(p.child.hwnd, 0)
	}
}

func (p *roundedPopup) key(key uintptr) {
	pane := p.root
	if p.child != nil && p.child.visible {
		pane = p.child
	}
	switch key {
	case menuKeyEscape, menuKeyBackspace, 0x25: // Left
		if pane == p.child {
			p.hideChild()
		} else if key == menuKeyEscape || key == menuKeyBackspace {
			p.close()
		}
	case 0x26: // Up
		pane.selectRow(nextMenuRow(pane.items, pane.selected, -1))
	case 0x28: // Down
		pane.selectRow(nextMenuRow(pane.items, pane.selected, 1))
	case 0x27: // Right
		p.showChild(true)
	case 0x0D, 0x20: // Enter, Space
		pane.activate(pane.selected)
	}
}

func nextMenuRow(items []popupItem, index, step int) int {
	if index < 0 && step < 0 {
		index = 0
	}
	for range items {
		index = (index + step + len(items)) % len(items)
		if items[index].selectable() {
			return index
		}
	}
	return -1
}

func (pane *roundedPane) invalidate() {
	menuInvalidate.Call(pane.hwnd, 0, 0)
}

func (pane *roundedPane) paint() {
	var ps menuPaintStruct
	dc, _, _ := menuBeginPaint.Call(pane.hwnd, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 {
		return
	}
	defer menuEndPaint.Call(pane.hwnd, uintptr(unsafe.Pointer(&ps)))
	width := pane.bounds.right - pane.bounds.left
	height := pane.bounds.bottom - pane.bounds.top
	buffer, _, _ := menuCreateDC.Call(dc)
	if buffer != 0 {
		defer menuDeleteDC.Call(buffer)
		bitmap, _, _ := menuBuffer.Call(dc, uintptr(width), uintptr(height))
		if bitmap != 0 {
			defer menuDeleteGDI.Call(bitmap)
			previous, _, _ := menuSelectGDI.Call(buffer, bitmap)
			if previous != 0 && previous != ^uintptr(0) {
				defer menuSelectGDI.Call(buffer, previous)
				pane.paintContents(buffer, width, height)
				menuCopyBuffer.Call(dc, 0, 0, uintptr(width), uintptr(height), buffer, 0, 0, 0x00CC0020)
				return
			}
		}
	}
	pane.paintContents(dc, width, height)
}

func (pane *roundedPane) paintContents(dc uintptr, width, height int32) {
	paint := pane.popup.paint
	fillMenuRect(dc, &menuRect{right: width, bottom: height}, paint.line)
	menuFillRegion.Call(dc, pane.inner, paint.background)
	for i, row := range pane.rows {
		paint.draw(dc, pane.rowRect(i), row, i == pane.selected, pane.items[i].heading)
	}
}

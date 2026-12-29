package tray

import (
	"errors"
	"fmt"
	"image/color"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
	"tuick-tack/internal/tui/copy"
	"tuick-tack/internal/tui/theme"
)

var (
	tooltipClassName  = windows.StringToUTF16Ptr("TuickTack.TrayTooltip")
	tooltipMonitor    = menuUser32.NewProc("MonitorFromRect")
	tooltipLayerAlpha = menuUser32.NewProc("SetLayeredWindowAttributes")
	tooltipGetStock   = menuGDI32.NewProc("GetStockObject")
	tooltipBrushColor = menuGDI32.NewProc("SetDCBrushColor")
	tooltipWindows    sync.Map // HWND -> *trayTooltipPopup, while the window is alive.
)

var registerTrayTooltipClass = sync.OnceValue(func() uintptr {
	module, _, _ := menuGetModuleHandle.Call(0)
	class := popupWindowClass{
		size:      uint32(unsafe.Sizeof(popupWindowClass{})),
		proc:      windows.NewCallback(trayTooltipPopupProc),
		instance:  module,
		className: tooltipClassName,
	}
	if ok, _, _ := menuRegisterClass.Call(uintptr(unsafe.Pointer(&class))); ok == 0 {
		return 0
	}
	return module
})

type trayTooltipPopup struct {
	hwnd, normal, headline uintptr
	mode                   string
	dpi                    int32
	work, anchor, bounds   menuRect
	content                trayTooltipContent
}

func trayPerMonitorDPI() uintptr {
	if menuSetThreadDPI.Find() == nil {
		const perMonitorV2 = ^uintptr(3)
		previous, _, _ := menuSetThreadDPI.Call(perMonitorV2)
		return previous
	}
	return 0
}

func openTrayTooltipPopup(owner uintptr, mode string, anchor menuRect, content trayTooltipContent) (*trayTooltipPopup, error) {
	if previous := trayPerMonitorDPI(); previous != 0 {
		defer menuSetThreadDPI.Call(previous)
	}
	var monitor struct {
		size       uint32
		rect, work menuRect
		flags      uint32
	}
	monitor.size = uint32(unsafe.Sizeof(monitor))
	handle, _, _ := tooltipMonitor.Call(uintptr(unsafe.Pointer(&anchor)), 2) // MONITOR_DEFAULTTONEAREST
	if ok, _, err := menuGetMonitorInfo.Call(handle, uintptr(unsafe.Pointer(&monitor))); ok == 0 {
		return nil, fmt.Errorf("read the icon's monitor: %w", err)
	}
	module := registerTrayTooltipClass()
	if module == 0 {
		return nil, errors.New("register the custom popup window class")
	}
	const wsExTransparent, wsExToolWindow = 0x20, 0x80
	const wsExLayered, wsExNoActivate, wsPopup = 0x80000, 0x08000000, 0x80000000
	hwnd, _, err := menuCreateWindow.Call(wsExToolWindow|wsExNoActivate|wsExTransparent|wsExLayered,
		uintptr(unsafe.Pointer(tooltipClassName)), 0, wsPopup,
		uintptr(anchor.left), uintptr(anchor.top), 1, 1, owner, 0, module, 0)
	if hwnd == 0 {
		return nil, fmt.Errorf("create the custom popup window: %w", err)
	}
	p := &trayTooltipPopup{hwnd: hwnd, mode: mode, dpi: 96, work: monitor.work, anchor: anchor, content: content}
	if dpi, _, _ := menuGetWindowDPI.Call(hwnd); dpi != 0 {
		p.dpi = int32(dpi)
	}
	p.normal = p.font(13, 400)
	p.headline = p.font(25, 600)
	if p.normal == 0 || p.headline == 0 {
		p.close()
		return nil, errors.New("create the custom popup fonts")
	}
	if ok, _, err := tooltipLayerAlpha.Call(hwnd, 0, 255, 2); ok == 0 { // LWA_ALPHA
		p.close()
		return nil, fmt.Errorf("make the custom popup click-through: %w", err)
	}
	if !p.layout() {
		p.close()
		return nil, errors.New("position the custom popup on screen")
	}
	tooltipWindows.Store(hwnd, p)
	menuShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
	return p, nil
}

func (p *trayTooltipPopup) scale(px int32) int32 {
	return (px*p.dpi + 48) / 96
}

func (p *trayTooltipPopup) font(px int32, weight uintptr) uintptr {
	const defaultCharset, antialiasedQuality = 1, 4
	font, _, _ := menuCreateFont.Call(uintptr(-p.scale(px)), 0, 0, 0, weight, 0, 0, 0,
		defaultCharset, 0, 0, antialiasedQuality, 0, uintptr(unsafe.Pointer(menuFontFace)))
	return font
}

func placeTrayTooltip(work, anchor menuRect, width, height, gap int32) menuRect {
	x := anchor.left + (anchor.right-anchor.left-width)/2
	y := anchor.top - gap - height
	if y < work.top {
		y = anchor.bottom + gap
	}
	x = min(max(x, work.left), work.right-width)
	y = min(max(y, work.top), work.bottom-height)
	return menuRect{x, y, x + width, y + height}
}

func (p *trayTooltipPopup) layout() bool {
	if previous := trayPerMonitorDPI(); previous != 0 {
		defer menuSetThreadDPI.Call(previous)
	}
	width, height := p.scale(155), p.scale(32)
	if p.mode == config.TrayTooltipDetailed {
		width, height = p.scale(204), p.scale(48)
		if p.content.hasProgress {
			height = p.scale(92)
		}
	}
	width = min(width, p.work.right-p.work.left)
	if width <= 2*p.scale(12) || height > p.work.bottom-p.work.top {
		return false
	}
	bounds := placeTrayTooltip(p.work, p.anchor, width, height, p.scale(6))
	clip := roundMenuRegion(width, height, p.scale(9), 0)
	if clip == 0 {
		return false
	}
	if ok, _, _ := menuSetRegion.Call(p.hwnd, clip, 0); ok == 0 {
		deleteMenuRegion(clip)
		return false
	}
	// HWND_TOPMOST, SWP_NOACTIVATE.
	ok, _, _ := menuPosition.Call(p.hwnd, ^uintptr(0), uintptr(bounds.left), uintptr(bounds.top),
		uintptr(width), uintptr(height), 0x0010)
	if ok != 0 {
		p.bounds = bounds
	}
	return ok != 0
}

func (p *trayTooltipPopup) update(content trayTooltipContent) bool {
	if p.content == content {
		return true
	}
	resize := p.mode == config.TrayTooltipDetailed && p.content.hasProgress != content.hasProgress
	p.content = content
	if resize && !p.layout() {
		return false
	}
	menuInvalidate.Call(p.hwnd, 0, 0)
	return true
}

func (p *trayTooltipPopup) close() {
	tooltipWindows.Delete(p.hwnd)
	menuDestroyWindow.Call(p.hwnd)
	for _, font := range []uintptr{p.normal, p.headline} {
		if font != 0 {
			menuDeleteGDI.Call(font)
		}
	}
}

func trayTooltipPopupProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case 0x000F: // WM_PAINT
		var paint menuPaintStruct
		dc, _, _ := menuBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&paint)))
		if dc != 0 {
			if popup, ok := tooltipWindows.Load(hwnd); ok {
				popup.(*trayTooltipPopup).paint(dc)
			}
			menuEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&paint)))
		}
		return 0
	case 0x0014: // WM_ERASEBKGND
		return 1
	case 0x0084: // WM_NCHITTEST
		return ^uintptr(0) // HTTRANSPARENT
	}
	result, _, _ := menuDefWindowProc.Call(hwnd, uintptr(message), wParam, lParam)
	return result
}

func (p *trayTooltipPopup) paint(dc uintptr) {
	width, height := p.bounds.right-p.bounds.left, p.bounds.bottom-p.bounds.top
	buffer, _, _ := menuCreateDC.Call(dc)
	if buffer != 0 {
		defer menuDeleteDC.Call(buffer)
		bitmap, _, _ := menuBuffer.Call(dc, uintptr(width), uintptr(height))
		if bitmap != 0 {
			defer menuDeleteGDI.Call(bitmap)
			if previous, _, _ := menuSelectGDI.Call(buffer, bitmap); previous != 0 && previous != ^uintptr(0) {
				defer menuSelectGDI.Call(buffer, previous)
				p.draw(buffer, width, height)
				menuCopyBuffer.Call(dc, 0, 0, uintptr(width), uintptr(height), buffer, 0, 0, 0x00CC0020) // SRCCOPY
				return
			}
		}
	}
	p.draw(dc, width, height)
}

func (p *trayTooltipPopup) draw(dc uintptr, width, height int32) {
	pal := theme.Get(config.ThemeCatppuccin)
	accent := pal.Accent
	switch p.content.state {
	case engine.Running:
		accent = color.RGBA{R: 0xA6, G: 0xE3, B: 0xA1, A: 0xFF} // Catppuccin green
	case engine.Paused:
		accent = pal.Warn
	case engine.Finished:
		accent = pal.Accent2
	}
	saved, _, _ := menuSaveDC.Call(dc)
	if saved == 0 {
		return
	}
	defer menuRestoreDC.Call(dc, saved)
	menuSetBkMode.Call(dc, 1)               // TRANSPARENT
	brush, _, _ := tooltipGetStock.Call(18) // DC_BRUSH
	fill := func(r menuRect, color uintptr) {
		tooltipBrushColor.Call(dc, color)
		fillMenuRect(dc, &r, brush)
	}
	text := func(str string, r menuRect, font, color uintptr) {
		menuSelectGDI.Call(dc, font)
		menuSetText.Call(dc, color)
		drawMenuText(dc, windows.StringToUTF16Ptr(str), &r, dtSingleLine|dtVCenter|dtNoPrefix|dtEndEllipsis)
	}
	border := p.scale(1)
	fill(menuRect{0, 0, width, height}, menuColor(pal.Border))
	if inner := roundMenuRegion(width, height, p.scale(9), border); inner != 0 {
		tooltipBrushColor.Call(dc, menuColor(pal.BG))
		menuFillRegion.Call(dc, inner, brush)
		deleteMenuRegion(inner)
	}
	left, right := p.scale(12), width-p.scale(12)
	dot := p.scale(6)
	if p.mode == config.TrayTooltipCompact {
		y := (height - dot) / 2
		fill(menuRect{left, y, left + dot, y + dot}, menuColor(accent))
		line := p.content.primary
		if p.content.state == engine.Running || p.content.state == engine.Paused {
			line = copy.T(copy.TrayHoverStatusLine, line, p.content.status)
		}
		text(line, menuRect{left + p.scale(13), 0, right, height}, p.normal, menuColor(pal.Text))
		return
	}
	if !p.content.hasProgress {
		text(p.content.primary, menuRect{left, 0, right, height}, p.headline, menuColor(pal.Text))
		return
	}
	fill(menuRect{left, p.scale(13), left + dot, p.scale(13) + dot}, menuColor(accent))
	text(p.content.status, menuRect{left + p.scale(13), p.scale(7), right, p.scale(25)}, p.normal, menuColor(pal.Muted))
	text(p.content.primary, menuRect{left, p.scale(25), right, p.scale(54)}, p.headline, menuColor(pal.Text))
	bar := menuRect{left, p.scale(58), right, p.scale(62)}
	fill(bar, menuColor(pal.Border))
	bar.right = left + (right-left)*int32(p.content.progress)/100
	if bar.right > left {
		fill(bar, menuColor(accent))
	}
	text(p.content.context, menuRect{left, p.scale(67), right, p.scale(86)}, p.normal, menuColor(pal.Muted))
}

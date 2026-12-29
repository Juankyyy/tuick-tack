package tray

import (
	"errors"
	"fmt"
	"image/color"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
	"tuick-tack/internal/tui/bigfont"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/theme"
)

var (
	tooltipClassName  = windows.StringToUTF16Ptr("TuickTack.TrayTooltip")
	tooltipMonitor    = menuUser32.NewProc("MonitorFromRect")
	tooltipLayerAlpha = menuUser32.NewProc("SetLayeredWindowAttributes")
	tooltipGetStock   = menuGDI32.NewProc("GetStockObject")
	tooltipBrushColor = menuGDI32.NewProc("SetDCBrushColor")
	tooltipCircle     = menuGDI32.NewProc("CreateEllipticRgn")
	tooltipFontFace   = windows.StringToUTF16Ptr("Consolas")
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
	hwnd, normal, bold   uintptr
	mode                 string
	dpi, primaryWidth    int32
	work, anchor, bounds menuRect
	content              trayTooltipContent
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
	p.normal = p.font(12, 400)
	p.bold = p.font(14, 700)
	if p.normal == 0 || p.bold == 0 {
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
	const fixedModern = 0x31 // FIXED_PITCH | FF_MODERN
	font, _, _ := menuCreateFont.Call(uintptr(-p.scale(px)), 0, 0, 0, weight, 0, 0, 0,
		defaultCharset, 0, 0, antialiasedQuality, fixedModern, uintptr(unsafe.Pointer(tooltipFontFace)))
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
	width, height := p.scale(212), p.scale(89)
	if !p.detailed() {
		width, height = p.measureInline(), p.scale(28)
	}
	width = min(width, p.work.right-p.work.left)
	if width <= 2*p.scale(11) || height > p.work.bottom-p.work.top {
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
	wasDetailed := p.detailed()
	oldPrimary, oldStatus := p.content.inlineText()
	primary, status := content.inlineText()
	p.content = content
	resize := wasDetailed != p.detailed() || (!p.detailed() &&
		(len(primary) != len(oldPrimary) || len(status) != len(oldStatus)))
	if resize && !p.layout() {
		return false
	}
	menuInvalidate.Call(p.hwnd, 0, 0)
	return true
}

func (p *trayTooltipPopup) detailed() bool {
	return p.mode == config.TrayTooltipDetailed && p.content.hasProgress
}

func (c trayTooltipContent) inlineText() (primary, status string) {
	if c.state == engine.Running || c.state == engine.Paused {
		status = strings.ToUpper(c.status)
	}
	return strings.ToUpper(c.primary), status
}

func (p *trayTooltipPopup) measureInline() int32 {
	dc, _, _ := menuCreateDC.Call(0)
	if dc == 0 {
		return 0
	}
	defer menuDeleteDC.Call(dc)
	primary, status := p.content.inlineText()
	menuSelectGDI.Call(dc, p.bold)
	p.primaryWidth = tooltipTextWidth(dc, primary)
	width := 2*p.scale(11) + p.scale(6) + p.scale(7) + p.primaryWidth
	if status != "" {
		menuSelectGDI.Call(dc, p.normal)
		width += p.scale(8) + tooltipTextWidth(dc, status)
	}
	return width
}

func tooltipTextWidth(dc uintptr, text string) int32 {
	var bounds menuRect
	drawMenuText(dc, windows.StringToUTF16Ptr(text), &bounds, dtCalcRect|dtSingleLine|dtNoPrefix)
	return bounds.right
}

func (p *trayTooltipPopup) close() {
	tooltipWindows.Delete(p.hwnd)
	menuDestroyWindow.Call(p.hwnd)
	for _, font := range []uintptr{p.normal, p.bold} {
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
	left, right := p.scale(11), width-p.scale(11)
	dot, gap := p.scale(6), p.scale(7)
	lineHeight := p.scale(28)
	if circle, _, _ := tooltipCircle.Call(uintptr(left), uintptr((lineHeight-dot)/2),
		uintptr(left+dot), uintptr((lineHeight-dot)/2+dot)); circle != 0 {
		tooltipBrushColor.Call(dc, menuColor(accent))
		menuFillRegion.Call(dc, circle, brush)
		deleteMenuRegion(circle)
	}
	labelX := left + dot + gap
	if !p.detailed() {
		primary, status := p.content.inlineText()
		end := min(labelX+p.primaryWidth, right)
		primaryInk := pal.Text
		if status == "" {
			primaryInk = accent
		}
		text(primary, menuRect{labelX, 0, end, height}, p.bold, menuColor(primaryInk))
		if statusX := end + p.scale(8); status != "" && statusX < right {
			text(status, menuRect{statusX, 0, right, height}, p.normal, menuColor(pal.Muted))
		}
		return
	}
	text(strings.ToUpper(p.content.status), menuRect{labelX, 0, right, lineHeight}, p.bold, menuColor(accent))
	clock := tooltipClock(p.content, pal)
	if cellSize := min(p.scale(3), (right-left)/int32(clock.W)); cellSize > 0 {
		for y := 0; y < clock.H; y++ {
			top := p.scale(29) + int32(y)*cellSize
			for x := 0; x < clock.W; x++ {
				cell := clock.At(x, y)
				if cell.HasFG {
					start := left + int32(x)*cellSize
					fill(menuRect{start, top, start + cellSize, top + cellSize}, menuColor(cell.FG))
				}
			}
		}
	}
	bar := menuRect{left, p.scale(59), right, p.scale(63)}
	fill(bar, menuColor(pal.Panel))
	barWidth := right - left
	filled := barWidth * int32(p.content.progress) / 100
	for x := int32(0); x < filled; x++ {
		mix := float64(x) / float64(max(1, filled-1))
		ink := theme.Lerp(accent, pal.Accent2, mix)
		fill(menuRect{left + x, bar.top, left + x + 1, bar.bottom}, menuColor(ink))
	}
	markInk := menuColor(theme.Lerp(pal.Border, pal.Text, 0.55))
	dash := max(1, (bar.bottom-bar.top)/3)
	for _, percent := range [...]int{25, 50, 75} {
		if p.content.progress >= percent {
			continue
		}
		x := left + barWidth*int32(percent)/100
		end := min(x+p.scale(1), right)
		fill(menuRect{x, bar.top, end, bar.top + dash}, markInk)
		fill(menuRect{x, bar.bottom - dash, end, bar.bottom}, markInk)
	}
	footer := menuRect{left, p.scale(69), right, p.scale(84)}
	if p.content.endsAt != "" {
		menuSelectGDI.Call(dc, p.normal)
		endWidth := tooltipTextWidth(dc, p.content.endsAt)
		endX := max(left, right-endWidth)
		text(p.content.endsAt, menuRect{endX, footer.top, right, footer.bottom}, p.normal, menuColor(pal.Muted))
		footer.right = endX - p.scale(8)
	}
	if footer.right > left {
		text(p.content.context, footer, p.normal, menuColor(pal.Muted))
	}
}

func tooltipClock(content trayTooltipContent, pal theme.Theme) *canvas.Canvas {
	width := bigfont.Width(content.primary, 1)
	proportional := content.state == engine.Finished
	if proportional {
		width = bigfont.WidthProportional(content.primary, 1)
	}
	clock := canvas.New(width, bigfont.GlyphH)
	bigfont.Draw(clock, 0, 0, content.primary, bigfont.Options{
		Top: pal.Text, Bottom: pal.Accent, Proportional: proportional,
	})
	return clock
}

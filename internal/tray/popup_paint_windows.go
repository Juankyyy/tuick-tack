package tray

import (
	"image/color"
	"unsafe"

	"golang.org/x/sys/windows"

	"tuick-tack/internal/config"
	"tuick-tack/internal/tui/theme"
)

var (
	menuGetWindowDPI = menuUser32.NewProc("GetDpiForWindow")
	menuFillRect     = menuUser32.NewProc("FillRect")
	menuDrawText     = menuUser32.NewProc("DrawTextW")

	menuCreateDC    = menuGDI32.NewProc("CreateCompatibleDC")
	menuDeleteDC    = menuGDI32.NewProc("DeleteDC")
	menuSaveDC      = menuGDI32.NewProc("SaveDC")
	menuRestoreDC   = menuGDI32.NewProc("RestoreDC")
	menuCreateFont  = menuGDI32.NewProc("CreateFontW")
	menuCreateBrush = menuGDI32.NewProc("CreateSolidBrush")
	menuDeleteGDI   = menuGDI32.NewProc("DeleteObject")
	menuSelectGDI   = menuGDI32.NewProc("SelectObject")
	menuSetBkMode   = menuGDI32.NewProc("SetBkMode")
	menuSetText     = menuGDI32.NewProc("SetTextColor")
	menuRoundRegion = menuGDI32.NewProc("CreateRoundRectRgn")
	menuFillRegion  = menuGDI32.NewProc("FillRgn")
	menuBuffer      = menuGDI32.NewProc("CreateCompatibleBitmap")
	menuCopyBuffer  = menuGDI32.NewProc("BitBlt")

	menuFontFace     = windows.StringToUTF16Ptr("Segoe UI")
	menuSubmenuArrow = windows.StringToUTF16Ptr("›")
)

type popupPaint struct {
	dpi                        int32
	font, measureDC            uintptr
	background, selected, line uintptr
	text, accent, muted        uintptr
}

type paintedMenuItem struct {
	text    *uint16
	width   uint32
	height  uint32
	submenu bool
}

const (
	dtVCenter     = 0x0004
	dtSingleLine  = 0x0020
	dtCalcRect    = 0x0400
	dtNoPrefix    = 0x0800
	dtEndEllipsis = 0x8000
)

func newPopupPaint(owner uintptr) *popupPaint {
	const defaultDPI = 96
	p := &popupPaint{dpi: defaultDPI}
	if menuGetWindowDPI.Find() == nil {
		if dpi, _, _ := menuGetWindowDPI.Call(owner); dpi != 0 {
			p.dpi = int32(dpi)
		}
	}
	palette := theme.Get(config.ThemeCatppuccin)
	p.background, _, _ = menuCreateBrush.Call(menuColor(palette.BG))
	p.selected, _, _ = menuCreateBrush.Call(menuColor(palette.Panel))
	p.line, _, _ = menuCreateBrush.Call(menuColor(palette.Border))
	p.text = menuColor(palette.Text)
	p.accent = menuColor(palette.Accent2)
	p.muted = menuColor(palette.Muted)
	p.measureDC, _, _ = menuCreateDC.Call(0)

	const fwNormal, defaultCharset, clearTypeQuality = 400, 1, 5
	p.font, _, _ = menuCreateFont.Call(uintptr(-p.scale(13)), 0, 0, 0, fwNormal, 0, 0, 0,
		defaultCharset, 0, 0, clearTypeQuality, 0,
		uintptr(unsafe.Pointer(menuFontFace)))
	if p.background == 0 || p.selected == 0 || p.line == 0 || p.measureDC == 0 || p.font == 0 {
		p.close()
		return nil
	}
	if prev, _, _ := menuSelectGDI.Call(p.measureDC, p.font); prev == 0 || prev == ^uintptr(0) {
		p.close()
		return nil
	}
	return p
}

func menuColor(c color.RGBA) uintptr {
	return uintptr(c.R) | uintptr(c.G)<<8 | uintptr(c.B)<<16
}

func (p *popupPaint) scale(px int32) int32 {
	return (px*p.dpi + 48) / 96
}

func (p *popupPaint) close() {
	if p.measureDC != 0 {
		menuDeleteDC.Call(p.measureDC)
	}
	for _, handle := range []uintptr{p.font, p.background, p.selected, p.line} {
		if handle != 0 {
			menuDeleteGDI.Call(handle)
		}
	}
}

func (p *popupPaint) measure(item popupItem) (paintedMenuItem, bool) {
	entry := paintedMenuItem{height: uint32(p.scale(7)), submenu: len(item.children) > 0}
	if item.label != "" {
		entry.text = windows.StringToUTF16Ptr(item.label)
		var bounds menuRect
		if !drawMenuText(p.measureDC, entry.text, &bounds, dtCalcRect|dtSingleLine|dtNoPrefix) {
			return paintedMenuItem{}, false
		}
		entry.width = uint32(max(p.scale(146), bounds.right+p.scale(32)))
		entry.height = uint32(max(p.scale(29), bounds.bottom+p.scale(10)))
	}
	return entry, true
}

func (p *popupPaint) draw(dc uintptr, r menuRect, entry paintedMenuItem, selected, heading bool) bool {
	const transparent = 1
	saved, _, _ := menuSaveDC.Call(dc)
	if saved == 0 {
		return false
	}
	defer menuRestoreDC.Call(dc, saved)

	text := p.text
	if heading {
		text = p.muted
	}
	if selected {
		text = p.accent
		if !fillMenuRect(dc, &r, p.selected) {
			return false
		}
	}
	r.left += p.scale(10)
	r.right -= p.scale(10)
	if entry.text == nil {
		r.top += (r.bottom - r.top) / 2
		r.bottom = r.top + p.scale(1)
		return fillMenuRect(dc, &r, p.line)
	}
	menuSelectGDI.Call(dc, p.font)
	menuSetBkMode.Call(dc, transparent)
	menuSetText.Call(dc, text)

	if entry.submenu {
		arrow := r
		arrow.left = arrow.right - p.scale(14)
		r.right = arrow.left
		if !drawMenuText(dc, menuSubmenuArrow, &arrow, dtVCenter|dtSingleLine|dtNoPrefix) {
			return false
		}
	}
	return drawMenuText(dc, entry.text, &r, dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipsis)
}

func roundMenuRegion(width, height, radius, inset int32) uintptr {
	diameter := uintptr(max(2, 2*(radius-inset)))
	region, _, _ := menuRoundRegion.Call(uintptr(inset), uintptr(inset),
		uintptr(width-inset), uintptr(height-inset), diameter, diameter)
	return region
}

func fillMenuRect(dc uintptr, r *menuRect, brush uintptr) bool {
	ok, _, _ := menuFillRect.Call(dc, uintptr(unsafe.Pointer(r)), brush)
	return ok != 0
}

func drawMenuText(dc uintptr, text *uint16, r *menuRect, flags uintptr) bool {
	height, _, _ := menuDrawText.Call(dc, uintptr(unsafe.Pointer(text)), ^uintptr(0),
		uintptr(unsafe.Pointer(r)), flags)
	return height != 0
}

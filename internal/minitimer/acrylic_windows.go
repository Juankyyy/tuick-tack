//go:build windows

package minitimer

import (
	"image/color"
	"math"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"tuick-tack/internal/tui/canvas"
)

const (
	wcaAccentPolicy        = 19
	accentDisabled         = 0
	accentAcrylicBlur      = 4
	accentClipToRegion     = 0x10
	acrylicNeutralGradient = 0x77000000 // ABGR: a neutral dark base for the clock's light ink
	spiGetHighContrast     = 0x0042
	highContrastOn         = 0x00000001
)

var (
	procSetWindowCompositionAttribute = user32.NewProc("SetWindowCompositionAttribute")
	procCreateDIBSection              = gdi32.NewProc("CreateDIBSection")
	procExtCreateRegion               = gdi32.NewProc("ExtCreateRegion")

	combase                 = windows.NewLazySystemDLL("combase.dll")
	procRoInitialize        = combase.NewProc("RoInitialize")
	procRoUninitialize      = combase.NewProc("RoUninitialize")
	procRoActivateInstance  = combase.NewProc("RoActivateInstance")
	procWindowsCreateString = combase.NewProc("WindowsCreateString")
	procWindowsDeleteString = combase.NewProc("WindowsDeleteString")

	uiSettings4IID = windows.GUID{
		Data1: 0x52bb3002, Data2: 0x919b, Data3: 0x4d6b,
		Data4: [8]byte{0x9b, 0x78, 0x8d, 0xd6, 0x6f, 0xf4, 0xb9, 0x3b},
	}
)

func (w *Widget) syncAcrylic(requested bool) {
	if !requested {
		w.acrylicTried = false
		w.disableAcrylic()
		return
	}
	if w.acrylicTried {
		return
	}
	w.acrylicTried = true
	if windows.RtlGetVersion().BuildNumber < 22621 || acrylicHighContrast() || !transparencyEffectsEnabled() {
		w.disableAcrylic()
		return
	}
	if !setWindowAccent(w.hwnd, accentAcrylicBlur, acrylicNeutralGradient) {
		w.disableAcrylic()
		return
	}
	if !w.acrylic {
		w.acrylic = true
		w.releaseFrame()
	}
}

func (w *Widget) disableAcrylic() {
	if !w.acrylic {
		return
	}
	setWindowAccent(w.hwnd, accentDisabled, 0)
	w.acrylic = false
	w.releaseFrame()
}

func setWindowAccent(hwnd windows.Handle, state, gradient uint32) bool {
	// The documented DWM system backdrop is flat on the inactive widget.
	// Windows' accent policy can blur this layered popup and honor its fade,
	// but its payload is undocumented, so keep it optional.
	if procSetWindowCompositionAttribute.Find() != nil {
		return false
	}
	policy := struct {
		state, flags, gradient, animation uint32
	}{state: state, gradient: gradient}
	if state == accentAcrylicBlur {
		// Without this flag the effect can cover the entire window rectangle
		// even when SetWindowRgn clips the window's GDI content.
		policy.flags = accentClipToRegion
	}
	data := struct {
		attribute uint32
		policy    unsafe.Pointer
		size      uintptr
	}{wcaAccentPolicy, unsafe.Pointer(&policy), unsafe.Sizeof(policy)}
	ok, _, _ := procSetWindowCompositionAttribute.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&data)))
	return ok != 0
}

// transparencyEffectsEnabled queries Windows.UI.ViewManagement.UISettings on
// the widget's OS thread, without changing the Windows setting.
func transparencyEffectsEnabled() bool {
	const roInitSingleThreaded = 0
	const rpcChangedMode = 0x80010106
	hr, _, _ := procRoInitialize.Call(roInitSingleThreaded)
	if int32(hr) >= 0 {
		defer procRoUninitialize.Call()
	} else if uint32(hr) != rpcChangedMode {
		return false
	}

	class, err := windows.UTF16FromString("Windows.UI.ViewManagement.UISettings")
	if err != nil {
		return false
	}
	var name uintptr
	hr, _, _ = procWindowsCreateString.Call(
		uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)-1), uintptr(unsafe.Pointer(&name)))
	if int32(hr) < 0 {
		return false
	}
	defer procWindowsDeleteString.Call(name)

	var settings *struct{ methods *[3]uintptr }
	hr, _, _ = procRoActivateInstance.Call(name, uintptr(unsafe.Pointer(&settings)))
	if int32(hr) < 0 || settings == nil {
		return false
	}
	const queryInterface, release = 0, 2
	defer syscall.SyscallN(settings.methods[release], uintptr(unsafe.Pointer(settings)))

	var settings4 *struct{ methods *[7]uintptr }
	hr, _, _ = syscall.SyscallN(settings.methods[queryInterface], uintptr(unsafe.Pointer(settings)),
		uintptr(unsafe.Pointer(&uiSettings4IID)), uintptr(unsafe.Pointer(&settings4)))
	if int32(hr) < 0 || settings4 == nil {
		return false
	}
	defer syscall.SyscallN(settings4.methods[release], uintptr(unsafe.Pointer(settings4)))
	const getAdvancedEffectsEnabled = 6 // first method after IInspectable
	var enabled uint8
	hr, _, _ = syscall.SyscallN(settings4.methods[getAdvancedEffectsEnabled],
		uintptr(unsafe.Pointer(settings4)), uintptr(unsafe.Pointer(&enabled)))
	return int32(hr) >= 0 && enabled != 0
}

func acrylicHighContrast() bool {
	settings := struct {
		size, flags uint32
		scheme      *uint16
	}{}
	settings.size = uint32(unsafe.Sizeof(settings))
	ok, _, _ := procSystemParametersInfoW.Call(
		spiGetHighContrast, uintptr(settings.size), uintptr(unsafe.Pointer(&settings)), 0)
	return ok != 0 && settings.flags&highContrastOn != 0
}

func createAcrylicBitmap(hdc windows.Handle, width, height int) (uintptr, []uint32) {
	// BITMAPINFOHEADER with a negative height gives a top-down 32-bit BGRA DIB.
	header := struct {
		size            uint32
		width, height   int32
		planes, depth   uint16
		compression     uint32
		imageSize       uint32
		xPels, yPels    int32
		used, important uint32
	}{width: int32(width), height: -int32(height), planes: 1, depth: 32}
	header.size = uint32(unsafe.Sizeof(header))
	var bits *uint32
	bitmap, _, _ := procCreateDIBSection.Call(
		uintptr(hdc), uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		return 0, nil
	}
	if bits == nil {
		procDeleteObject.Call(bitmap)
		return 0, nil
	}
	return bitmap, unsafe.Slice(bits, width*height)
}

func (w *Widget) paintAcrylic(hdc windows.Handle, l Layout, grid *canvas.Canvas, border color.RGBA) bool {
	mem := w.frameDC(hdc, l.Width, l.Height)
	if mem == 0 {
		return false
	}
	drawAcrylicPixels(w.memPixels, l, grid, opaqueAcrylicPixel(border))
	ok, _, _ := procBitBlt.Call(
		uintptr(hdc), 0, 0, uintptr(l.Width), uintptr(l.Height), uintptr(mem), 0, 0, srcCopy)
	procGdiFlush.Call() // Finish reading the DIB before the next CPU write.
	return ok != 0
}

// acrylicInset gives the first covered pixel in a row of the rounded outline.
// The window region and the visible border use the same pixel centers.
func acrylicInset(row, height, radius int) int {
	edge := min(row, height-1-row)
	if edge >= radius {
		return 0
	}
	dy := float64(radius-edge) - 0.5
	return int(math.Ceil(float64(radius) - math.Sqrt(float64(radius*radius)-dy*dy) - 0.5))
}

func acrylicWindowRegion(l Layout) uintptr {
	// ExtCreateRegion expects a 32-byte RGNDATAHEADER followed by sorted,
	// non-overlapping RECTs. The first two entries encode its four DWORDs
	// (size, RDH_RECTANGLES, count, byte size) and bounding rectangle.
	const rectSize = int(unsafe.Sizeof(rect{}))
	rows := make([]rect, 2+l.Height)
	rows[0] = rect{Left: int32(2 * rectSize), Top: 1, Right: int32(l.Height), Bottom: int32(l.Height * rectSize)}
	rows[1] = rect{Right: int32(l.Width), Bottom: int32(l.Height)}
	radius := 2 * cornerRadius(l.Cell)
	for y := 0; y < l.Height; y++ {
		inset := acrylicInset(y, l.Height, radius)
		rows[y+2] = rect{Left: int32(inset), Top: int32(y), Right: int32(l.Width - inset), Bottom: int32(y + 1)}
	}
	rgn, _, _ := procExtCreateRegion.Call(0, uintptr(len(rows)*rectSize), uintptr(unsafe.Pointer(&rows[0])))
	return rgn
}

func drawAcrylicPixels(pixels []uint32, l Layout, grid *canvas.Canvas, border uint32) {
	clear(pixels) // Let the neutral backdrop show through the whole interior.
	radius := 2 * cornerRadius(l.Cell)
	for y := 0; y < l.Height; y++ {
		outer := acrylicInset(y, l.Height, radius)
		row := pixels[y*l.Width : (y+1)*l.Width]
		if y == 0 || y == l.Height-1 {
			for x := outer; x < l.Width-outer; x++ {
				row[x] = border
			}
			continue
		}
		inner := 1 + acrylicInset(y-1, l.Height-2, radius-1)
		for x := outer; x < inner; x++ {
			row[x], row[l.Width-1-x] = border, border
		}
	}
	paintWidgetPixels(l, grid, func(x, y, size int, ink color.RGBA) {
		pixel := opaqueAcrylicPixel(ink)
		for py := y; py < min(y+size, l.Height); py++ {
			for px := x; px < min(x+size, l.Width); px++ {
				pixels[py*l.Width+px] = pixel
			}
		}
	})
}

func opaqueAcrylicPixel(c color.RGBA) uint32 {
	return 0xff000000 | uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
}

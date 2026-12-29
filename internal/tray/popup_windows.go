package tray

import (
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"

	"tuick-tack/internal/engine"
)

var (
	menuUser32 = windows.NewLazySystemDLL("user32.dll")
	menuGDI32  = windows.NewLazySystemDLL("gdi32.dll")

	menuCreateWindow    = menuUser32.NewProc("CreateWindowExW")
	menuDestroyWindow   = menuUser32.NewProc("DestroyWindow")
	menuRegisterClass   = menuUser32.NewProc("RegisterClassExW")
	menuDefWindowProc   = menuUser32.NewProc("DefWindowProcW")
	menuGetCursorPos    = menuUser32.NewProc("GetCursorPos")
	menuSetForeground   = menuUser32.NewProc("SetForegroundWindow")
	menuPostMessage     = menuUser32.NewProc("PostMessageW")
	menuSetThreadDPI    = menuUser32.NewProc("SetThreadDpiAwarenessContext")
	menuCreatePopup     = menuUser32.NewProc("CreatePopupMenu")
	menuDestroyPopup    = menuUser32.NewProc("DestroyMenu")
	menuInsertItem      = menuUser32.NewProc("InsertMenuItemW")
	menuTrackPopup      = menuUser32.NewProc("TrackPopupMenuEx")
	menuSetHook         = menuUser32.NewProc("SetWindowsHookExW")
	menuUnhook          = menuUser32.NewProc("UnhookWindowsHookEx")
	menuNextHook        = menuUser32.NewProc("CallNextHookEx")
	menuSystemParams    = menuUser32.NewProc("SystemParametersInfoW")
	menuGetKeyState     = menuUser32.NewProc("GetAsyncKeyState")
	menuGetModuleHandle = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW")

	popupClassName = windows.StringToUTF16Ptr("TuickTack.TrayMenu")
	narratorMutex  = windows.StringToUTF16Ptr("NarratorRunning")
	popupPanes     sync.Map // HWND -> *roundedPane, while the popup is alive.
	nativeMenuHook = windows.NewCallback(nativeMenuMessageFilter)
)

const (
	menuKeyBackspace = 0x08
	menuKeyEscape    = 0x1B
	menuWHMsgFilter  = ^uintptr(0) // WH_MSGFILTER (-1)
	menuMSGFMenu     = 2           // MSGF_MENU
)

type popupItem struct {
	label    string
	action   func()
	children []popupItem
	heading  bool
}

type menuPoint struct{ x, y int32 }
type menuRect struct{ left, top, right, bottom int32 }

// menuMessage mirrors Win32 MSG for the native menu message filter.
type menuMessage struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	point   menuPoint
	private uint32
}

type popupWindowClass struct {
	size, style                uint32
	proc                       uintptr
	classExtra, windowExtra    int32
	instance, icon, cursor, bg uintptr
	menuName, className        *uint16
	smallIcon                  uintptr
}

type popupItemInfo struct {
	size, mask, kind, state, id uint32
	submenu, checked, unchecked uintptr
	data                        uintptr
	text                        *uint16
	textLength                  uint32
	bitmap                      uintptr
}

var popupArrowCursor = sync.OnceValue(func() uintptr {
	cursor, _, _ := menuLoadCursor.Call(0, 32512) // IDC_ARROW
	return cursor
})

var registerPopupClass = sync.OnceValue(func() uintptr {
	module, _, _ := menuGetModuleHandle.Call(0)
	if module == 0 {
		return 0
	}
	class := popupWindowClass{
		size:      uint32(unsafe.Sizeof(popupWindowClass{})),
		proc:      windows.NewCallback(popupWindowProc),
		instance:  module,
		cursor:    popupArrowCursor(),
		className: popupClassName,
	}
	if ok, _, _ := menuRegisterClass.Call(uintptr(unsafe.Pointer(&class))); ok == 0 {
		return 0
	}
	return module
})

// showWindowsMenu runs on the systray message-loop thread. The rounded popup
// uses that same loop; the standard menu is the accessibility fallback.
func showWindowsMenu(items []popupItem, status engine.Status, snapshot func() engine.State) (*roundedPopup, func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// DPI awareness is local to this popup and must not change the daemon's
	// other windows. Read screen coordinates in the same context as the owner.
	if menuSetThreadDPI.Find() == nil {
		const perMonitorV2 = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
		if previous, _, _ := menuSetThreadDPI.Call(perMonitorV2); previous != 0 {
			defer menuSetThreadDPI.Call(previous)
		}
	}
	var cursor menuPoint
	if ok, _, _ := menuGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok == 0 {
		return nil, nil
	}

	var owner uintptr
	if module := registerPopupClass(); module != 0 {
		owner = createPopupOwner(popupClassName, module, cursor)
	}
	if owner != 0 && !useNativeMenu() {
		if popup := openRoundedPopup(owner, cursor, items, status, snapshot); popup != nil {
			return popup, nil
		}
	}
	if owner == 0 {
		owner = createPopupOwner(windows.StringToUTF16Ptr("STATIC"), 0, cursor)
		if owner == 0 {
			return nil, nil
		}
	}
	defer func() {
		const wmClose = 0x0010
		// Let the queued WM_NULL reach the owner before destroying it.
		if ok, _, _ := menuPostMessage.Call(owner, wmClose, 0, 0); ok == 0 {
			menuDestroyWindow.Call(owner)
		}
	}()

	return nil, trackWindowsMenu(owner, cursor, items)
}

func createPopupOwner(class *uint16, module uintptr, cursor menuPoint) uintptr {
	const wsExToolWindow, wsPopup = 0x80, 0x80000000
	hwnd, _, _ := menuCreateWindow.Call(wsExToolWindow, uintptr(unsafe.Pointer(class)), 0, wsPopup,
		uintptr(cursor.x), uintptr(cursor.y), 1, 1, 0, 0, module, 0)
	runtime.KeepAlive(class)
	return hwnd
}

func systemHighContrast() bool {
	const spiGetHighContrast, highContrastOn = 0x0042, 0x00000001
	var settings struct {
		size, flags uint32
		scheme      *uint16
	}
	settings.size = uint32(unsafe.Sizeof(settings))
	// Only read the flags. Windows can return a system-owned scheme string;
	// freeing it corrupts the heap on repeated calls.
	ok, _, _ := menuSystemParams.Call(spiGetHighContrast, uintptr(settings.size), uintptr(unsafe.Pointer(&settings)), 0)
	return ok == 0 || settings.flags&highContrastOn != 0
}

func useNativeMenu() bool {
	const vkShift, spiGetScreenReader = 0x10, 0x0046
	keyState, _, _ := menuGetKeyState.Call(vkShift)
	if uint16(keyState)&0x8000 != 0 || systemHighContrast() {
		return true
	}
	var screenReader int32
	menuSystemParams.Call(spiGetScreenReader, 0, uintptr(unsafe.Pointer(&screenReader)), 0)
	if screenReader != 0 {
		return true
	}
	// Windows Narrator does not set SPI_GETSCREENREADER.
	if mutex, err := windows.OpenMutex(windows.SYNCHRONIZE, false, narratorMutex); err == nil {
		_ = windows.CloseHandle(mutex)
		return true
	}
	return false
}

func trackWindowsMenu(owner uintptr, cursor menuPoint, items []popupItem) func() {
	// Index zero means no command (dismissal). Submenus and separators have no action.
	actions := []func(){nil}
	menu := buildWindowsPopup(items, &actions)
	if menu == 0 {
		return nil
	}
	defer menuDestroyPopup.Call(menu)

	const tpmRightButton, tpmBottomAlign, tpmReturnCmd = 0x0002, 0x0020, 0x0100
	menuSetForeground.Call(owner)
	// Only filter the tray thread while Windows is tracking this popup.
	if hook, _, _ := menuSetHook.Call(menuWHMsgFilter, nativeMenuHook, 0, uintptr(windows.GetCurrentThreadId())); hook != 0 {
		defer menuUnhook.Call(hook)
	}
	cmd, _, _ := menuTrackPopup.Call(menu, tpmRightButton|tpmBottomAlign|tpmReturnCmd,
		uintptr(cursor.x), uintptr(cursor.y), owner, 0)
	// Required for subsequent notification-area menus to dismiss properly.
	menuPostMessage.Call(owner, 0, 0, 0) // WM_NULL
	if cmd >= uintptr(len(actions)) {
		return nil
	}
	return actions[cmd]
}

func nativeMenuMessageFilter(code int32, wParam uintptr, msg *menuMessage) uintptr {
	const wmKeyDown, wmKeyUp = 0x0100, 0x0101
	if code == menuMSGFMenu && msg != nil && msg.wParam == menuKeyBackspace {
		switch msg.message {
		case wmKeyDown, wmKeyUp:
			msg.wParam = menuKeyEscape
		}
	}
	result, _, _ := menuNextHook.Call(0, uintptr(code), wParam, uintptr(unsafe.Pointer(msg)))
	return result
}

func buildWindowsPopup(items []popupItem, actions *[]func()) uintptr {
	menu, _, _ := menuCreatePopup.Call()
	if menu == 0 {
		return 0
	}
	for position, item := range items {
		if !insertWindowsPopupItem(menu, position, item, actions) {
			menuDestroyPopup.Call(menu)
			return 0
		}
	}
	return menu
}

func insertWindowsPopupItem(menu uintptr, position int, item popupItem, actions *[]func()) bool {
	const (
		miimState    = 0x01
		miimID       = 0x02
		miimSubmenu  = 0x04
		miimString   = 0x40
		miimFType    = 0x100
		mftSeparator = 0x800
		mfsDisabled  = 0x03
	)
	info := popupItemInfo{size: uint32(unsafe.Sizeof(popupItemInfo{})), mask: miimFType}
	if item.label == "" {
		info.kind = mftSeparator
	} else {
		// Keep a native text label for accessibility and escape literal ampersands.
		info.mask |= miimString
		info.text = windows.StringToUTF16Ptr(strings.ReplaceAll(item.label, "&", "&&"))
	}
	if item.heading {
		info.mask |= miimState
		info.state = mfsDisabled
	}
	if len(item.children) > 0 {
		info.mask |= miimSubmenu
		info.submenu = buildWindowsPopup(item.children, actions)
		if info.submenu == 0 {
			return false
		}
	} else if item.action != nil {
		info.mask |= miimID
		info.id = uint32(len(*actions))
		*actions = append(*actions, item.action)
	}
	ok, _, _ := menuInsertItem.Call(menu, uintptr(position), 1, uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(info.text)
	if ok == 0 && info.submenu != 0 {
		menuDestroyPopup.Call(info.submenu)
	}
	return ok != 0
}

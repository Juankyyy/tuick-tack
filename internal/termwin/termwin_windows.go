// Package termwin locates the console window that hosts the TUI and reports
// whether the process shares its console with another client.
package termwin

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	// Console host classes: classic conhost and Windows Terminal. The latter
	// owns the real top-level window; the console process only sees a hidden
	// PseudoConsoleWindow.
	consoleWindowClass  = "ConsoleWindowClass"
	terminalWindowClass = "CASCADIA_HOSTING_WINDOW_CLASS"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procFindWindowW           = user32.NewProc("FindWindowW")
	procIsWindowVisible       = user32.NewProc("IsWindowVisible")
	procGetConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
)

// OwnsConsole reports whether this process is the only client attached to its
// console. A TUI launched in a new console (from the tray or Explorer) owns its
// window; one running inside a shell tab shares the console and stays in it.
func OwnsConsole() bool {
	var pids [2]uint32
	n, _, _ := procGetConsoleProcessList.Call(
		uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	return n == 1
}

// Find returns the visible top-level window that hosts the TUI. It matches the
// exact window title and the console host class, so other windows whose title
// merely contains the app name are ignored. FindWindowW is used instead of
// EnumWindows: the latter needs a new Go callback on every call, and a
// long-running daemon would eventually exhaust the runtime callback table. The
// result is not cached. The handle is returned as uintptr so the package API
// does not expose a Win32 type; Windows callers convert it to windows.HWND.
func Find(name string) (uintptr, bool) {
	title, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, false
	}
	for _, className := range []string{consoleWindowClass, terminalWindowClass} {
		class, err := windows.UTF16PtrFromString(className)
		if err != nil {
			continue
		}
		h, _, _ := procFindWindowW.Call(
			uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
		if h == 0 {
			continue
		}
		if r, _, _ := procIsWindowVisible.Call(h); r != 0 {
			return h, true
		}
	}
	return 0, false
}

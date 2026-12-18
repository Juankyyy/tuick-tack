// Package termwin locates the console window that hosts the TUI on Windows.
package termwin

// OwnsConsole reports false: the Windows launch behavior is not used on macOS.
func OwnsConsole() bool { return false }

// Find never finds a window.
func Find(string) (uintptr, bool) { return 0, false }

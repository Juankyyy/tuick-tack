package minitimer

import (
	"testing"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
)

func TestSelectTray(t *testing.T) {
	primary := trayInfo{monitor: 1, primary: true, visible: true, horizontal: true, dpi: 96,
		rect: rect{0, 1032, 1920, 1080}}
	left := trayInfo{monitor: 2, visible: true, horizontal: true, dpi: 144,
		rect: rect{-1920, 1008, 0, 1080}}
	right := trayInfo{monitor: 3, visible: true, horizontal: true, dpi: 120,
		rect: rect{1920, 1020, 3840, 1080}}
	tests := []struct {
		name          string
		current       uintptr
		fullscreen    bool
		allow         bool
		primaryOnly   bool
		primaryHidden bool
		shell         rect
		global        Environment
		want          uintptr
	}{
		{name: "return to primary", current: left.monitor, want: primary.monitor},
		{name: "fullscreen fallback", fullscreen: true, want: left.monitor},
		{name: "keep current secondary", current: right.monitor, fullscreen: true, want: right.monitor},
		{name: "fullscreen allowed", fullscreen: true, allow: true, want: primary.monitor},
		{name: "primary only", fullscreen: true, primaryOnly: true},
		{name: "primary bar hidden", primaryHidden: true, want: left.monitor},
		{name: "shell over widget", shell: rect{0, 900, 300, 1080}, want: left.monitor},
		{name: "shell elsewhere on primary", shell: rect{1500, 900, 1920, 1080}, want: primary.monitor},
		{name: "TUI focused", global: Environment{TUIFocused: true}},
		{name: "desktop unavailable even with fullscreen allowed", allow: true, global: Environment{DesktopUnavailable: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := desktopInfo{trays: []trayInfo{primary, left, right}, shellBounds: tt.shell, env: tt.global}
			d.trays[0].fullscreen = tt.fullscreen
			d.trays[0].visible = !tt.primaryHidden
			s := config.MiniTimerSettings{Enabled: true, PrimaryOnly: tt.primaryOnly, AllowFullscreen: tt.allow}
			if got := d.selectTray(tt.current, engine.State{Status: engine.Paused}, s); got.monitor != tt.want {
				t.Fatalf("monitor = %d, want %d", got.monitor, tt.want)
			}
		})
	}
}

func TestFullscreenBounds(t *testing.T) {
	monitor := rect{-1920, 0, 0, 1080}
	for _, tt := range []struct {
		name  string
		frame rect
		want  bool
	}{
		{"maximized above taskbar", rect{-1920, 0, 0, 1032}, false},
		{"borderless fullscreen", monitor, true},
		{"spanning displays", rect{-1920, 0, 1920, 1080}, true},
		{"fullscreen on another display", rect{0, 0, 1920, 1080}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.frame.covers(monitor); got != tt.want {
				t.Fatalf("covers = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDesktopUnavailable(t *testing.T) {
	for _, tt := range []struct {
		name        string
		state       uint32
		unavailable bool
	}{
		{"query failed", 0, false},
		{"not present", notificationNotPresent, true},
		{"busy", 2, false},                // QUNS_BUSY
		{"Direct3D fullscreen", 3, false}, // QUNS_RUNNING_D3D_FULL_SCREEN
		{"presentation", notificationPresentation, true},
		{"accepts notifications", 5, false},
		{"quiet time", notificationQuietTime, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := desktopUnavailable(tt.state); got != tt.unavailable {
				t.Fatalf("unavailable = %v, want %v", got, tt.unavailable)
			}
		})
	}
}

func TestFullscreenOverTray(t *testing.T) {
	monitor := rect{0, 0, 1920, 1080}
	bar := rect{0, 1032, 1920, 1080}
	full := desktopWindow{hwnd: 2, frame: monitor}
	tray := desktopWindow{hwnd: 1}
	ordinary := desktopWindow{hwnd: 3, frame: rect{0, 0, 1500, 1032}, maximized: true}
	for _, tt := range []struct {
		name   string
		order  []desktopWindow
		active bool
		want   bool
	}{
		{"fullscreen exposed on the other monitor", []desktopWindow{ordinary, full, tray}, false, true},
		{"taskbar restored in front of background fullscreen", []desktopWindow{ordinary, tray, full}, false, false},
		{"background fullscreen covered over the widget slot", []desktopWindow{{hwnd: 3, frame: rect{0, 800, 500, 1080}}, full, tray}, false, false},
		{"foreground fullscreen with topmost taskbar", []desktopWindow{tray, full}, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			foreground := ordinary.hwnd
			if tt.active {
				foreground = full.hwnd
			}
			if got := fullscreenOverTray(tt.order, tray.hwnd, foreground, monitor, bar); got != tt.want {
				t.Fatalf("fullscreen over tray = %v, want %v", got, tt.want)
			}
		})
	}
}

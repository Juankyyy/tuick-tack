package minitimer

import (
	"testing"

	"golang.org/x/sys/windows"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
)

func TestRustyDockPlacement(t *testing.T) {
	screen := rect{0, 0, 1920, 1080}
	islands := []dockWindow{
		{bounds: rect{5, 1036, 83, 1076}, island: true},
		{bounds: rect{829, 1028, 1080, 1076}, window: rect{785, 1016, 1124, 1080}, island: true},
		{bounds: rect{1554, 1036, 1905, 1076}, island: true},
	}
	for _, tt := range []struct {
		name    string
		windows []dockWindow
		want    rect
	}{
		{"three islands", islands, rect{91, 1039, 231, 1074}},
		{"full bar keeps gaps usable", append([]dockWindow{{bounds: rect{0, 1028, 1920, 1080}, backdrop: true}}, islands...), rect{91, 1039, 231, 1074}},
		{"one pill", []dockWindow{
			{bounds: rect{600, 1036, 1320, 1076}, backdrop: true},
			{bounds: rect{600, 1036, 850, 1076}, island: true},
			{bounds: rect{850, 1036, 1320, 1076}, island: true},
		}, rect{1328, 1039, 1468, 1074}},
		{"crowded bar", []dockWindow{
			{bounds: rect{0, 1036, 1920, 1080}, backdrop: true},
			{bounds: rect{0, 1036, 1850, 1076}, island: true},
		}, rect{8, 993, 148, 1028}},
		{"open panel blocks first gap", append([]dockWindow{{bounds: rect{88, 800, 450, 1075}}}, islands...), rect{458, 1039, 598, 1074}},
		{"tucked dock", []dockWindow{{bounds: rect{5, 1077, 83, 1117}, island: true}}, rect{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			layout := Layout{Width: 140, Height: 35}
			dock := findDockSurface(screen, tt.windows, 96)
			var got rect
			if dock != nil {
				got = dock.slot(layout)
			}
			if got != tt.want {
				t.Fatalf("slot = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRustyDockAllEdges(t *testing.T) {
	screen := rect{-1920, -1080, 0, 0}
	for _, edge := range []dockEdge{{}, {reversed: true}, {vertical: true}, {vertical: true, reversed: true}} {
		area := edge.project(screen)
		island := edge.unproject(rect{area.Left + 300, area.Bottom - 68, area.Left + 600, area.Bottom - 6})
		dock := findDockSurface(screen, []dockWindow{{bounds: island, island: true}}, 144)
		if dock == nil || dock.edge != edge {
			t.Fatalf("wrong dock for edge %+v: %+v", edge, dock)
		}
		slot := dock.slot(Layout{Width: 186, Height: 55})
		if !screen.covers(slot) || slot.empty() || slot.overlaps(island) ||
			slot.Right-slot.Left != 186 || slot.Bottom-slot.Top != 55 {
			t.Fatalf("invalid slot for edge %+v: %+v", edge, slot)
		}
	}
}

func TestRustyDockFallsBackToSecondaryTray(t *testing.T) {
	screen := rect{0, 0, 1920, 1080}
	dock := findDockSurface(screen, []dockWindow{{bounds: rect{5, 1036, 83, 1076}, island: true}}, 96)
	desktop := desktopInfo{
		trays: []trayInfo{
			{monitor: 1, primary: true, visible: true, horizontal: true, dpi: 96, dock: dock},
			{monitor: 2, visible: true, horizontal: true, dpi: 96, rect: rect{1920, 1032, 3840, 1080}},
		},
		shellBounds: screen,
	}
	settings := config.MiniTimerSettings{Enabled: true}
	state := engine.State{Status: engine.Running}
	if got := desktop.selectTray(1, state, settings); got.monitor != 2 {
		t.Fatalf("monitor = %d, want 2", got.monitor)
	}
	settings.PrimaryOnly = true
	if got := desktop.selectTray(1, state, settings); got.monitor != 0 {
		t.Fatalf("monitor = %d with PrimaryOnly, want no target", got.monitor)
	}
}

func TestRustyDockAndNativeTrayOnSameMonitor(t *testing.T) {
	area := rect{0, 0, 1920, 1032}
	island := dockWindow{bounds: rect{5, 988, 83, 1028}, island: true}
	openDock := findDockSurface(area, []dockWindow{island}, 96)
	crowdedDock := findDockSurface(area, []dockWindow{island, {bounds: area}}, 96)
	native := trayInfo{monitor: 2, visible: true, horizontal: true, dpi: 96, rect: rect{0, 1032, 1920, 1080}}
	primary := trayInfo{monitor: 1, primary: true} // no eligible bar
	state := engine.State{Status: engine.Running}
	for _, tt := range []struct {
		name        string
		dock        *dockSurface
		shellBounds rect
		wantDock    bool
	}{
		{name: "prefer dock on current secondary", dock: openDock, wantDock: true},
		{name: "native fallback when dock has no slot", dock: crowdedDock},
		{name: "native fallback when flyout covers dock slot", dock: openDock, shellBounds: area},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dock := trayInfo{monitor: native.monitor, visible: true, horizontal: true, dpi: 96, dock: tt.dock}
			desktop := desktopInfo{trays: []trayInfo{primary, dock, native}, shellBounds: tt.shellBounds}
			got := desktop.selectTray(native.monitor, state, config.MiniTimerSettings{Enabled: true})
			if got.monitor != native.monitor || (got.dock != nil) != tt.wantDock {
				t.Fatalf("monitor = %d, dock = %v; want monitor 2, dock = %v", got.monitor, got.dock != nil, tt.wantDock)
			}
		})
	}
}

func TestRustyStartOnSecondaryWhilePrimaryIsFullscreen(t *testing.T) {
	primary := rect{0, 0, 1920, 1080}
	secondary := rect{-1920, 0, 0, 1080}
	bar := rect{0, 1032, 1920, 1080}
	primaryInfo := monitorInfo{Monitor: primary, Work: rect{0, 0, 1920, 1032}, Flags: monitorInfoPrimary}
	primaryIsland := dockWindow{hwnd: 5, monitor: 1, bounds: rect{5, 4, 83, 44}, island: true}
	island := dockWindow{hwnd: 3, monitor: 2, bounds: rect{-1915, 1036, -1837, 1076}, island: true}
	start := dockWindow{hwnd: 4, monitor: 2, bounds: rect{-1914, 350, -1366, 1076}}
	fullscreenWindow := desktopWindow{hwnd: 2, frame: primary, maximized: true, style: 0x170B0000}
	state := engine.State{Status: engine.Running}
	settings := config.MiniTimerSettings{Enabled: true}
	for _, tt := range []struct {
		name       string
		withStart  bool
		wantStartX int32
	}{
		{name: "fullscreen focused", wantStartX: island.bounds.Right + 8},
		{name: "Start focused on secondary", withStart: true, wantStartX: start.bounds.Right + 8},
	} {
		t.Run(tt.name, func(t *testing.T) {
			zOrder := []desktopWindow{fullscreenWindow, {hwnd: 1}, {hwnd: primaryIsland.hwnd}, {hwnd: island.hwnd}}
			dockWindows := []dockWindow{primaryIsland, island}
			foreground := fullscreenWindow.hwnd
			if tt.withStart {
				zOrder = append([]desktopWindow{{hwnd: start.hwnd}}, zOrder...)
				dockWindows = append(dockWindows, start)
				foreground = start.hwnd
			}
			desktop := desktopInfo{trays: []trayInfo{
				{monitor: 1, primary: true, visible: true, horizontal: true, dpi: 96, rect: bar,
					fullscreen: fullscreenOverTray(zOrder, 1, foreground, primaryInfo, bar)},
			}}
			widget := Widget{windows: zOrder, dockWindows: dockWindows}
			desktop.trays = widget.appendRustyDocks(desktop.trays, foreground, func(monitor uintptr, _ windows.HWND) (monitorInfo, int, bool) {
				switch monitor {
				case 1:
					return primaryInfo, 96, true
				case 2:
					return monitorInfo{Monitor: secondary}, 96, true
				default:
					t.Fatalf("unexpected monitor probe: %d", monitor)
					return monitorInfo{}, 0, false
				}
			})
			got := desktop.selectTray(2, state, settings)
			if got.monitor != 2 || got.rect.Left != tt.wantStartX || !secondary.covers(got.rect) {
				t.Fatalf("monitor = %d, slot = %+v, want secondary dock at x=%d", got.monitor, got.rect, tt.wantStartX)
			}
		})
	}
}

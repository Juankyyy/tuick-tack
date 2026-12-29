package tray

import (
	"testing"
	"time"

	"tuick-tack/internal/engine"
)

func TestTooltipContentTracksCountdown(t *testing.T) {
	end := time.Date(2026, time.December, 29, 14, 37, 0, 0, time.Local)
	for _, tt := range []struct {
		state       engine.Status
		native      string
		context     string
		progress    int
		hasProgress bool
	}{
		{engine.Idle, "Ready", "", 0, false},
		{engine.Running, "12:30 left", "25 min total · Ends at 14:37", 50, true},
		{engine.Paused, "12:30 · Paused", "25 min total", 50, true},
		{engine.Finished, "Done!", "25 min completed", 100, true},
	} {
		t.Run(string(tt.state), func(t *testing.T) {
			content := tooltipContent(engine.State{
				Status: tt.state, Duration: 25 * time.Minute,
				Remaining: 12*time.Minute + 30*time.Second, EndAt: end,
			})
			if content.native != tt.native || content.context != tt.context ||
				content.progress != tt.progress || content.hasProgress != tt.hasProgress {
				t.Fatalf("tooltip content = %+v; want %+v", content, tt)
			}
		})
	}
}

func TestTooltipStaysInWorkArea(t *testing.T) {
	for _, tt := range []struct {
		name               string
		work, anchor, want menuRect
	}{
		{"bottom right", menuRect{0, 0, 1920, 1040}, menuRect{1860, 1040, 1890, 1080}, menuRect{1720, 944, 1920, 1034}},
		{"top of left monitor", menuRect{-1920, 40, 0, 1080}, menuRect{-1918, 0, -1890, 40}, menuRect{-1920, 46, -1720, 136}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := placeTrayTooltip(tt.work, tt.anchor, 200, 90, 6); got != tt.want {
				t.Fatalf("tooltip bounds = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestTrayHoverEndsWhenPointerOrSurfaceChanges(t *testing.T) {
	hover := trayHover{surface: 1, anchor: menuRect{1800, 1040, 1824, 1080}}
	for _, tt := range []struct {
		name    string
		surface uintptr
		point   menuPoint
		want    bool
	}{
		{"same icon and surface", 1, menuPoint{1812, 1050}, true},
		{"next icon", 1, menuPoint{1824, 1050}, false},
		{"overflow closed under pointer", 2, menuPoint{1812, 1050}, false},
		{"cursor unavailable", 0, menuPoint{}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := hover.contains(tt.surface, tt.point); got != tt.want {
				t.Fatalf("hover contains pointer = %v, want %v", got, tt.want)
			}
		})
	}
}

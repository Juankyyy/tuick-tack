package minitimer

import (
	"testing"
	"time"
)

func TestDockSlideFollowsRetargetedSlot(t *testing.T) {
	now := time.Unix(0, 0)
	original := rect{-900, 1000, -760, 1040}
	destination := original.offset(300, 0)
	var slide dockSlide
	if got := slide.step(original, destination, now); got != original {
		t.Fatalf("first frame jumped to %+v", got)
	}
	forward := slide.step(original, destination, now.Add(16*time.Millisecond))
	if forward.Left <= original.Left || forward.Left >= destination.Left {
		t.Fatalf("expected intermediate frame, got %+v", forward)
	}
	if got := slide.step(forward, original, now.Add(16*time.Millisecond)); got != forward {
		t.Fatalf("retarget jumped to %+v", got)
	}
	back := slide.step(forward, original, now.Add(32*time.Millisecond))
	if back.Left <= original.Left || back.Left >= forward.Left {
		t.Fatalf("expected intermediate frame after reversal, got %+v", back)
	}
	if got := slide.step(back, original, now.Add(time.Second)); got != original || !slide.at.IsZero() {
		t.Fatalf("slide did not settle at the new target: %+v", got)
	}
}

func TestDockSlideAvoidsObstacles(t *testing.T) {
	for _, edge := range []dockEdge{{}, {vertical: true, reversed: true}} {
		dock := dockSurface{
			edge: edge, area: rect{0, 0, 1000, 500},
			obstacles: []rect{{350, 420, 500, 500}},
		}
		desktop := desktopInfo{shellBounds: edge.unproject(rect{700, 420, 800, 500})}
		origin := rect{100, 440, 200, 480}
		for _, tt := range []struct {
			name     string
			from, to rect
			free     bool
		}{
			{"same gap", origin, rect{220, 440, 320, 480}, true},
			{"across the dock panel", origin, rect{520, 440, 620, 480}, false},
			{"across the shell overlay", rect{520, 440, 620, 480}, rect{825, 440, 925, 480}, false},
			{"outside the monitor", origin, rect{-30, 440, 70, 480}, false},
		} {
			t.Run(tt.name, func(t *testing.T) {
				swept := edge.unproject(tt.from).union(edge.unproject(tt.to))
				if got := desktop.dockSpaceFree(&dock, swept); got != tt.free {
					t.Fatalf("path %+v free = %v, want %v", swept, got, tt.free)
				}
			})
		}
	}
}

func TestDockSlideStaysBesideGrowingPanel(t *testing.T) {
	for _, edge := range []dockEdge{{}, {vertical: true, reversed: true}} {
		dock := dockSurface{edge: edge, area: rect{0, 0, 1000, 500}}
		desktop := desktopInfo{shellBounds: edge.unproject(rect{700, 420, 800, 500})}
		openSlot := rect{508, 440, 608, 480}
		closedSlot := rect{100, 440, 200, 480}
		for _, tt := range []struct {
			name           string
			panel          rect
			from, to, want rect
		}{
			{"panel covers old slot", rect{20, 100, 500, 500}, closedSlot, openSlot, rect{500, 440, 600, 480}},
			{"panel cuts off the path", rect{350, 420, 500, 500}, closedSlot, openSlot, rect{500, 440, 600, 480}},
			{"panel closes", rect{}, openSlot, closedSlot, openSlot},
			{"slot shifts away from the edge", rect{20, 410, 500, 500}, closedSlot,
				rect{100, 350, 200, 390}, rect{100, 350, 200, 390}},
			{"shell popup covers old slot", rect{}, rect{720, 440, 820, 480},
				rect{592, 440, 692, 480}, rect{600, 440, 700, 480}},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dock.obstacles = []rect{tt.panel}
				from, to := edge.unproject(tt.from), edge.unproject(tt.to)
				origin := desktop.dockSlideOrigin(&dock, from, to)
				if got := edge.project(origin); got != tt.want {
					t.Fatalf("start = %+v, want %+v", got, tt.want)
				}
				if !desktop.dockSpaceFree(&dock, origin.union(to)) {
					t.Fatalf("path from %+v to %+v is blocked", origin, to)
				}
			})
		}
	}
}

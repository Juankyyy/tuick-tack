package minitimer

import (
	"math"
	"time"
)

// dockSlide follows a moving destination without restarting an easing curve
// at each desktop probe. Keep subpixel positions until moving the HWND.
type dockSlide struct {
	x, y float64
	at   time.Time
}

func (s *dockSlide) step(from, target rect, now time.Time) rect {
	if from == target {
		*s = dockSlide{}
		return target
	}
	if s.at.IsZero() {
		s.x, s.y = float64(from.Left), float64(from.Top)
		s.at = now
		return from
	}
	const settle = 36 * time.Millisecond
	fraction := 1 - math.Exp(-now.Sub(s.at).Seconds()/settle.Seconds())
	s.at = now
	s.x += (float64(target.Left) - s.x) * fraction
	s.y += (float64(target.Top) - s.y) * fraction
	next := from.offset(int32(math.Round(s.x))-from.Left, int32(math.Round(s.y))-from.Top)
	if next == target {
		*s = dockSlide{}
	}
	return next
}

// dockSlideOrigin keeps a clear path to the destination. If a panel grows
// across that path, use the nearest point in the destination's free stretch
// along the dock edge, rather than hiding the widget or crossing the panel.
func (d desktopInfo) dockSlideOrigin(dock *dockSurface, from, target rect) rect {
	if d.dockSpaceFree(dock, from.union(target)) {
		return from
	}
	projected := dock.edge.project(target)
	length := projected.Right - projected.Left
	start, end := dock.area.Left, dock.area.Right-length
	constrain := func(obstacle rect) {
		if obstacle.empty() || obstacle.Bottom <= projected.Top || obstacle.Top >= projected.Bottom {
			return
		}
		// The selected destination is clear, so overlapping obstacles
		// along this strip must lie on one side or the other.
		if obstacle.Right <= projected.Left {
			start = max(start, obstacle.Right)
		}
		if obstacle.Left >= projected.Right {
			end = min(end, obstacle.Left-length)
		}
	}
	for _, obstacle := range dock.obstacles {
		constrain(obstacle)
	}
	constrain(dock.edge.project(d.shellBounds))
	left := dock.edge.project(from).Left
	return dock.edge.unproject(projected.offset(min(max(left, start), end)-projected.Left, 0))
}

// dockSpaceFree accepts both a single placement and the swept bounds of a
// slide. Those bounds conservatively keep a diagonal slide clear as well.
func (d desktopInfo) dockSpaceFree(dock *dockSurface, bounds rect) bool {
	if bounds.empty() || bounds.overlaps(d.shellBounds) {
		return false
	}
	projected := dock.edge.project(bounds)
	if projected.intersect(dock.area) != projected {
		return false
	}
	for _, obstacle := range dock.obstacles {
		if projected.overlaps(obstacle) {
			return false
		}
	}
	return true
}

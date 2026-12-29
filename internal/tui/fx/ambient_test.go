package fx

import (
	"math"
	"testing"

	"tuick-tack/internal/config"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/theme"
)

func TestStarsGrowWithProgress(t *testing.T) {
	s := newStars(9, 80, 24)
	if got := len(s.stars); got != starPool {
		t.Fatalf("star pool = %d, want %d", got, starPool)
	}
	if got := visibleStars(s, 0); got != starBase {
		t.Fatalf("stars at 0%% = %d, want %d", got, starBase)
	}
	if got := visibleStars(s, 1); got != starPool {
		t.Fatalf("stars at 100%% = %d, want %d", got, starPool)
	}
	prev := 0
	for _, p := range []float64{0, 0.25, 0.5, 0.75, 1} {
		got := visibleStars(s, p)
		if got < prev {
			t.Fatalf("visible stars fell at %.0f%%: %d after %d", p*100, got, prev)
		}
		prev = got
	}
}

// visibleStars mirrors the fade window used by Draw. A star is visible once
// its threshold is below the current progress.
func visibleStars(s *Stars, progress float64) int {
	n := 0
	for _, star := range s.stars {
		if (progress-star.appear)/starFade > 0 {
			n++
		}
	}
	return n
}

func TestStarsWarpOutward(t *testing.T) {
	s := newStars(9, 80, 24)
	var sample star
	found := false
	for _, candidate := range s.stars {
		if candidate.z0 > 0.2 {
			sample = candidate
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no star with enough depth for the sample")
	}
	zAt := func(tm float64) float64 {
		return warpZNear + wrap(sample.z0*(warpZFar-warpZNear)-warpSpeed*tm, warpZFar-warpZNear)
	}
	z0, z1 := zAt(0), zAt(0.25)
	if z1 >= z0 {
		t.Fatalf("z did not decrease: %.3f -> %.3f", z0, z1)
	}
	focal := float64(max(80, 24*2)) / 2
	radius := func(z float64) float64 {
		return math.Hypot(sample.wx/z*focal, sample.wy/z*focal*0.5)
	}
	if radius(z1) <= radius(z0) {
		t.Fatalf("star did not move outward: radius %.3f -> %.3f", radius(z0), radius(z1))
	}
}

func starGlyphs(c *canvas.Canvas) int {
	n := 0
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			switch c.At(x, y).Ch {
			case '·', '+', '*':
				n++
			}
		}
	}
	return n
}

func TestStarsDrawMoreWithProgress(t *testing.T) {
	pal := theme.Get(config.ThemeCatppuccin)
	low := canvas.New(120, 40)
	newStars(9, 120, 40).Draw(low, pal, 12.34, State{Progress: 0})
	high := canvas.New(120, 40)
	newStars(9, 120, 40).Draw(high, pal, 12.34, State{Progress: 1})
	if got, want := starGlyphs(high), starGlyphs(low); got <= want {
		t.Fatalf("100%% drew %d star cells, 0%% drew %d", got, want)
	}
}

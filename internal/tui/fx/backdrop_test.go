package fx

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"testing"

	"tuick-tack/internal/config"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/theme"
)

func backdropHash(c *canvas.Canvas) string {
	sum := sha256.New()
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			cell := c.At(x, y)
			sum.Write([]byte{cell.BG.R, cell.BG.G, cell.BG.B})
		}
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// TestAuroraGolden keeps the extracted aurora geometry stable at fixed sizes,
// times and palettes. The hashes are intentionally tied to the current default
// theme and must be recaptured when a palette changes.
func TestAuroraGolden(t *testing.T) {
	cases := []struct {
		theme string
		w, h  int
		t     float64
		want  string
	}{
		{config.ThemeCatppuccin, 80, 24, 0, "eb9e1ce062951c03107f2535e5891f941b8692ae0b88e2660af7bf8e5adca052"},
		{config.ThemeCatppuccin, 80, 24, 12.34, "a98ec819ff0d0a342e282f30688423c99ada7f7162d384086c4d516111fd832c"},
		{config.ThemeCatppuccin, 120, 40, 12.34, "3632d995b4d4ba4da987b0545359267766cfc332122fff75c49ac37e0884d38f"},
		{config.ThemeCatppuccin, 120, 40, 47.6, "63b05168fe6f459208ced7569530664656546b1912ae20b7c7a2f33d835d5244"},
		{config.ThemeRistretto, 80, 24, 12.34, "588bc36d58d76eb74bf6ddebc9a8975a06a1fea46fa0db4ff8a67db4c8291e1f"},
	}
	for _, tc := range cases {
		b := NewBackdrop(config.BackgroundAurora, 1, tc.w, tc.h)
		c := canvas.New(tc.w, tc.h)
		b.Draw(c, theme.Get(tc.theme), tc.t, State{})
		if got := backdropHash(c); got != tc.want {
			t.Errorf("%s %dx%d t=%.2f: hash %s, want %s",
				tc.theme, tc.w, tc.h, tc.t, got, tc.want)
		}
	}
}

func TestAuroraVeilBendsAndTurnsAroundFixedTips(t *testing.T) {
	const standby = 1
	for _, tip := range []float64{0, 1} {
		height, roll := veilPose(tip, 0, standby, 0)
		laterHeight, laterRoll := veilPose(tip, 1.3, standby, 0)
		if height != laterHeight || roll != laterRoll {
			t.Errorf("tip at %.0f moved", tip)
		}
	}

	left, leftRoll := veilPose(0.28, 0, standby, 0)
	right, rightRoll := veilPose(0.72, 0, standby, 0)
	laterLeft, laterLeftRoll := veilPose(0.28, 1.3, standby, 0)
	laterRight, laterRightRoll := veilPose(0.72, 1.3, standby, 0)
	if laterLeft <= left || laterRight >= right {
		t.Error("the two spans should bend in opposite directions")
	}
	// Cosine measures how much of each face is projected onto the screen.
	if math.Abs(math.Cos(laterLeftRoll)) >= math.Abs(math.Cos(leftRoll)) ||
		math.Abs(math.Cos(laterRightRoll)) <= math.Abs(math.Cos(rightRoll)) {
		t.Error("one span should turn edge-on as the other opens up")
	}
}

func TestAuroraVeilLastFoldOpensInPlace(t *testing.T) {
	const phase = 1.25
	for _, u := range []float64{0, 0.28, 0.72, 1} {
		start, _ := veilPose(u, phase, 0, 0)
		turn, _ := veilPose(u, phase, 0, 0.5)
		end, roll := veilPose(u, phase, 0, 1)
		if math.Abs(end-start) > 1e-9 || math.Abs(roll) > 1e-9 {
			t.Errorf("column %.2f should finish open at its original height", u)
		}
		switch u {
		case 0, 1:
			if turn != start {
				t.Errorf("tip at %.0f moved during the last fold", u)
			}
		case 0.28:
			if turn <= start {
				t.Error("the left span should dip during the last fold")
			}
		case 0.72:
			if turn >= start {
				t.Error("the right span should lift during the last fold")
			}
		}
	}
}

func TestAuroraVeilStylesHaveDistinctLowerCompositions(t *testing.T) {
	for _, size := range [][2]int{{48, 22}, {80, 24}, {120, 40}} {
		w, h := size[0], size[1]
		pal := theme.Get(config.ThemeCatppuccin)
		base := canvas.New(w, h)
		fillBase(base, pal)
		hashes := make(map[string]string)
		for _, style := range []string{config.VeilFreeEnds, config.VeilLowerEcho, config.VeilSideEmbrace, config.VeilDiagonalDrift, config.VeilClassic} {
			c := canvas.New(w, h)
			auroraVeil{}.Draw(c, pal, 0, State{Veil: VeilFrame{Style: style, Standby: 1}})
			hash := backdropHash(c)
			if other := hashes[hash]; other != "" {
				t.Fatalf("%dx%d: %s and %s have the same rendering", w, h, other, style)
			}
			hashes[hash] = style
			lower := false
			for y := h / 2; y < h; y++ {
				for x := 0; x < w; x++ {
					lower = lower || c.At(x, y) != base.At(x, y)
				}
			}
			if lower == (style == config.VeilClassic) {
				t.Errorf("%dx%d: %s painted lower cells = %t", w, h, style, lower)
			}
		}
	}
}

func TestBackdropCatalog(t *testing.T) {
	pal := theme.Get(config.ThemeCatppuccin)
	sizes := [][2]int{{0, 0}, {48, 22}, {80, 24}, {120, 40}}
	states := []State{
		{},
		{Paused: true},
		{Urgent: true},
		{Celebrating: true},
		{Progress: 1, Urgent: true},
	}
	for _, name := range config.Backgrounds {
		t.Run(name, func(t *testing.T) {
			b := NewBackdrop(name, 1234, 80, 24)
			if got := b.Name(); got != name {
				t.Fatalf("Name() = %q, want %q", got, name)
			}
			for _, size := range sizes {
				b.Resize(size[0], size[1])
				for _, st := range states {
					c := canvas.New(size[0], size[1])
					b.Draw(c, pal, 12.34, st)
					for y := 0; y < c.H; y++ {
						for x := 0; x < c.W; x++ {
							cell := c.At(x, y)
							if cell.Ch == '?' || !canvas.SingleCell(cell.Ch) {
								t.Fatalf("%dx%d state %+v: cell %d,%d has rune %q",
									size[0], size[1], st, x, y, cell.Ch)
							}
							if name == config.BackgroundAcrylic {
								if cell.HasFG || cell.HasBG {
									t.Fatalf("%dx%d state %+v: none painted cell %d,%d: %+v",
										size[0], size[1], st, x, y, cell)
								}
								continue
							}
							if !cell.HasBG {
								t.Fatalf("%dx%d state %+v: cell %d,%d has no background",
									size[0], size[1], st, x, y)
							}
						}
					}
				}
			}
		})
	}
}

func TestBackdropDeterministic(t *testing.T) {
	pal := theme.Get(config.ThemeRistretto)
	for _, name := range config.Backgrounds {
		t.Run(name, func(t *testing.T) {
			a := canvas.New(120, 40)
			b := canvas.New(120, 40)
			NewBackdrop(name, 77, 120, 40).Draw(a, pal, 12.34, State{Progress: 0.4})
			NewBackdrop(name, 77, 120, 40).Draw(b, pal, 12.34, State{Progress: 0.4})
			if got, want := backdropHash(a), backdropHash(b); got != want {
				t.Fatalf("same seed and time drew different frames: %s vs %s", got, want)
			}
		})
	}
}

func TestBackdropResize(t *testing.T) {
	pal := theme.Get(config.ThemeVantablack)
	for _, name := range config.Backgrounds {
		t.Run(name, func(t *testing.T) {
			b := NewBackdrop(name, 5, 120, 40)
			for _, size := range [][2]int{{120, 40}, {48, 22}, {0, 0}, {120, 40}} {
				b.Resize(size[0], size[1])
				c := canvas.New(size[0], size[1])
				b.Draw(c, pal, 3.5, State{Progress: 0.7})
				if c.W != size[0] || c.H != size[1] {
					t.Fatalf("canvas dimensions %dx%d, want %dx%d",
						c.W, c.H, size[0], size[1])
				}
			}
		})
	}
}

func TestBackdropUnknownFallsBackToAurora(t *testing.T) {
	for _, name := range []string{"", "neon", "AURORA"} {
		b := NewBackdrop(name, 1, 80, 24)
		if b.Name() != config.BackgroundAurora {
			t.Fatalf("%q fell back to %q, want aurora", name, b.Name())
		}
	}
}

func TestAcrylicIsTransparent(t *testing.T) {
	for _, name := range config.Themes {
		pal := theme.Get(name)
		c := canvas.New(80, 24)
		NewBackdrop(config.BackgroundAcrylic, 1, 80, 24).Draw(c, pal, 9, State{})
		for y := 0; y < c.H; y++ {
			for x := 0; x < c.W; x++ {
				cell := c.At(x, y)
				if cell.Ch != ' ' || cell.HasFG || cell.HasBG || cell.Bold {
					t.Fatalf("%s: cell %d,%d is not transparent: %+v",
						name, x, y, cell)
				}
			}
		}
	}
}

// TestBackdropContrast keeps every background well below the text so the
// countdown remains the brightest thing on screen.
func TestBackdropContrast(t *testing.T) {
	const maxLuminance = 0.45
	for _, themeName := range config.Themes {
		pal := theme.Get(themeName)
		for _, name := range config.Backgrounds {
			t.Run(themeName+"/"+name, func(t *testing.T) {
				limit := maxLuminance
				if name == config.BackgroundGrid {
					// The sun rim is intentionally allowed to be the one bright
					// accent inside the backdrop; its area is checked separately in
					// TestSunsetHasVisibleSun.
					limit = 0.70
				}
				states := []State{{Progress: 0.8}, {Progress: 1, Urgent: true}}
				if name == config.BackgroundAuroraVeil {
					states = append(states, State{Veil: VeilFrame{Standby: 1}},
						State{Veil: VeilFrame{Standby: 0.5, Ripple: 0.5}},
						State{Veil: VeilFrame{Standby: 1, Gesture: VeilGesture{Center: 0.28, Lead: 1, Follow: -0.62}}},
						State{Veil: VeilFrame{Finish: 0.5}}, State{Veil: VeilFrame{Finish: 1}})
				}
				for _, st := range states {
					c := canvas.New(120, 40)
					NewBackdrop(name, 42, 120, 40).Draw(c, pal, 12.34, st)
					worst := 0.0
					for y := 0; y < c.H; y++ {
						for x := 0; x < c.W; x++ {
							bg := c.At(x, y).BG
							lum := (0.2126*float64(bg.R) +
								0.7152*float64(bg.G) +
								0.0722*float64(bg.B)) / 255
							if lum > worst {
								worst = lum
							}
						}
					}
					if worst > limit {
						t.Fatalf("state %+v: background luminance %.3f exceeds %.2f",
							st, worst, limit)
					}
				}
			})
		}
	}
}

func BenchmarkBackdrop(b *testing.B) {
	pal := theme.Get(config.ThemeCatppuccin)
	for _, name := range config.Backgrounds {
		b.Run(name, func(b *testing.B) {
			backdrop := NewBackdrop(name, 3, 120, 40)
			c := canvas.New(120, 40)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				backdrop.Draw(c, pal, 12.34, State{Progress: 0.5})
			}
		})
	}
}

package fx

import (
	"math"

	"tuick-tack/internal/config"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/theme"
)

// VeilFrame holds the normalized visual transitions supplied by the TUI.
type VeilFrame struct {
	Standby float64 // 0 in a session, 1 in standby
	Ripple  float64 // remaining fraction of the start wave; 0 when inactive
	Finish  float64 // 0 during normal motion, 1 when held open after the last fold
	Gesture VeilGesture
	Style   string
}

// VeilGesture records a localized bend and its delayed response, or a small
// flutter while the rest of the ribbon moves more slowly.
type VeilGesture struct {
	Center                float64
	Lead, Follow, Flutter float64
}

// auroraVeil paints a softly folded curtain around the timer.
type auroraVeil struct{}

func (auroraVeil) Name() string { return config.BackgroundAuroraVeil }

func (auroraVeil) Resize(_, _ int) {} // Draw uses the current canvas dimensions.

func (auroraVeil) Draw(c *canvas.Canvas, pal theme.Theme, t float64, st State) {
	if c == nil || c.W <= 0 || c.H <= 0 {
		return
	}
	fillBase(c, pal)
	standby := st.Veil.Standby
	finish := st.Veil.Finish
	opening := finish * finish * (3 - 2*finish)
	progress := 1 - st.Veil.Ripple
	waveCenter := -0.12 + 1.24*progress
	waveStrength := 0.14 * st.Veil.Ripple * progress
	width, height := float64(max(1, c.W-1)), float64(max(1, c.H-1))
	gesture := st.Veil.Gesture
	neighbor := gesture.Center + math.Copysign(0.22, 0.5-gesture.Center)
	gestureScale := (0.67 + 0.33*standby) * (1 - opening)
	style := st.Veil.Style
	if style == "" {
		style = config.DefaultVeilStyle
	}
	upper := style == config.VeilClassic || style == config.VeilLowerEcho
	rows := c.H
	if style == config.VeilClassic {
		rows = c.H / 2
	}
	leftDip := 0.54 + 0.46*math.Sin(t*0.46+0.9)
	rightDip := 0.54 + 0.46*math.Sin(t*0.43+3.6)
	lean := math.Sin(t*0.29 + 0.8)
	for x := 0; x < c.W; x++ {
		u := float64(x) / width
		ridge, roll := veilPose(u, t, standby, opening)
		switch style {
		case config.VeilFreeEnds:
			ridge += 0.39 * (leftDip*veilFalloff(u/0.26) + rightDip*veilFalloff((1-u)/0.26))
		case config.VeilSideEmbrace:
			ridge += 0.13 - (0.135 + 0.21*u) + 0.54*math.Pow(math.Abs(2*u-1), 1.85)
		case config.VeilDiagonalDrift:
			ridge += 0.35 - (0.135 + 0.21*u) + 0.32*lean*(2*u-1)
		}
		waveDistance := u - waveCenter
		ripple := waveStrength * veilFalloff(waveDistance/0.15) * math.Sin(16*waveDistance)
		ridge += ripple
		if gesture.Lead != 0 || gesture.Follow != 0 || gesture.Flutter != 0 {
			local := veilFalloff((u - gesture.Center) / 0.17)
			reply := veilFalloff((u - neighbor) / 0.16)
			bend := (gesture.Lead*local + gesture.Follow*reply +
				0.3*gesture.Flutter*local) * (4 * u * (1 - u)) * gestureScale
			ridge += 0.093 * bend
			roll += 1.32 * bend
		}
		// Project the ribbon onto the screen. Even edge-on, the fabric
		// keeps a little thickness so it doesn't blink between rows.
		span := math.Hypot(0.023, 0.083*math.Cos(roll))
		haloWidth := 0.65 + 0.55*span/0.086
		turn := math.Sin(roll)
		lip := 0.72 * span * turn
		ends := 0.33 + 0.67*math.Pow(math.Sin(math.Pi*u), 0.72)
		if !upper {
			ends = 0.24 + 0.76*ends
		}
		center := veilFalloff((u - 0.5) / 0.20)
		tint := theme.Lerp(pal.Accent, pal.Accent2, 0.17+0.65*u+0.14*turn)
		echoTint := theme.Lerp(pal.Accent2, pal.Accent, 0.18+0.64*u)
		reflection := 0.70 + 0.065*math.Sin(0.36*t-5*u) + 0.052*(u-0.5)
		spread := 0.080 + 0.02*math.Cos(0.37*t+5*u)
		shimmer := math.Cos(2.3*u - 0.24*t)
		for y := 0; y < rows; y++ {
			v := float64(y) / height
			d := v - ridge
			face := (0.19+0.035*turn)*veilFalloff(d/span) +
				0.085*veilFalloff((d-lip)/(0.018+0.32*span))
			// Only the width follows the fabric; the halo doesn't flash as it turns.
			halo := 0.10*veilFalloff(d/(0.116*haloWidth)) + 0.045*veilFalloff(d/(0.19*haloWidth))
			quiet := 1 - 0.63*center*veilFalloff((v-0.35)/0.24)
			horizon := clamp01((0.50 - v) / 0.21)
			if !upper {
				quiet = 1 - center*math.Max(0.77*veilFalloff((v-0.40)/0.19),
					0.84*veilFalloff((v-0.66)/0.18))
				horizon = clamp01((0.97 - v) / 0.18)
			}
			alpha := (face + halo) * ends * quiet * horizon * (1 + 0.12*standby)
			color := theme.Lerp(c.At(x, y).BG, tint, alpha)
			if style == config.VeilLowerEcho {
				echo := 0.104 * veilFalloff((v-reflection)/spread) * (0.5 + 0.5*shimmer*shimmer)
				color = theme.Lerp(color, echoTint, echo*(1-0.70*center)*clamp01((1-v)/0.14))
			}
			c.Set(x, y, ' ', canvas.Bg(color))
		}
	}
}

// veilPose bends and rolls two overlapping spans at different rates. The
// envelope pins the tips while allowing the middle to twist in either direction.
func veilPose(u, t, standby, opening float64) (height, roll float64) {
	anchored := 4 * u * (1 - u)
	left := anchored * veilFalloff((u-0.28)/0.22)
	right := anchored * veilFalloff((u-0.72)/0.22)
	bend := left*math.Sin(0.92*t+0.22) - right*math.Sin(0.67*t+0.45)
	height = 0.135 + 0.21*u + (0.095+0.025*standby)*bend
	roll = left*(0.45+1.55*math.Sin(0.89*t+0.60)) +
		right*(-0.40+1.48*math.Sin(0.73*t-0.55))
	// The last fold lifts one span as the other dips, then opens both in place.
	lastFold := math.Sin(math.Pi*opening) * (left - right)
	height += 0.035 * lastFold
	roll = roll*(1-opening) + 1.30*lastFold
	return height, roll
}

func veilFalloff(distance float64) float64 { return math.Exp(-distance * distance) }

package tui

import (
	"math"
	"math/rand"

	"tuick-tack/internal/engine"
	"tuick-tack/internal/tui/fx"
)

const veilStandbyPace = 0.68

// veilAnimation keeps the curtain's phase continuous through timer transitions.
// The renderer only reads its phase and frame.
type veilAnimation struct {
	phase   float64
	pace    float64
	frame   fx.VeilFrame
	ambient float64
	rng     *rand.Rand
	gesture veilGesture
	delay   float64
}

type veilGestureKind int

const (
	veilDrag veilGestureKind = iota
	veilGust
	veilGustAndDrag
	veilQuiet
	veilGestureCount
)

type veilGesture struct {
	kind                        veilGestureKind
	center, direction, strength float64
	age, duration               float64
}

func newVeilAnimation(seed int64) veilAnimation {
	rng := rand.New(rand.NewSource(seed))
	return veilAnimation{
		pace: veilStandbyPace, frame: fx.VeilFrame{Standby: 1},
		ambient: 1, rng: rng, delay: 1.5 + rng.Float64(),
	}
}

func (a *veilAnimation) advance(dt float64, status engine.Status, reduced bool) {
	var pace, standby, finish float64
	switch status {
	case engine.Idle:
		pace, standby = veilStandbyPace, 1
	case engine.Running:
		pace = 1
	case engine.Finished:
		finish = 1
	}
	a.frame.Standby = approachVeil(a.frame.Standby, standby, dt*2)
	if reduced {
		a.frame.Finish = approachVeil(a.frame.Finish, finish, dt/1.25)
		a.pace = pace
		a.frame.Ripple = 0
		return
	}
	next := approachVeil(a.pace, pace, dt*2.5)
	step := (a.pace + next) * dt / 2
	a.pace = next
	canStart := finish == 0 && a.frame.Ripple == 0 && a.frame.Finish == 0
	if step > 0 || (finish == 1 && a.frame.Finish == 0) {
		ambient := 0.0
		if canStart {
			ambient = 1
		}
		a.ambient = approachVeil(a.ambient, ambient, dt*5)
		quiet := a.advanceGesture(step, canStart)
		a.phase += step * (1 - 0.86*quiet)
	}
	// Let an active gesture soften before either timer cue becomes visible.
	settled := a.ambient == 0 || a.gesture.age >= a.gesture.duration
	if finish == 0 || settled {
		a.frame.Finish = approachVeil(a.frame.Finish, finish, dt/1.25)
	}
	if settled {
		a.frame.Ripple = max(0, a.frame.Ripple-step/1.45)
	}
}

func (a *veilAnimation) advanceGesture(step float64, canStart bool) (quiet float64) {
	a.frame.Gesture = fx.VeilGesture{}
	g := &a.gesture
	if g.age >= g.duration {
		if !canStart {
			return 0
		}
		a.delay -= step
		if a.delay > 0 {
			return 0
		}
		step = -a.delay
		*g = veilGesture{
			kind:   veilGestureKind(a.rng.Intn(int(veilGestureCount))),
			center: 0.22 + 0.56*a.rng.Float64(), direction: float64(2*a.rng.Intn(2) - 1),
			strength: 0.72 + 0.28*a.rng.Float64(), duration: 1.9 + 1.1*a.rng.Float64(),
		}
		a.delay = 0.9 + 2.6*a.rng.Float64()
	}
	g.age = min(g.age+step, g.duration)
	progress := g.age / g.duration
	strength := g.strength * a.ambient
	signed := g.direction * strength
	a.frame.Gesture.Center = g.center
	switch g.kind {
	case veilDrag:
		// The neighboring span answers after the first bend has started.
		a.frame.Gesture.Lead = 0.72 * signed * veilPulse(progress/0.82)
		a.frame.Gesture.Follow = -0.58 * signed * veilPulse((progress-0.30)/0.70)
	case veilGustAndDrag:
		a.frame.Gesture.Lead = signed * veilPulse(progress/0.70)
		a.frame.Gesture.Follow = -0.62 * signed * veilPulse((progress-0.23)/0.77)
	case veilGust:
		a.frame.Gesture.Lead = signed * veilPulse(progress)
	case veilQuiet:
		quiet = strength * veilPulse(progress)
		a.frame.Gesture.Flutter = quiet * math.Sin(2*math.Pi*progress)
	}
	return quiet
}

func veilPulse(progress float64) float64 {
	if progress <= 0 || progress >= 1 {
		return 0
	}
	wave := math.Sin(math.Pi * progress)
	return wave * wave
}

func approachVeil(value, target, step float64) float64 {
	return min(value+step, max(value-step, target))
}

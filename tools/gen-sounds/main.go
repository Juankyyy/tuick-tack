// Command gen-sounds synthesizes the completion sound pack into assets/sounds.
//
// Every sound is original and built from oscillators (sine, soft square,
// triangle, bell/marimba/deep partial stacks and filtered noise ticks)
// mixed from short note recipes. Each sound has its own melodic gesture,
// so the pack reads as eight different alerts — from a chiptune motif with
// baked echo to a single descending glide — instead of one arpeggio in
// different timbres. No copyrighted samples are used. The generator is
// deterministic (including its noise source), so `go generate ./...` must
// not change committed files unless a recipe changes.
//
// Loudness is normalized per sound: a soft limiter caps peaks, then the
// mix is scaled so the RMS over the active region matches targetRMS for
// every sound. Switching sounds therefore does not change how loud the
// alert feels at the same volume.
package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

const (
	sampleRate = 44100
	bitDepth   = 16
	targetRMS  = 0.14
)

// wave identifies an oscillator shape used by a voice.
type wave int

const (
	waveSine wave = iota
	waveSoftSquare
	waveTriangle
	waveBell
	waveMarimba
	waveDeep
)

// voice is one oscillator note: an exponential decay from gain, a smooth
// attack, an optional exponential pitch glide (freqEnd) and an optional
// filtered-noise attack tick.
type voice struct {
	start   float64 // seconds from the sound start
	dur     float64
	tau     float64 // decay time constant
	attack  float64
	freq    float64
	freqEnd float64 // 0 keeps freq constant
	gain    float64
	w       wave
	noise   float64 // noise tick amount, 0..1
}

// spec is the recipe for one completion sound.
type spec struct {
	id       string
	dur      float64
	voices   []voice
	echoDly  float64 // seconds between baked echo taps; 0 disables them
	echoGain float64
	echoTaps int
}

// rngState feeds the deterministic noise source; render resets it per sound
// so regenerated files are byte-identical.
var rngState uint32

func noise() float64 {
	rngState = rngState*1664525 + 1013904223
	return float64(int32(rngState)) / 2147483648.0
}

// waveValue evaluates one oscillator at the given phase (in cycles).
func waveValue(w wave, phase float64) float64 {
	s := math.Sin(2 * math.Pi * phase)
	switch w {
	case waveSine:
		return s
	case waveSoftSquare:
		return 0.55*s + 0.45*math.Tanh(3*s)
	case waveTriangle:
		return 0.8*(2/math.Pi*math.Asin(s)) + 0.2*s
	case waveBell:
		return partials(phase, [][2]float64{{1, 1}, {2.02, 0.50}, {2.94, 0.25}, {4.20, 0.12}, {5.43, 0.06}}, 1.93)
	case waveMarimba:
		return partials(phase, [][2]float64{{1, 1}, {3.92, 0.28}, {9.24, 0.08}}, 1.36)
	case waveDeep:
		return partials(phase, [][2]float64{{1, 1}, {2.01, 0.40}, {3.03, 0.18}, {4.12, 0.08}}, 1.66)
	}
	return s
}

func partials(phase float64, parts [][2]float64, norm float64) float64 {
	v := 0.0
	for _, p := range parts {
		v += p[1] * math.Sin(2*math.Pi*phase*p[0])
	}
	return v / norm
}

// specs is the shipped pack. The first four IDs predate the rework and keep
// their config identity; their recipes are new. All eight are normalized
// to the same active-region RMS by render.
func specs() []spec {
	return []spec{
		{
			// Chiptune motif: soft-square bounce E5–G5–C6–G5–E6 over a
			// quiet sub-octave, with two baked echo taps.
			id: "digital", dur: 1.35, echoDly: 0.13, echoGain: 0.28, echoTaps: 2,
			voices: []voice{
				{start: 0.00, dur: 0.30, tau: 0.12, attack: 0.004, freq: 659.25, gain: 0.50, w: waveSoftSquare, noise: 0.10},
				{start: 0.10, dur: 0.30, tau: 0.12, attack: 0.004, freq: 783.99, gain: 0.48, w: waveSoftSquare, noise: 0.10},
				{start: 0.20, dur: 0.30, tau: 0.12, attack: 0.004, freq: 1046.50, gain: 0.46, w: waveSoftSquare, noise: 0.10},
				{start: 0.30, dur: 0.30, tau: 0.12, attack: 0.004, freq: 783.99, gain: 0.44, w: waveSoftSquare, noise: 0.10},
				{start: 0.40, dur: 0.70, tau: 0.25, attack: 0.004, freq: 1318.51, gain: 0.42, w: waveSoftSquare, noise: 0.08},
				{start: 0.00, dur: 0.30, tau: 0.12, attack: 0.004, freq: 329.63, gain: 0.16, w: waveSine},
				{start: 0.40, dur: 0.70, tau: 0.25, attack: 0.004, freq: 659.25, gain: 0.14, w: waveSine},
			},
		},
		{
			// Glassy bell figure descending G5–E5–D5–C5 with long tails.
			id: "chime", dur: 3.4,
			voices: []voice{
				{start: 0.00, dur: 2.2, tau: 0.65, attack: 0.010, freq: 783.99, gain: 0.50, w: waveBell},
				{start: 0.36, dur: 2.2, tau: 0.60, attack: 0.010, freq: 659.25, gain: 0.45, w: waveBell},
				{start: 0.72, dur: 2.2, tau: 0.55, attack: 0.010, freq: 587.33, gain: 0.42, w: waveBell},
				{start: 1.08, dur: 2.3, tau: 0.70, attack: 0.010, freq: 523.25, gain: 0.52, w: waveBell},
			},
		},
		{
			// Wooden mallet knocks in a low–mid rhythm, staccato.
			id: "marimba", dur: 1.65,
			voices: []voice{
				{start: 0.00, dur: 0.45, tau: 0.16, attack: 0.003, freq: 196.00, gain: 0.62, w: waveMarimba, noise: 0.22},
				{start: 0.13, dur: 0.45, tau: 0.16, attack: 0.003, freq: 261.63, gain: 0.58, w: waveMarimba, noise: 0.22},
				{start: 0.26, dur: 0.45, tau: 0.16, attack: 0.003, freq: 329.63, gain: 0.56, w: waveMarimba, noise: 0.20},
				{start: 0.45, dur: 0.45, tau: 0.16, attack: 0.003, freq: 196.00, gain: 0.54, w: waveMarimba, noise: 0.22},
				{start: 0.58, dur: 0.85, tau: 0.28, attack: 0.003, freq: 261.63, gain: 0.52, w: waveMarimba, noise: 0.18},
			},
		},
		{
			// Single low gong strike with a slight pitch sag and a soft
			// sub-octave; no melodic movement.
			id: "deep", dur: 3.2,
			voices: []voice{
				{start: 0.00, dur: 3.0, tau: 1.10, attack: 0.020, freq: 130.81, freqEnd: 126.0, gain: 0.80, w: waveDeep, noise: 0.30},
				{start: 0.00, dur: 3.0, tau: 1.20, attack: 0.020, freq: 65.41, freqEnd: 63.0, gain: 0.25, w: waveSine},
				{start: 0.15, dur: 1.6, tau: 0.80, attack: 0.015, freq: 196.00, gain: 0.12, w: waveSine},
			},
		},
		{
			// Two rising soft-square blips; the shortest, most discreet
			// alert in the pack.
			id: "pulse", dur: 0.55,
			voices: []voice{
				{start: 0.00, dur: 0.22, tau: 0.07, attack: 0.004, freq: 440.00, freqEnd: 659.25, gain: 0.55, w: waveSoftSquare, noise: 0.12},
				{start: 0.09, dur: 0.26, tau: 0.09, attack: 0.004, freq: 659.25, freqEnd: 987.77, gain: 0.50, w: waveSoftSquare, noise: 0.12},
			},
		},
		{
			// Two-tone coin gesture: a short B4 tick into a bright,
			// triangle E6 with a faint octave sparkle and one echo tap.
			id: "coin", dur: 1.4, echoDly: 0.16, echoGain: 0.18, echoTaps: 1,
			voices: []voice{
				{start: 0.00, dur: 0.30, tau: 0.08, attack: 0.003, freq: 493.88, gain: 0.50, w: waveTriangle, noise: 0.06},
				{start: 0.09, dur: 1.15, tau: 0.50, attack: 0.003, freq: 1318.51, gain: 0.46, w: waveTriangle, noise: 0.10},
				{start: 0.09, dur: 0.50, tau: 0.22, attack: 0.003, freq: 2637.02, gain: 0.12, w: waveSine},
			},
		},
		{
			// Fast descending triangle arpeggio with a marked baked delay.
			id: "wave", dur: 1.35, echoDly: 0.17, echoGain: 0.34, echoTaps: 2,
			voices: []voice{
				{start: 0.000, dur: 0.35, tau: 0.14, attack: 0.005, freq: 880.00, gain: 0.50, w: waveTriangle},
				{start: 0.095, dur: 0.35, tau: 0.14, attack: 0.005, freq: 783.99, gain: 0.48, w: waveTriangle},
				{start: 0.190, dur: 0.35, tau: 0.14, attack: 0.005, freq: 659.25, gain: 0.46, w: waveTriangle},
				{start: 0.285, dur: 0.35, tau: 0.14, attack: 0.005, freq: 587.33, gain: 0.44, w: waveTriangle},
				{start: 0.380, dur: 0.35, tau: 0.14, attack: 0.005, freq: 493.88, gain: 0.42, w: waveTriangle},
				{start: 0.475, dur: 0.60, tau: 0.22, attack: 0.005, freq: 392.00, gain: 0.40, w: waveTriangle},
			},
		},
		{
			// One soft downward glide (880 → 392 Hz) over a quiet
			// sub-octave. The least pixel-flavoured alert in the pack.
			id: "blip", dur: 0.65,
			voices: []voice{
				{start: 0.00, dur: 0.45, tau: 0.22, attack: 0.008, freq: 880.00, freqEnd: 392.00, gain: 0.58, w: waveSoftSquare, noise: 0.05},
				{start: 0.00, dur: 0.45, tau: 0.22, attack: 0.008, freq: 440.00, freqEnd: 196.00, gain: 0.18, w: waveSine},
			},
		},
	}
}

// render mixes a spec into mono samples: voices, baked echo, a final
// raised-cosine fade, soft limiting and loudness normalization.
func render(sp spec) []float64 {
	rngState = 987654321
	total := int(sp.dur * sampleRate)
	samples := make([]float64, total)
	for _, v := range sp.voices {
		const endFade = 0.07 // linear fade over the voice's last 70 ms
		start := int(v.start * sampleRate)
		length := int(v.dur * sampleRate)
		phase := 0.0
		lp := 0.0
		for i := 0; i < length && start+i < total; i++ {
			t := float64(i) / sampleRate
			f := v.freq
			if v.freqEnd > 0 {
				f = v.freq * math.Pow(v.freqEnd/v.freq, t/v.dur)
			}
			phase += f / sampleRate
			env := math.Exp(-t / v.tau)
			att := math.Min(1, t/v.attack)
			env *= att * att * (3 - 2*att) // smoothstep attack
			if rem := v.dur - t; rem < endFade {
				env *= math.Max(0, rem) / endFade
			}
			val := waveValue(v.w, phase)
			if v.noise > 0 {
				lp += 0.12 * (noise() - lp)
				val += v.noise * lp * math.Exp(-t/0.018) * 2.2
			}
			samples[start+i] += val * env * v.gain
		}
	}
	if sp.echoTaps > 0 {
		src := append([]float64(nil), samples...)
		d := int(sp.echoDly * sampleRate)
		g := sp.echoGain
		for tap := 1; tap <= sp.echoTaps; tap++ {
			off := tap * d
			for i := off; i < total; i++ {
				samples[i] += src[i-off] * g
			}
			g *= 0.55
		}
	}
	// Raised-cosine fade over the last 120 ms: 1 at the fade start, 0 at EOF.
	fade := int(0.12 * sampleRate)
	for i := total - fade; i < total; i++ {
		x := float64(i-(total-fade)) / float64(fade)
		samples[i] *= 0.5 - 0.5*math.Cos(math.Pi*(1-x))
	}
	softLimit(samples)
	normalizeActiveRMS(samples, targetRMS)
	return samples
}

// softLimit compresses peaks above the knee towards the ceiling so
// transient-heavy sounds can reach the shared loudness target.
func softLimit(samples []float64) {
	const knee, ceil = 0.72, 0.89
	for i, s := range samples {
		if a := math.Abs(s); a > knee {
			samples[i] = math.Copysign(knee+(ceil-knee)*math.Tanh((a-knee)/(ceil-knee)), s)
		}
	}
}

// normalizeActiveRMS scales the mix so the RMS over its active region
// (first to last sample above 8% of peak) hits target, then caps the peak
// at 0.89 (-1 dBFS) so no recipe can clip in the PCM conversion.
func normalizeActiveRMS(samples []float64, target float64) {
	peak := 0.0
	for _, s := range samples {
		if a := math.Abs(s); a > peak {
			peak = a
		}
	}
	if peak == 0 {
		return
	}
	thr := 0.08 * peak
	lo, hi := -1, -1
	for i, s := range samples {
		if math.Abs(s) > thr {
			if lo < 0 {
				lo = i
			}
			hi = i
		}
	}
	if lo < 0 || hi <= lo {
		return
	}
	sum := 0.0
	for _, s := range samples[lo : hi+1] {
		sum += s * s
	}
	rms := math.Sqrt(sum / float64(hi-lo+1))
	if rms == 0 {
		return
	}
	scale := target / rms
	if p := peak * scale; p > 0.89 {
		scale *= 0.89 / p
	}
	for i := range samples {
		samples[i] *= scale
	}
}

// metrics reports the peak and active-region RMS of a rendered sound.
func metrics(samples []float64) (peak, activeRMS float64) {
	for _, s := range samples {
		if a := math.Abs(s); a > peak {
			peak = a
		}
	}
	thr := 0.08 * peak
	lo, hi := -1, -1
	for i, s := range samples {
		if math.Abs(s) > thr {
			if lo < 0 {
				lo = i
			}
			hi = i
		}
	}
	if lo < 0 || hi <= lo {
		return peak, 0
	}
	sum := 0.0
	for _, s := range samples[lo : hi+1] {
		sum += s * s
	}
	return peak, math.Sqrt(sum / float64(hi-lo+1))
}

func main() {
	root := repoRoot()
	outDir := filepath.Join(root, "assets", "sounds")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fail(err)
	}
	for _, sp := range specs() {
		samples := render(sp)
		path := filepath.Join(outDir, sp.id+".wav")
		if err := writeWAV(path, samples); err != nil {
			fail(err)
		}
		peak, actRMS := metrics(samples)
		fmt.Printf("gen-sounds: wrote %s (%.1fs, %d KB, peak %.3f, RMS %.3f)\n",
			path, float64(len(samples))/sampleRate, len(samples)*bitDepth/8/1024, peak, actRMS)
	}
}

func writeWAV(path string, samples []float64) error {
	dataSize := len(samples) * bitDepth / 8
	buf := make([]byte, 44+dataSize)
	copy(buf[0:], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:], uint32(36+dataSize))
	copy(buf[8:], "WAVE")
	copy(buf[12:], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:], 16)
	binary.LittleEndian.PutUint16(buf[20:], 1) // PCM
	binary.LittleEndian.PutUint16(buf[22:], 1) // mono
	binary.LittleEndian.PutUint32(buf[24:], sampleRate)
	binary.LittleEndian.PutUint32(buf[28:], sampleRate*bitDepth/8)
	binary.LittleEndian.PutUint16(buf[32:], bitDepth/8)
	binary.LittleEndian.PutUint16(buf[34:], bitDepth)
	copy(buf[36:], "data")
	binary.LittleEndian.PutUint32(buf[40:], uint32(dataSize))

	for i, s := range samples {
		v := int16(math.Round(s * 32767))
		binary.LittleEndian.PutUint16(buf[44+i*2:], uint16(v))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, buf, 0o644)
}

// repoRoot walks up from the working directory until it finds go.mod, so the
// generator writes to the repository assets/ directory regardless of where it
// is invoked from.
func repoRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "."
		}
		dir = parent
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "gen-sounds:", err)
	os.Exit(1)
}

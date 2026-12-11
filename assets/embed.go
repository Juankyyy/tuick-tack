// Package assets embeds the generated runtime assets: the completion sound
// pack and the tray icons. It also hosts the generated branding banner, which
// is not embedded in the executable. The files are committed; regenerate them
// with `go generate ./...`.
package assets

import _ "embed"

//go:generate go run ../tools/gen-sounds
//go:generate go run ../tools/gen-icons
//go:generate go run ../tools/gen-banner

// ChimeWAV is a descending glassy bell figure (44.1 kHz, 16-bit, mono).
//
//go:embed sounds/chime.wav
var ChimeWAV []byte

// MarimbaWAV is a warm wooden-mallet figure (44.1 kHz, 16-bit, mono).
//
//go:embed sounds/marimba.wav
var MarimbaWAV []byte

// DigitalWAV is a clean synth motif (44.1 kHz, 16-bit, mono).
//
//go:embed sounds/digital.wav
var DigitalWAV []byte

// DeepWAV is a low resonant gong (44.1 kHz, 16-bit, mono).
//
//go:embed sounds/deep.wav
var DeepWAV []byte

// PulseWAV is two rising soft-square blips (44.1 kHz, 16-bit, mono).
//
//go:embed sounds/pulse.wav
var PulseWAV []byte

// CoinWAV is a two-tone coin gesture (44.1 kHz, 16-bit, mono).
//
//go:embed sounds/coin.wav
var CoinWAV []byte

// WaveWAV is a descending triangle arpeggio with baked delay (44.1 kHz, 16-bit, mono).
//
//go:embed sounds/wave.wav
var WaveWAV []byte

// BlipWAV is a single soft downward glide (44.1 kHz, 16-bit, mono).
//
//go:embed sounds/blip.wav
var BlipWAV []byte

// IdleIcon is the tray icon used while no countdown is active.
//
//go:embed icons/idle.ico
var IdleIcon []byte

// RunningIcon is the tray icon used while a countdown runs.
//
//go:embed icons/running.ico
var RunningIcon []byte

// PausedIcon is the tray icon used while a countdown is paused.
//
//go:embed icons/paused.ico
var PausedIcon []byte

// FinishedIcon is the tray icon used when a countdown has reached zero.
//
//go:embed icons/finished.ico
var FinishedIcon []byte

// The PNG variants are the 32 px macOS menu-bar images, shown at 16 pt.

// IdleIconPNG is the macOS menu-bar icon used while no countdown is active.
//
//go:embed icons/idle.png
var IdleIconPNG []byte

// RunningIconPNG is the macOS menu-bar icon used while a countdown runs.
//
//go:embed icons/running.png
var RunningIconPNG []byte

// PausedIconPNG is the macOS menu-bar icon used while a countdown is paused.
//
//go:embed icons/paused.png
var PausedIconPNG []byte

// FinishedIconPNG is the macOS menu-bar icon used when a countdown finishes.
//
//go:embed icons/finished.png
var FinishedIconPNG []byte

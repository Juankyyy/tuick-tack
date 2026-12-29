// Package config owns the persisted preferences: presets, theme, background,
// sound selection and volume.
//
// The daemon is the only writer. Load falls back to defaults when the file is
// missing, and backs up an unreadable or invalid file before doing the same.
package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// Version is the schema version understood by this build.
	Version = 18
	// MaxPresets is the maximum number of stored presets.
	MaxPresets = 16
	// MinSeconds and MaxSeconds bound a preset or countdown.
	MinSeconds = 1
	MaxSeconds = 86400
	// MaxLabelRunes bounds preset labels and countdown names.
	MaxLabelRunes = 32
)

// Quick countdown presentation modes stored in config.json.
const (
	QuickCountdownOpenTUI    = "open_tui"
	QuickCountdownBackground = "background"

	// DefaultQuickCountdown opens the TUI after a terminal duration command.
	DefaultQuickCountdown = QuickCountdownOpenTUI
)

// Tray tooltip styles stored in config.json. None uses the Windows tooltip.
const (
	TrayTooltipNone     = "none"
	TrayTooltipCompact  = "compact"
	TrayTooltipDetailed = "detailed"
)

func ValidTrayTooltip(style string) bool {
	switch style {
	case TrayTooltipNone, TrayTooltipCompact, TrayTooltipDetailed:
		return true
	}
	return false
}

// Sound names are stable identifiers stored in config.json.
const (
	SoundChime   = "chime"
	SoundMarimba = "marimba"
	SoundDigital = "digital"
	SoundDeep    = "deep"
	SoundPulse   = "pulse"
	SoundCoin    = "coin"
	SoundWave    = "wave"
	SoundBlip    = "blip"
)

// Sounds lists the supported completion sounds in UI order. The first four
// predate the expanded pack, so existing selections keep their position.
var Sounds = []string{
	SoundChime, SoundMarimba, SoundDigital, SoundDeep,
	SoundPulse, SoundCoin, SoundWave, SoundBlip,
}

// Volume bounds and the defaults used by a fresh or migrated config.
const (
	DefaultSound  = SoundDigital
	DefaultVolume = 80
	MinVolume     = 0
	MaxVolume     = 100
)

// Theme names are stable identifiers stored in config.json.
const (
	ThemeCatppuccin        = "catppuccin"
	ThemeTokyoNight        = "tokyo-night"
	ThemeDracula           = "dracula"
	ThemeMaterialPalenight = "material-palenight"
	ThemeGruvbox           = "gruvbox"
	ThemeNord              = "nord"
	ThemeEverforest        = "everforest"
	ThemeKanagawa          = "kanagawa"
	ThemeRosePine          = "rose-pine"
	ThemeOsakaJade         = "osaka-jade"
	ThemeRistretto         = "ristretto"
	ThemeMatteBlack        = "matte-black"
	ThemeVantablack        = "vantablack"

	// DefaultTheme is the theme used by a fresh configuration.
	DefaultTheme = ThemeCatppuccin
)

// Themes lists the supported themes in picker order. The first entry is the
// default for a fresh configuration.
var Themes = []string{
	ThemeCatppuccin,
	ThemeTokyoNight,
	ThemeDracula,
	ThemeMaterialPalenight,
	ThemeGruvbox,
	ThemeNord,
	ThemeEverforest,
	ThemeKanagawa,
	ThemeRosePine,
	ThemeOsakaJade,
	ThemeRistretto,
	ThemeMatteBlack,
	ThemeVantablack,
}

// Background names are stable identifiers stored in config.json. They are
// separate from the theme: the theme owns the palette and the background owns
// the ambient layer painted behind the stage.
const (
	BackgroundAurora     = "aurora"
	BackgroundAuroraVeil = "aurora_veil"
	BackgroundStars      = "stars"
	BackgroundFireflies  = "fireflies"
	BackgroundRain       = "rain"
	BackgroundWaves      = "waves"
	BackgroundGrid       = "grid"
	BackgroundAcrylic    = "acrylic"

	DefaultBackground = BackgroundAuroraVeil
)

// Backgrounds lists the supported backgrounds in cycle order.
var Backgrounds = []string{
	BackgroundAuroraVeil,
	BackgroundStars,
	BackgroundRain,
	BackgroundAcrylic,
}

const (
	VeilFreeEnds      = "free_ends"
	VeilLowerEcho     = "lower_echo"
	VeilSideEmbrace   = "side_embrace"
	VeilDiagonalDrift = "diagonal_drift"
	VeilClassic       = "classic"
	DefaultVeilStyle  = VeilFreeEnds
)

func ValidVeilStyle(style string) bool {
	switch style {
	case VeilFreeEnds, VeilLowerEcho, VeilSideEmbrace, VeilDiagonalDrift, VeilClassic:
		return true
	}
	return false
}

// Preset is a named duration. IDs are stable across restarts.
type Preset struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Seconds int    `json:"seconds"`
}

const (
	MiniTimerBackgroundSolid        = "solid"
	MiniTimerBackgroundAcrylic      = "acrylic"
	legacyMiniTimerBackgroundTinted = "tinted_acrylic"
)

func ValidMiniTimerBackground(name string) bool {
	switch name {
	case MiniTimerBackgroundSolid, MiniTimerBackgroundAcrylic:
		return true
	default:
		return false
	}
}

// MiniTimerSettings holds the Windows overlay preferences. An empty Theme
// follows the TUI theme; PrimaryOnly disables automatic monitor selection.
type MiniTimerSettings struct {
	Enabled         bool   `json:"enabled"`
	PrimaryOnly     bool   `json:"primary_only"`
	AllowFullscreen bool   `json:"allow_fullscreen"`
	Theme           string `json:"theme"`
	Background      string `json:"background"`
}

// Config is the on-disk configuration.
type Config struct {
	Version                 int      `json:"version"`
	Theme                   string   `json:"theme"`
	Background              string   `json:"background"`
	AuroraVeilStyle         string   `json:"aurora_veil_style"`
	ReadableText            bool     `json:"readable_text"`
	QuickCountdown          string   `json:"quick_countdown"`
	TrayTooltip             string   `json:"tray_tooltip"`
	ReduceMotion            bool     `json:"reduce_motion"`
	CompletionNotifications bool     `json:"completion_notifications"`
	MiniTimer               bool     `json:"mini_timer"`
	MiniTimerPrimaryOnly    bool     `json:"mini_timer_primary_only,omitempty"`
	MiniTimerFullscreen     bool     `json:"mini_timer_fullscreen,omitempty"`
	MiniTimerTheme          string   `json:"mini_timer_theme,omitempty"`
	MiniTimerBackground     string   `json:"mini_timer_background"`
	Sound                   bool     `json:"sound"`
	SoundName               string   `json:"sound_name"`
	Volume                  int      `json:"volume"`
	Presets                 []Preset `json:"presets"`
}

// MiniTimerSettings returns the active Windows overlay preferences.
func (c Config) MiniTimerSettings() MiniTimerSettings {
	return MiniTimerSettings{
		Enabled:         c.MiniTimer,
		PrimaryOnly:     c.MiniTimerPrimaryOnly,
		AllowFullscreen: c.MiniTimerFullscreen,
		Theme:           c.MiniTimerTheme,
		Background:      c.MiniTimerBackground,
	}
}

// SetMiniTimerSettings stores the overlay preferences in the config.
func (c *Config) SetMiniTimerSettings(s MiniTimerSettings) {
	c.MiniTimer = s.Enabled
	c.MiniTimerPrimaryOnly = s.PrimaryOnly
	c.MiniTimerFullscreen = s.AllowFullscreen
	c.MiniTimerTheme = s.Theme
	c.MiniTimerBackground = s.Background
	switch c.MiniTimerBackground {
	case "": // Older daemons do not include a background in the settings payload.
		c.MiniTimerBackground = MiniTimerBackgroundSolid
	case legacyMiniTimerBackgroundTinted:
		c.MiniTimerBackground = MiniTimerBackgroundAcrylic
	}
}

// Default returns a fresh default configuration.
func Default() Config {
	return Config{
		Version:             Version,
		Theme:               DefaultTheme,
		Background:          DefaultBackground,
		AuroraVeilStyle:     DefaultVeilStyle,
		QuickCountdown:      DefaultQuickCountdown,
		TrayTooltip:         TrayTooltipNone,
		MiniTimer:           true,
		MiniTimerBackground: MiniTimerBackgroundSolid,
		Sound:               true,
		SoundName:           DefaultSound,
		Volume:              DefaultVolume,
		Presets: []Preset{
			{ID: "p5", Label: "5 min", Seconds: 300},
			{ID: "p10", Label: "10 min", Seconds: 600},
			{ID: "p15", Label: "15 min", Seconds: 900},
		},
	}
}

// ValidSound reports whether name is a supported completion sound.
func ValidSound(name string) bool {
	for _, s := range Sounds {
		if s == name {
			return true
		}
	}
	return false
}

// ValidVolume reports whether n is inside the accepted volume range.
func ValidVolume(n int) bool {
	return n >= MinVolume && n <= MaxVolume
}

// ValidTheme reports whether name is a supported theme.
func ValidTheme(name string) bool {
	for _, t := range Themes {
		if t == name {
			return true
		}
	}
	return false
}

// ValidQuickCountdown reports whether name is a supported presentation mode
// for terminal duration commands.
func ValidQuickCountdown(name string) bool {
	return name == QuickCountdownOpenTUI || name == QuickCountdownBackground
}

// NextQuickCountdown returns the other terminal command mode.
func NextQuickCountdown(name string) string {
	if name == QuickCountdownBackground {
		return QuickCountdownOpenTUI
	}
	return QuickCountdownBackground
}

// ValidBackground reports whether name is a supported ambient background.
func ValidBackground(name string) bool {
	for _, b := range Backgrounds {
		if b == name {
			return true
		}
	}
	return false
}

// NextBackground returns the next background in cycle order.
func NextBackground(name string) string {
	for i, b := range Backgrounds {
		if b == name {
			return Backgrounds[(i+1)%len(Backgrounds)]
		}
	}
	return Backgrounds[0]
}

// ValidSeconds reports whether n is inside the accepted duration range.
func ValidSeconds(n int) bool {
	return n >= MinSeconds && n <= MaxSeconds
}

// ValidLabel validates a user-facing label: 1..32 printable runes, trimmed by
// the caller or here for convenience.
func ValidLabel(label string) bool {
	label = strings.TrimSpace(label)
	if label == "" || utf8.RuneCountInString(label) > MaxLabelRunes {
		return false
	}
	for _, r := range label {
		if r == utf8.RuneError || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// ValidPresetID reports whether an ID can be stored. Generated IDs are
// lowercase hex, but imported configs may use short readable IDs.
func ValidPresetID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') &&
			!(r >= '0' && r <= '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

// Migrate upgrades a decoded configuration to the current schema. Version 1
// had no sound selection or volume, so both take the v2 defaults. Version 5
// adds the ambient background, which starts as the original aurora. Version 6
// adds the black readable-text bands used by the transparent "none" background;
// they start enabled. Version 7 adds the taskbar mini timer; it starts enabled.
// Version 8 replaces the original Midnight, Ember and Mono palettes with the
// theme library, so the three old identifiers map to their closest
// replacements. Version 9 adds overlay options. Their zero values are automatic
// display, fullscreen off and the TUI theme; the existing mini_timer switch is
// retained. Version 10 adds the terminal duration command presentation, which
// opens the TUI by default. Version 11 adds reduced motion and completion
// notifications, both disabled by default to preserve the existing behavior.
// Version 12 removes the remembered TUI window placement: older files may still
// carry window_width, window_height and window_position, but the decoder
// ignores them and the next save drops them. Version 13 adds the mini timer
// background, which defaults to the original solid panel. Version 14 maps
// the retired tinted acrylic background to neutral acrylic.
// Version 16 replaces the transparent "none" mode with acrylic and makes
// readable bands opt-in. Version 17 adds the Aurora Veil style, defaulting to
// Free Ends without changing the selected background. Version 18 replaces
// retired backgrounds with Aurora Veil.
func Migrate(c Config) (Config, bool) {
	if c.Version >= Version {
		return c, false
	}
	if c.Version < 2 {
		c.SoundName = DefaultSound
		c.Volume = DefaultVolume
	}
	if c.Version < 5 {
		c.Background = DefaultBackground
	}
	if c.Version < 7 {
		c.MiniTimer = true
	}
	if c.Version < 8 {
		switch c.Theme {
		case "midnight":
			c.Theme = ThemeCatppuccin
		case "ember":
			c.Theme = ThemeRistretto
		case "mono":
			c.Theme = ThemeVantablack
		}
	}
	if c.Version < 9 {
		c.SetMiniTimerSettings(MiniTimerSettings{Enabled: c.MiniTimer})
	}
	if c.Version < 10 {
		c.QuickCountdown = DefaultQuickCountdown
	}
	if c.Version < 11 {
		c.ReduceMotion = false
		c.CompletionNotifications = false
	}
	if c.Version < 13 {
		c.MiniTimerBackground = MiniTimerBackgroundSolid
	}
	if c.Version < 14 && c.MiniTimerBackground == legacyMiniTimerBackgroundTinted {
		c.MiniTimerBackground = MiniTimerBackgroundAcrylic
	}
	if c.Version < 15 {
		c.TrayTooltip = TrayTooltipNone
	}
	if c.Version < 16 {
		if c.Background == "none" {
			c.Background = BackgroundAcrylic
		}
		c.ReadableText = false
	}
	if c.Version < 17 {
		c.AuroraVeilStyle = DefaultVeilStyle
	}
	if c.Version < 18 {
		switch c.Background {
		case BackgroundAurora, BackgroundFireflies, BackgroundWaves, BackgroundGrid:
			c.Background = DefaultBackground
		}
	}
	c.Version = Version
	return c, true
}

// Validate checks the schema and every preset. It does not normalize values.
func Validate(c Config) error {
	if c.Version != Version {
		return fmt.Errorf("unsupported config version %d", c.Version)
	}
	if !ValidTheme(c.Theme) {
		return fmt.Errorf("unknown theme %q", c.Theme)
	}
	if c.MiniTimerTheme != "" && !ValidTheme(c.MiniTimerTheme) {
		return fmt.Errorf("unknown mini timer theme %q", c.MiniTimerTheme)
	}
	if !ValidMiniTimerBackground(c.MiniTimerBackground) {
		return fmt.Errorf("unknown mini timer background %q", c.MiniTimerBackground)
	}
	if !ValidQuickCountdown(c.QuickCountdown) {
		return fmt.Errorf("unknown quick countdown mode %q", c.QuickCountdown)
	}
	if !ValidTrayTooltip(c.TrayTooltip) {
		return fmt.Errorf("unknown tray tooltip style %q", c.TrayTooltip)
	}
	if !ValidBackground(c.Background) {
		return fmt.Errorf("unknown background %q", c.Background)
	}
	if !ValidVeilStyle(c.AuroraVeilStyle) {
		return fmt.Errorf("unknown Aurora Veil style %q", c.AuroraVeilStyle)
	}
	if !ValidSound(c.SoundName) {
		return fmt.Errorf("unknown sound %q", c.SoundName)
	}
	if !ValidVolume(c.Volume) {
		return fmt.Errorf("volume %d is outside %d..%d", c.Volume, MinVolume, MaxVolume)
	}
	if len(c.Presets) > MaxPresets {
		return fmt.Errorf("too many presets: %d (max %d)", len(c.Presets), MaxPresets)
	}
	seen := make(map[string]bool, len(c.Presets))
	for i, p := range c.Presets {
		if !ValidPresetID(p.ID) {
			return fmt.Errorf("preset %d has invalid id %q", i, p.ID)
		}
		if seen[p.ID] {
			return fmt.Errorf("duplicate preset id %q", p.ID)
		}
		seen[p.ID] = true
		if !ValidLabel(p.Label) {
			return fmt.Errorf("preset %q has an invalid label", p.ID)
		}
		if !ValidSeconds(p.Seconds) {
			return fmt.Errorf("preset %q has invalid seconds %d", p.ID, p.Seconds)
		}
	}
	return nil
}

// Normalize trims labels and fills a missing preset list. It is used after
// decoding so harmless whitespace does not invalidate a config.
func Normalize(c Config) Config {
	if c.AuroraVeilStyle == "" {
		c.AuroraVeilStyle = DefaultVeilStyle
	}
	if c.Background == "" {
		// A v5 file edited by hand may lose the field; keep the rest of the
		// settings instead of backing up the whole config.
		c.Background = DefaultBackground
	}
	if c.QuickCountdown == "" {
		// A hand-edited current file may omit the mode; keep its other settings.
		c.QuickCountdown = DefaultQuickCountdown
	}
	if c.MiniTimerBackground == "" {
		c.MiniTimerBackground = MiniTimerBackgroundSolid
	}
	if c.TrayTooltip == "" {
		c.TrayTooltip = TrayTooltipNone
	}
	for i := range c.Presets {
		c.Presets[i].Label = strings.TrimSpace(c.Presets[i].Label)
	}
	if c.Presets == nil {
		c.Presets = []Preset{}
	}
	return c
}

// NewPresetID returns a random stable ID for a custom preset.
func NewPresetID() string {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("p%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

// NewPreset builds a custom preset with a generated ID and trimmed label.
func NewPreset(label string, seconds int) Preset {
	return Preset{ID: NewPresetID(), Label: strings.TrimSpace(label), Seconds: seconds}
}

// Copy returns a deep copy safe to mutate without touching the original.
func (c Config) Copy() Config {
	out := c
	out.Presets = append([]Preset(nil), c.Presets...)
	return out
}

// ErrInvalid is wrapped by validation failures in the store.
var ErrInvalid = errors.New("invalid config")

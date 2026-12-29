package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDefault(t *testing.T) {
	c := Default()
	if err := Validate(c); err != nil {
		t.Fatalf("default config invalid: %v", err)
	}
	if len(c.Presets) != 3 || c.Presets[0].Seconds != 300 || c.Presets[2].Seconds != 900 {
		t.Fatalf("unexpected default presets: %+v", c.Presets)
	}
	if c.Theme != DefaultTheme || !c.Sound {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if c.Background != DefaultBackground {
		t.Fatalf("background = %q, want %q", c.Background, DefaultBackground)
	}
	if c.ReadableText {
		t.Fatal("readable bands should start off")
	}
	if !c.MiniTimer {
		t.Fatal("mini timer should start enabled")
	}
	if c.Version != Version || c.SoundName != DefaultSound || c.Volume != DefaultVolume {
		t.Fatalf("unexpected sound defaults: %+v", c)
	}
	if c.QuickCountdown != DefaultQuickCountdown || DefaultQuickCountdown != QuickCountdownOpenTUI {
		t.Fatalf("quick countdown default = %q, want %q", c.QuickCountdown, DefaultQuickCountdown)
	}
}

func TestMigrateV15Acrylic(t *testing.T) {
	c := Default()
	c.Version = 15
	c.Background = "none"
	c.ReadableText = true
	c.MiniTimerBackground = MiniTimerBackgroundAcrylic
	c, migrated := Migrate(c)
	if !migrated || c.Version != Version || c.Background != BackgroundAcrylic ||
		c.ReadableText || c.MiniTimerBackground != MiniTimerBackgroundAcrylic {
		t.Fatalf("v15 migration mismatch: %+v", c)
	}
	c.ReadableText = true
	if current, migrated := Migrate(c); migrated || !current.ReadableText {
		t.Fatalf("current opt-in changed: %+v", current)
	}
}

func TestMigrateV14KeepsNativeTrayTooltip(t *testing.T) {
	c := Default()
	c.Version = 14
	c.TrayTooltip = ""
	c.MiniTimerBackground = MiniTimerBackgroundAcrylic
	got, changed := Migrate(c)
	if !changed || got.Version != Version || got.TrayTooltip != TrayTooltipNone ||
		got.MiniTimerBackground != MiniTimerBackgroundAcrylic {
		t.Fatalf("migrated config = %+v, changed = %v", got, changed)
	}
}

func TestQuickCountdownModes(t *testing.T) {
	if !ValidQuickCountdown(QuickCountdownOpenTUI) || !ValidQuickCountdown(QuickCountdownBackground) {
		t.Fatal("both quick countdown modes must be valid")
	}
	for _, bad := range []string{"", "tray", "OpenTUI"} {
		if ValidQuickCountdown(bad) {
			t.Errorf("ValidQuickCountdown(%q) = true, want false", bad)
		}
	}
	if got := NextQuickCountdown(QuickCountdownOpenTUI); got != QuickCountdownBackground {
		t.Errorf("NextQuickCountdown(open_tui) = %q", got)
	}
	if got := NextQuickCountdown(QuickCountdownBackground); got != QuickCountdownOpenTUI {
		t.Errorf("NextQuickCountdown(background) = %q", got)
	}
	if got := NextQuickCountdown("unknown"); got != QuickCountdownBackground {
		t.Errorf("NextQuickCountdown(unknown) = %q", got)
	}
}

func TestMigrateV9AddsOpenTUIQuickCountdown(t *testing.T) {
	c := Default()
	c.Version = 9
	c.QuickCountdown = ""
	c.Theme = ThemeNord
	c.Sound = false
	c.MiniTimer = false
	got, changed := Migrate(c)
	if !changed || got.Version != Version {
		t.Fatalf("Migrate(v9) changed=%v version=%d, want changed to %d", changed, got.Version, Version)
	}
	if got.QuickCountdown != QuickCountdownOpenTUI {
		t.Fatalf("v9 migration quick_countdown = %q, want %q", got.QuickCountdown, QuickCountdownOpenTUI)
	}
	if got.Theme != ThemeNord || got.Sound || got.MiniTimer || got.MiniTimerSettings() != (MiniTimerSettings{Background: MiniTimerBackgroundSolid}) {
		t.Fatalf("v9 migration changed existing settings: %+v", got)
	}
	if err := Validate(got); err != nil {
		t.Fatalf("migrated config invalid: %v", err)
	}
}

func TestThemeCatalog(t *testing.T) {
	if !ValidTheme(DefaultTheme) {
		t.Fatalf("default theme %q is not valid", DefaultTheme)
	}
	if len(Themes) == 0 {
		t.Fatal("Themes is empty")
	}
	if Themes[0] != DefaultTheme {
		t.Fatalf("Themes[0] = %q, want the default %q", Themes[0], DefaultTheme)
	}
	seen := make(map[string]bool, len(Themes))
	for _, name := range Themes {
		if !ValidTheme(name) {
			t.Errorf("%q is not valid", name)
		}
		if seen[name] {
			t.Errorf("%q appears twice", name)
		}
		seen[name] = true
	}
	for _, old := range []string{"midnight", "ember", "mono", ""} {
		if ValidTheme(old) {
			t.Errorf("retired theme %q should be invalid", old)
		}
	}
}

func TestMigrateRetiredThemes(t *testing.T) {
	tests := map[string]string{
		"midnight": ThemeCatppuccin,
		"ember":    ThemeRistretto,
		"mono":     ThemeVantablack,
	}
	for old, want := range tests {
		c := Default()
		c.Version = 7
		c.Theme = old
		got, changed := Migrate(c)
		if !changed || got.Version != Version || got.Theme != want {
			t.Errorf("Migrate(%q) = version %d theme %q changed %v, want %d/%q",
				old, got.Version, got.Theme, changed, Version, want)
		}
		if err := Validate(got); err != nil {
			t.Errorf("migrated %q is invalid: %v", old, err)
		}
	}
}

func TestBackgroundCycle(t *testing.T) {
	if !ValidBackground(DefaultBackground) {
		t.Fatalf("default background %q is not valid", DefaultBackground)
	}
	for i, name := range Backgrounds {
		if !ValidBackground(name) {
			t.Errorf("%q is not valid", name)
		}
		if got, want := NextBackground(name), Backgrounds[(i+1)%len(Backgrounds)]; got != want {
			t.Errorf("NextBackground(%q) = %q, want %q", name, got, want)
		}
	}
	if got := NextBackground("nope"); got != Backgrounds[0] {
		t.Errorf("unknown background fell back to %q, want %q", got, Backgrounds[0])
	}
	if ValidBackground("") {
		t.Error("empty background should be invalid")
	}
}

func TestMigrateRetiredBackgrounds(t *testing.T) {
	for _, name := range []string{BackgroundAurora, BackgroundFireflies, BackgroundWaves, BackgroundGrid, BackgroundAuroraVeil, BackgroundStars, BackgroundRain, BackgroundAcrylic} {
		t.Run(name, func(t *testing.T) {
			c := Default()
			c.Version = 17
			c.Background = name
			c.AuroraVeilStyle = VeilClassic
			c.Volume = 35
			got, changed := Migrate(c)
			want := name
			if !ValidBackground(name) {
				want = BackgroundAuroraVeil
			}
			if !changed || got.Version != Version || got.Background != want || got.AuroraVeilStyle != VeilClassic || got.Volume != 35 {
				t.Fatalf("migration of %q: %+v, changed=%v", name, got, changed)
			}
			if err := Validate(got); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	base := Default()
	tests := []struct {
		name string
		mod  func(*Config)
		ok   bool
	}{
		{"valid", func(*Config) {}, true},
		{"no presets", func(c *Config) { c.Presets = nil }, true},
		{"bad version", func(c *Config) { c.Version = Version + 1 }, false},
		{"bad theme", func(c *Config) { c.Theme = "neon" }, false},
		{"bad background", func(c *Config) { c.Background = "neon" }, false},
		{"quick countdown background", func(c *Config) { c.QuickCountdown = QuickCountdownBackground }, true},
		{"bad quick countdown", func(c *Config) { c.QuickCountdown = "tray" }, false},
		{"bad sound", func(c *Config) { c.SoundName = "airhorn" }, false},
		{"low volume", func(c *Config) { c.Volume = -1 }, false},
		{"high volume", func(c *Config) { c.Volume = 101 }, false},
		{"too many", func(c *Config) {
			for i := 0; i < MaxPresets+1; i++ {
				c.Presets = append(c.Presets, Preset{ID: NewPresetID(), Label: "x", Seconds: 1})
			}
		}, false},
		{"empty label", func(c *Config) { c.Presets[0].Label = " " }, false},
		{"long label", func(c *Config) { c.Presets[0].Label = strings.Repeat("a", MaxLabelRunes+1) }, false},
		{"control label", func(c *Config) { c.Presets[0].Label = "a\nb" }, false},
		{"zero seconds", func(c *Config) { c.Presets[0].Seconds = 0 }, false},
		{"too long", func(c *Config) { c.Presets[0].Seconds = MaxSeconds + 1 }, false},
		{"bad id", func(c *Config) { c.Presets[0].ID = "bad id" }, false},
		{"duplicate id", func(c *Config) { c.Presets[1].ID = c.Presets[0].ID }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := base.Copy()
			tt.mod(&c)
			err := Validate(c)
			if tt.ok && err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
			if !tt.ok && err == nil {
				t.Fatal("Validate() = nil, want error")
			}
		})
	}
}

func TestNewPreset(t *testing.T) {
	a := NewPreset("  Focus  ", 1500)
	if a.Label != "Focus" || a.Seconds != 1500 || a.ID == "" {
		t.Fatalf("unexpected preset: %+v", a)
	}
	b := NewPreset("Other", 60)
	if a.ID == b.ID {
		t.Fatal("generated IDs should differ")
	}
}

func TestLoadMissingReturnsDefaults(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "config.json"))
	c, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(c.Presets) != 3 {
		t.Fatalf("expected defaults, got %+v", c)
	}
}

func TestLoadMigratesV1(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	v1 := `{
  "version": 1,
  "theme": "ember",
  "sound": false,
  "presets": [
    { "id": "p5", "label": "5 min", "seconds": 300 }
  ]
}`
	if err := os.WriteFile(path, []byte(v1), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewStore(path)
	c, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Version != Version || c.SoundName != SoundDigital || c.Volume != DefaultVolume {
		t.Fatalf("v1 was not migrated: %+v", c)
	}
	if c.Background != DefaultBackground {
		t.Fatalf("v1 background = %q, want %q", c.Background, DefaultBackground)
	}
	if c.ReadableText {
		t.Fatal("v1 migration should leave readable bands off")
	}
	if !c.MiniTimer {
		t.Fatal("v1 migration should enable the mini timer")
	}
	if c.Theme != ThemeRistretto || c.Sound || len(c.Presets) != 1 {
		t.Fatalf("migration lost settings: %+v", c)
	}
	if err := store.Save(c); err != nil {
		t.Fatalf("Save migrated: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), fmt.Sprintf(`"version": %d`, Version)) ||
		!strings.Contains(string(data), `"background": "aurora_veil"`) ||
		!strings.Contains(string(data), `"readable_text": false`) ||
		!strings.Contains(string(data), `"quick_countdown": "open_tui"`) ||
		!strings.Contains(string(data), `"reduce_motion": false`) ||
		!strings.Contains(string(data), `"completion_notifications": false`) ||
		!strings.Contains(string(data), `"mini_timer": true`) ||
		!strings.Contains(string(data), `"mini_timer_background": "solid"`) ||
		!strings.Contains(string(data), `"sound_name": "digital"`) {
		t.Fatalf("migrated file not written as v%d: %s", Version, data)
	}
}

func TestLoadMigratesV2(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	v2 := `{
  "version": 2,
  "theme": "mono",
  "sound": false,
  "sound_name": "marimba",
  "volume": 35,
  "presets": [
    { "id": "p5", "label": "5 min", "seconds": 300 }
  ]
}`
	if err := os.WriteFile(path, []byte(v2), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := NewStore(path).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Version != Version {
		t.Fatalf("version = %d, want %d", c.Version, Version)
	}
	if c.SoundName != SoundMarimba || c.Volume != 35 || c.Sound ||
		c.Theme != ThemeVantablack || len(c.Presets) != 1 ||
		c.Background != DefaultBackground {
		t.Fatalf("v2 migration lost settings: %+v", c)
	}
}

func TestLoadMigratesV3(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	v3 := `{
  "version": 3,
  "theme": "midnight",
  "sound": true,
  "sound_name": "deep",
  "volume": 55,
  "window_width": 140,
  "window_height": 45,
  "presets": []
}`
	if err := os.WriteFile(path, []byte(v3), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := NewStore(path).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Version != Version || c.Theme != ThemeCatppuccin {
		t.Fatalf("v3 migration lost settings: %+v", c)
	}
	if c.Background != DefaultBackground {
		t.Fatalf("v3 background = %q, want %q", c.Background, DefaultBackground)
	}
}

func TestLoadMigratesV4(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	v4 := `{
  "version": 4,
  "theme": "ember",
  "sound": true,
  "sound_name": "deep",
  "volume": 40,
  "window_width": 120,
  "window_height": 40,
  "window_position": { "x": 93, "y": 100 },
  "presets": [
    { "id": "p5", "label": "5 min", "seconds": 300 }
  ]
}`
	if err := os.WriteFile(path, []byte(v4), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := NewStore(path).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Version != Version || c.Theme != ThemeRistretto ||
		c.Background != DefaultBackground || c.SoundName != SoundDeep ||
		c.Volume != 40 || len(c.Presets) != 1 {
		t.Fatalf("v4 migration lost settings: %+v", c)
	}
	if c.ReadableText {
		t.Fatal("v4 migration should leave readable bands off")
	}
}

func TestLoadMigratesV5(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	v5 := `{
  "version": 5,
  "theme": "mono",
  "background": "none",
  "sound": true,
  "sound_name": "digital",
  "volume": 80,
  "presets": [
    { "id": "p5", "label": "5 min", "seconds": 300 }
  ]
}`
	if err := os.WriteFile(path, []byte(v5), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := NewStore(path).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Version != Version || c.Background != BackgroundAcrylic ||
		c.Theme != ThemeVantablack || len(c.Presets) != 1 {
		t.Fatalf("v5 migration lost settings: %+v", c)
	}
	if c.ReadableText {
		t.Fatal("v5 migration should leave readable bands off")
	}
	if !c.MiniTimer {
		t.Fatal("v5 migration should enable the mini timer")
	}
}

func TestLoadMigratesV6(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	v6 := `{
  "version": 6,
  "theme": "midnight",
  "background": "aurora",
  "readable_text": false,
  "sound": true,
  "sound_name": "digital",
  "volume": 80,
  "presets": []
}`
	if err := os.WriteFile(path, []byte(v6), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := NewStore(path).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Version != Version || c.ReadableText || !c.MiniTimer || c.Theme != ThemeCatppuccin {
		t.Fatalf("v6 migration mismatch: %+v", c)
	}
}

func TestLoadMigratesV11DropsWindowPlacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	v11 := `{
  "version": 11,
  "theme": "nord",
  "background": "stars",
  "readable_text": false,
  "quick_countdown": "background",
  "reduce_motion": true,
  "completion_notifications": true,
  "mini_timer": false,
  "sound": false,
  "sound_name": "chime",
  "volume": 40,
  "window_width": 140,
  "window_height": 45,
  "window_position": { "x": 93, "y": 100 },
  "presets": [
    { "id": "p5", "label": "5 min", "seconds": 300 }
  ]
}`
	if err := os.WriteFile(path, []byte(v11), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewStore(path)
	c, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Version != Version || c.Theme != ThemeNord || c.Background != BackgroundStars ||
		c.ReadableText || c.QuickCountdown != QuickCountdownBackground ||
		!c.ReduceMotion || !c.CompletionNotifications || c.MiniTimer ||
		c.Sound || c.SoundName != SoundChime || c.Volume != 40 || len(c.Presets) != 1 {
		t.Fatalf("v11 migration lost settings: %+v", c)
	}
	if err := store.Save(c); err != nil {
		t.Fatalf("Save migrated: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), fmt.Sprintf(`"version": %d`, Version)) || strings.Contains(string(data), `"window_`) {
		t.Fatalf("migrated file should drop legacy window fields: %s", data)
	}
}

func TestMigrateV16AddsVeilStyle(t *testing.T) {
	before := Default()
	before.Version, before.Background, before.AuroraVeilStyle = 16, BackgroundAuroraVeil, ""
	got, upgraded := Migrate(before)
	if !upgraded || got.Version != Version || got.Background != before.Background || got.AuroraVeilStyle != VeilFreeEnds {
		t.Fatalf("v16 migration did not add Free Ends and preserve the background: %+v", got)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	store := NewStore(path)
	c := Default()
	c.Theme = ThemeRistretto
	c.Background = BackgroundStars
	c.AuroraVeilStyle = VeilLowerEcho
	c.ReadableText = true
	c.MiniTimer = false
	c.MiniTimerPrimaryOnly = true
	c.MiniTimerFullscreen = true
	c.MiniTimerTheme = ThemeNord
	c.MiniTimerBackground = MiniTimerBackgroundAcrylic
	c.Sound = false
	c.SoundName = SoundMarimba
	c.Volume = 35
	c.Presets = append(c.Presets, NewPreset("Focus", 1500))
	if err := store.Save(c); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config not written: %v", err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.Theme != ThemeRistretto || got.Sound || len(got.Presets) != 4 ||
		got.Background != BackgroundStars || got.AuroraVeilStyle != VeilLowerEcho ||
		!got.ReadableText || got.MiniTimerSettings() != c.MiniTimerSettings() ||
		got.QuickCountdown != c.QuickCountdown || got.SoundName != SoundMarimba || got.Volume != 35 {
		t.Fatalf("round trip mismatch: %+v", got)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("temporary file left behind: %s", e.Name())
		}
	}
}

func TestMigrateV8PreservesMiniTimerOff(t *testing.T) {
	c := Default()
	c.Version = 8
	c.MiniTimer = false
	got, changed := Migrate(c)
	if !changed || got.Version != Version || got.MiniTimerSettings() != (MiniTimerSettings{Background: MiniTimerBackgroundSolid}) {
		t.Fatalf("v8 migration did not keep disabled with default options: %+v", got)
	}
}

func TestMigrateV12KeepsMiniTimerSettings(t *testing.T) {
	cfg := Default()
	cfg.Version = 12
	cfg.MiniTimerBackground = ""
	cfg.MiniTimerTheme = ThemeNord
	cfg.MiniTimer = false
	cfg.MiniTimerFullscreen = true
	cfg.MiniTimerPrimaryOnly = true
	got, changed := Migrate(cfg)
	cfg.Version = Version
	cfg.MiniTimerBackground = MiniTimerBackgroundSolid
	if !changed || got.Version != Version || got.MiniTimerSettings() != cfg.MiniTimerSettings() {
		t.Fatalf("v12 migration lost mini timer preferences: %+v", got)
	}
}

func TestMigrateV13MiniTimerBackground(t *testing.T) {
	tests := []struct{ before, after string }{
		{MiniTimerBackgroundSolid, MiniTimerBackgroundSolid},
		{MiniTimerBackgroundAcrylic, MiniTimerBackgroundAcrylic},
		{"tinted_acrylic", MiniTimerBackgroundAcrylic},
	}
	for _, tt := range tests {
		t.Run(tt.before, func(t *testing.T) {
			cfg := Default()
			cfg.Version = 13
			cfg.MiniTimerBackground = tt.before
			cfg.MiniTimerTheme = ThemeNord
			got, changed := Migrate(cfg)
			if !changed || got.Version != Version || got.MiniTimerBackground != tt.after || got.MiniTimerTheme != cfg.MiniTimerTheme {
				t.Fatalf("unexpected migration: %+v", got)
			}
			if err := Validate(got); err != nil {
				t.Fatalf("migrated config is invalid: %v", err)
			}
		})
	}
}

func TestLoadCorruptBacksUpAndFallsBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 11, 10, 30, 0, 0, time.UTC)
	store := NewStoreWithClock(path, func() time.Time { return now })
	c, err := store.Load()
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("Load error = %v, want ErrInvalid", err)
	}
	if len(c.Presets) != 3 {
		t.Fatalf("expected defaults, got %+v", c)
	}
	backup := filepath.Join(dir, "config.bad-20261111-103000.000.json")
	data, err := os.ReadFile(backup)
	if err != nil {
		t.Fatalf("backup missing: %v", err)
	}
	if string(data) != "{not json" {
		t.Fatalf("backup content = %q", data)
	}
	// A second corrupt load must not overwrite the first backup.
	if err := os.WriteFile(path, []byte("[]"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("second Load error = %v, want ErrInvalid", err)
	}
	backup2 := filepath.Join(dir, "config.bad-20261111-103000.000-1.json")
	if _, err := os.Stat(backup2); err != nil {
		t.Fatalf("second backup missing: %v", err)
	}
}

func TestLoadInvalidSchemaBacksUp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	bad := Default()
	bad.Version = 99
	data, _ := json.Marshal(bad)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewStore(path)
	if _, err := store.Load(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Load error = %v, want ErrInvalid", err)
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "config.bad-*.json"))
	if len(matches) != 1 {
		t.Fatalf("backups = %v, want 1", matches)
	}
}

func TestSaveRejectsInvalid(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "config.json"))
	c := Default()
	c.Theme = "nope"
	if err := store.Save(c); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Save error = %v, want ErrInvalid", err)
	}
	if _, err := os.Stat(store.Path()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid config must not be written: %v", err)
	}
}

func TestNormalizeTrimsLabels(t *testing.T) {
	c := Config{
		Version:    Version,
		Theme:      ThemeVantablack,
		Background: DefaultBackground,
		SoundName:  DefaultSound,
		Volume:     DefaultVolume,
		Presets:    []Preset{{ID: "p1", Label: "  hi  ", Seconds: 10}},
	}
	c = Normalize(c)
	if c.Presets[0].Label != "hi" {
		t.Fatalf("label = %q", c.Presets[0].Label)
	}
	if err := Validate(c); err != nil {
		t.Fatalf("normalized config invalid: %v", err)
	}
}

func TestNormalizeFillsMissingBackground(t *testing.T) {
	c := Default()
	c.Background = ""
	got := Normalize(c)
	if got.Background != DefaultBackground {
		t.Fatalf("background = %q, want %q", got.Background, DefaultBackground)
	}
	if err := Validate(got); err != nil {
		t.Fatalf("normalized config invalid: %v", err)
	}
}

func TestNormalizeFillsMissingQuickCountdown(t *testing.T) {
	c := Default()
	c.QuickCountdown = ""
	got := Normalize(c)
	if got.QuickCountdown != DefaultQuickCountdown {
		t.Fatalf("quick_countdown = %q, want %q", got.QuickCountdown, DefaultQuickCountdown)
	}
	if err := Validate(got); err != nil {
		t.Fatalf("normalized config invalid: %v", err)
	}
}

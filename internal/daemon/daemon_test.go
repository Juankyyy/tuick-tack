package daemon

import (
	"bytes"
	"encoding/binary"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"testing"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
	"tuick-tack/internal/ipc"
	"tuick-tack/internal/protocol"
)

func TestSameExecutable(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "tuick-tack.exe")
	if !sameExecutable(`"`+exe+`"`, exe) {
		t.Fatal("quoted path should match")
	}
	if !sameExecutable(exe, exe) {
		t.Fatal("plain path should match")
	}
	if sameExecutable(`"`+filepath.Join(dir, "other.exe")+`"`, exe) {
		t.Fatal("different path should not match")
	}
	if sameExecutable("", exe) {
		t.Fatal("empty value should not match")
	}
}

func TestIsDevelopmentPath(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{`C:\Users\A\AppData\Local\Temp\go-build123\b001\exe\tuick-tack.exe`, true},
		{`C:\Users\A\AppData\Local\go-build\fb\tuick-tack.exe`, true},
		{`C:\Apps\Tuick-Tack\tuick-tack.exe`, false},
	}
	for _, tt := range tests {
		if got := isDevelopmentPath(tt.path); got != tt.want {
			t.Errorf("isDevelopmentPath(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestSetWindowSizePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store := config.NewStore(path)
	cfg := config.Default()
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	d := &Daemon{
		logger: log.New(io.Discard, "", 0),
		store:  store,
		cfg:    cfg,
	}

	pos := &config.WindowPosition{X: 93, Y: 100}
	d.setWindowSize(nil, nil, 140, 45, pos)
	got := d.Config()
	if got.WindowWidth != 140 || got.WindowHeight != 45 {
		t.Fatalf("window size not set: %+v", got)
	}
	if got.WindowPosition == nil || got.WindowPosition.X != 93 || got.WindowPosition.Y != 100 {
		t.Fatalf("window position not set: %+v", got.WindowPosition)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.WindowWidth != 140 || loaded.WindowHeight != 45 {
		t.Fatalf("window size not persisted: %+v", loaded)
	}
	if loaded.WindowPosition == nil || loaded.WindowPosition.X != 93 || loaded.WindowPosition.Y != 100 {
		t.Fatalf("window position not persisted: %+v", loaded.WindowPosition)
	}

	// A size-only update keeps the stored position.
	d.setWindowSize(nil, nil, 150, 50, nil)
	if got := d.Config(); got.WindowWidth != 150 || got.WindowPosition == nil ||
		got.WindowPosition.X != 93 || got.WindowPosition.Y != 100 {
		t.Fatalf("size-only update changed the position: %+v", got)
	}

	// Out-of-range values are ignored instead of corrupting the config.
	d.setWindowSize(nil, nil, 0, 45, nil)
	d.setWindowSize(nil, nil, config.MaxWindowCols+1, 45, nil)
	d.setWindowSize(nil, nil, 150, 50, &config.WindowPosition{X: config.MinWindowPos - 1, Y: 100})
	if got := d.Config(); got.WindowWidth != 150 || got.WindowHeight != 50 ||
		got.WindowPosition == nil || got.WindowPosition.X != 93 {
		t.Fatalf("invalid values changed the config: %+v", got)
	}
}

func TestSetBackgroundPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store := config.NewStore(path)
	cfg := config.Default()
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	d := &Daemon{
		logger: log.New(io.Discard, "", 0),
		store:  store,
		cfg:    cfg,
		server: ipc.NewServer("", "test", nil, true),
	}

	d.setBackground(nil, config.BackgroundStars)
	got := d.Config()
	if got.Background != config.BackgroundStars {
		t.Fatalf("background = %q, want %q", got.Background, config.BackgroundStars)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Background != config.BackgroundStars {
		t.Fatalf("background not persisted: %+v", loaded)
	}

	// An invalid name is ignored instead of corrupting the config.
	d.setBackground(nil, "neon")
	if got := d.Config(); got.Background != config.BackgroundStars {
		t.Fatalf("invalid background changed the config: %+v", got)
	}
}

func TestSetThemePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store := config.NewStore(path)
	cfg := config.Default()
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	d := &Daemon{
		logger: log.New(io.Discard, "", 0),
		store:  store,
		cfg:    cfg,
		server: ipc.NewServer("", "test", nil, true),
	}

	d.setTheme(nil, config.ThemeDracula)
	if got := d.Config(); got.Theme != config.ThemeDracula {
		t.Fatalf("theme = %q, want %q", got.Theme, config.ThemeDracula)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Theme != config.ThemeDracula {
		t.Fatalf("theme not persisted: %+v", loaded)
	}

	// Retired and unknown IDs are ignored instead of corrupting the config.
	for _, name := range []string{"midnight", "neon"} {
		d.setTheme(nil, name)
		if got := d.Config(); got.Theme != config.ThemeDracula {
			t.Fatalf("invalid theme %q changed the config: %+v", name, got)
		}
	}
}

func TestSetReadableTextPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store := config.NewStore(path)
	cfg := config.Default()
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	d := &Daemon{
		logger: log.New(io.Discard, "", 0),
		store:  store,
		cfg:    cfg,
		server: ipc.NewServer("", "test", nil, true),
	}

	d.setReadableText(nil, false)
	if got := d.Config().ReadableText; got {
		t.Fatal("readable text did not turn off")
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.ReadableText {
		t.Fatalf("readable text not persisted: %+v", loaded)
	}

	// Setting the same value is a no-op, and true turns the bands back on.
	d.setReadableText(nil, false)
	d.setReadableText(nil, true)
	if got := d.Config().ReadableText; !got {
		t.Fatal("readable text did not turn back on")
	}
}

func TestSetMiniTimerPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store := config.NewStore(path)
	cfg := config.Default()
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	d := &Daemon{
		logger: log.New(io.Discard, "", 0),
		store:  store,
		cfg:    cfg,
		server: ipc.NewServer("", "test", nil, true),
	}

	if !d.MiniTimerEnabled() {
		t.Fatal("mini timer should start enabled")
	}
	fullscreen, primaryOnly, theme := true, true, config.ThemeNord
	d.setMiniTimer(nil, protocol.MiniTimerPatch{
		PrimaryOnly: &primaryOnly, AllowFullscreen: &fullscreen, Theme: &theme,
	})
	d.SetMiniTimer(false)
	if d.MiniTimerEnabled() {
		t.Fatal("mini timer did not turn off")
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if want := (config.MiniTimerSettings{PrimaryOnly: true, AllowFullscreen: true, Theme: theme}); loaded.MiniTimerSettings() != want {
		t.Fatalf("saved settings = %+v, want %+v", loaded.MiniTimerSettings(), want)
	}

	// The tray toggle flips the stored value back on.
	d.ToggleMiniTimer()
	if !d.MiniTimerEnabled() {
		t.Fatal("mini timer did not turn back on")
	}
	if got, err := store.Load(); err != nil || !got.MiniTimer {
		t.Fatalf("toggle not persisted: %+v, %v", got, err)
	}

	// The TUI's M key sends this additive command with no fields.
	d.Command(nil, protocol.ClientMessage{Type: protocol.TypeToggleMiniTimer})
	if d.MiniTimerEnabled() {
		t.Fatal("toggle_mini_timer did not turn the mini timer off")
	}
	follow := ""
	d.setMiniTimer(nil, protocol.MiniTimerPatch{Theme: &follow})
	if got := d.Config(); got.MiniTimer || !got.MiniTimerFullscreen ||
		!got.MiniTimerPrimaryOnly || got.MiniTimerTheme != "" || got.Theme != cfg.Theme {
		t.Fatalf("switching the widget theme changed other settings: %+v", got)
	}
	before := d.Config().MiniTimerSettings()
	for _, name := range []string{"", protocol.MiniTimerDisplayOption, protocol.MiniTimerFullscreenOption} {
		d.toggleMiniTimer(nil, name)
		d.toggleMiniTimer(nil, name)
	}
	if after := d.Config().MiniTimerSettings(); after != before {
		t.Fatalf("repeating a toggle before a client broadcast yielded %+v, want %+v", after, before)
	}
}

func TestQuitIsIdempotentAndUserInitiated(t *testing.T) {
	d := &Daemon{quitCh: make(chan struct{})}
	d.Quit()
	d.Quit()
	select {
	case <-d.quitCh:
	default:
		t.Fatal("Quit did not stop the loop")
	}
	if !d.userQuit.Load() {
		t.Fatal("Quit should mark the shutdown as user initiated")
	}
}

func TestSoundCatalogMatchesConfig(t *testing.T) {
	if len(soundAssets) != len(config.Sounds) {
		t.Fatalf("sound assets = %d, config sounds = %d", len(soundAssets), len(config.Sounds))
	}
	for _, name := range config.Sounds {
		data, ok := soundAssets[name]
		if !ok || len(data) < 1000 {
			t.Errorf("sound %q has no usable asset", name)
		}
	}
}

func TestNewSoundPlayerPreparesScaledCache(t *testing.T) {
	dir := t.TempDir()
	p, err := newSoundPlayer(dir)
	if err != nil {
		t.Fatalf("newSoundPlayer: %v", err)
	}
	if err := p.Prepare(config.SoundDigital, 80); err != nil {
		t.Fatalf("Prepare digital: %v", err)
	}
	if p.path == "" {
		t.Fatal("Prepare left an empty path")
	}
	if want := filepath.Join(dir, "sounds", "digital-80.wav"); p.path != want {
		t.Fatalf("path = %q, want %q", p.path, want)
	}
	data, err := os.ReadFile(p.path)
	if err != nil {
		t.Fatalf("read prepared sound: %v", err)
	}
	if len(data) < 1000 {
		t.Fatalf("prepared sound is suspiciously small: %d", len(data))
	}
	original, err := scaleWAV(soundAssets[config.SoundDigital], 80)
	if err != nil {
		t.Fatalf("scaleWAV: %v", err)
	}
	if !bytes.Equal(data, original) {
		t.Fatal("prepared cache does not match the scaled asset")
	}

	if err := p.Prepare(config.SoundMarimba, 50); err != nil {
		t.Fatalf("Prepare marimba: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "sounds"))
	if err != nil {
		t.Fatal(err)
	}
	wavs := 0
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".wav" {
			wavs++
		}
	}
	if wavs != 1 {
		t.Fatalf("stale sound files were not cleaned up: %d WAVs", wavs)
	}

	if err := p.Prepare(config.SoundDeep, 0); err != nil {
		t.Fatalf("Prepare volume 0: %v", err)
	}
	if p.path != "" {
		t.Fatalf("volume 0 should have no path, got %q", p.path)
	}
}

func TestStopSoundCommandStopsOnlyPreview(t *testing.T) {
	player, err := newSoundPlayer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	playing := false
	player.startPlayback = func(string) error {
		playing = true
		return nil
	}
	player.stopPlayback = func() {
		playing = false
	}
	d := &Daemon{sound: player, cfg: config.Default(), logger: log.New(io.Discard, "", 0)}
	startPreview := protocol.ClientMessage{Type: protocol.TypePreviewSound}
	closePanel := protocol.ClientMessage{Type: protocol.TypeStopSound}

	d.Command(nil, startPreview)
	if !playing {
		t.Fatal("preview did not start")
	}
	d.Command(nil, closePanel)
	if playing {
		t.Fatal("closing the sound panel did not stop the preview")
	}

	// A delayed close request can arrive after completion replaces a preview.
	d.Command(nil, startPreview)
	d.onFinish(engine.State{Status: engine.Finished})
	d.Command(nil, closePanel)
	if !playing {
		t.Fatal("a late close request stopped the completion alarm")
	}
	d.stopSound()
	if playing {
		t.Fatal("an explicit stop did not stop the completion alarm")
	}
}

func TestScaleWAV(t *testing.T) {
	original := testWAV([]int16{10000, -10000, 32767, -32768})

	full, err := scaleWAV(original, 100)
	if err != nil {
		t.Fatalf("scale 100: %v", err)
	}
	if !bytes.Equal(full, original) {
		t.Fatal("volume 100 must preserve the original bytes")
	}

	half, err := scaleWAV(original, 50)
	if err != nil {
		t.Fatalf("scale 50: %v", err)
	}
	got := wavSamples(half)
	want := []int16{5000, -5000, 16384, -16384}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sample %d = %d, want %d", i, got[i], want[i])
		}
	}

	zero, err := scaleWAV(original, 0)
	if err != nil {
		t.Fatalf("scale 0: %v", err)
	}
	for i, s := range wavSamples(zero) {
		if s != 0 {
			t.Fatalf("volume 0 sample %d = %d", i, s)
		}
	}

	if _, err := scaleWAV(original, 101); err == nil {
		t.Fatal("volume 101 should fail")
	}
	if _, err := scaleWAV([]byte("not a wav"), 50); err == nil {
		t.Fatal("non-WAV data should fail")
	}
	if _, err := scaleWAV(original[:20], 50); err == nil {
		t.Fatal("truncated WAV should fail")
	}
}

func TestScaleWAVAssets(t *testing.T) {
	for _, name := range config.Sounds {
		original := soundAssets[name]
		for _, volume := range []int{0, 5, 50, 80, 100} {
			scaled, err := scaleWAV(original, volume)
			if err != nil {
				t.Fatalf("scale %q at %d%%: %v", name, volume, err)
			}
			if len(scaled) != len(original) {
				t.Fatalf("scale %q at %d%% changed size: %d -> %d",
					name, volume, len(original), len(scaled))
			}
			if volume == 100 && !bytes.Equal(scaled, original) {
				t.Fatalf("scale %q at 100%% changed bytes", name)
			}
		}
	}
}

// TestSoundPackLoudnessNormalized pins the pack contract from the
// generator: every sound peaks under -1 dBFS and shares the same
// active-region RMS, so switching sounds does not change how loud the
// alert feels at a given volume.
func TestSoundPackLoudnessNormalized(t *testing.T) {
	for _, name := range config.Sounds {
		samples := wavSamples(soundAssets[name])
		peak := 0.0
		for _, s := range samples {
			if a := math.Abs(float64(s) / 32767); a > peak {
				peak = a
			}
		}
		if peak == 0 || peak > 0.891 {
			t.Errorf("sound %q peak = %.3f, want <= 0.89", name, peak)
		}
		thr := 0.08 * peak
		lo, hi := -1, -1
		for i, s := range samples {
			if math.Abs(float64(s)/32767) > thr {
				if lo < 0 {
					lo = i
				}
				hi = i
			}
		}
		if lo < 0 || hi <= lo {
			t.Errorf("sound %q has no active region", name)
			continue
		}
		sum := 0.0
		for _, s := range samples[lo : hi+1] {
			v := float64(s) / 32767
			sum += v * v
		}
		rms := math.Sqrt(sum / float64(hi-lo+1))
		if rms < 0.126 || rms > 0.154 {
			t.Errorf("sound %q active RMS = %.3f, want 0.14 +/-10%%", name, rms)
		}
	}
}

func testWAV(samples []int16) []byte {
	dataSize := len(samples) * 2
	buf := make([]byte, 44+dataSize)
	copy(buf[0:], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:], uint32(36+dataSize))
	copy(buf[8:], "WAVE")
	copy(buf[12:], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:], 16)
	binary.LittleEndian.PutUint16(buf[20:], 1)
	binary.LittleEndian.PutUint16(buf[22:], 1)
	binary.LittleEndian.PutUint32(buf[24:], 44100)
	binary.LittleEndian.PutUint32(buf[28:], 44100*2)
	binary.LittleEndian.PutUint16(buf[32:], 2)
	binary.LittleEndian.PutUint16(buf[34:], 16)
	copy(buf[36:], "data")
	binary.LittleEndian.PutUint32(buf[40:], uint32(dataSize))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(buf[44+i*2:], uint16(s))
	}
	return buf
}

func wavSamples(data []byte) []int16 {
	out := make([]int16, (len(data)-44)/2)
	for i := range out {
		out[i] = int16(binary.LittleEndian.Uint16(data[44+i*2:]))
	}
	return out
}

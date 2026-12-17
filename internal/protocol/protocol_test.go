package protocol

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
)

func TestClientRoundTrip(t *testing.T) {
	enabled := true
	volume := 35
	msgs := []ClientMessage{
		{Type: TypeHello, Protocol: Version},
		{Type: TypeStart, Seconds: 300, Label: "5 min", PresetID: "p5"},
		{Type: TypeAdjust, DeltaSeconds: 60},
		{Type: TypePresetAdd, Label: "Focus", Seconds: 1500},
		{Type: TypePresetUpdate, ID: "abc", Label: "Deep work", Seconds: 1500},
		{Type: TypePresetDelete, ID: "abc"},
		{Type: TypeSetTheme, Name: config.ThemeDracula},
		{Type: TypeSetBackground, Name: config.BackgroundStars},
		{Type: TypeSetReadableText, Enabled: &enabled},
		{Type: TypeSetSound, Enabled: &enabled},
		{Type: TypeSetSoundName, SoundName: config.SoundMarimba},
		{Type: TypeSetVolume, Volume: &volume},
		{Type: TypeSetWindowSize, Width: 140, Height: 45},
		{Type: TypeSetWindowSize, Width: 140, Height: 45,
			Position: &config.WindowPosition{X: -120, Y: 100}},
		{Type: TypePreviewSound},
		{Type: TypeStopSound},
		{Type: TypeCheckUpdate},
		{Type: TypeInstallUpdate, Force: true},
		{Type: TypeDownloadPortable},
		{Type: TypePause},
		{Type: TypeGetStats},
	}
	for _, want := range msgs {
		data, err := json.Marshal(want)
		if err != nil {
			t.Fatalf("marshal %+v: %v", want, err)
		}
		got, err := DecodeClient(data)
		if err != nil {
			t.Fatalf("DecodeClient(%s): %v", data, err)
		}
		if got.Type != want.Type || got.Seconds != want.Seconds ||
			got.Label != want.Label || got.ID != want.ID || got.Name != want.Name ||
			got.SoundName != want.SoundName || got.Width != want.Width ||
			got.Height != want.Height ||
			got.DeltaSeconds != want.DeltaSeconds || got.Force != want.Force {
			t.Fatalf("round trip %s -> %+v", data, got)
		}
		if want.Position == nil {
			if got.Position != nil {
				t.Fatalf("position appeared from nowhere: %+v", got)
			}
		} else if got.Position == nil || *got.Position != *want.Position {
			t.Fatalf("position did not round trip: %+v", got)
		}
		if want.Enabled != nil && (got.Enabled == nil || *got.Enabled != *want.Enabled) {
			t.Fatalf("enabled did not round trip: %+v", got)
		}
		if want.Volume != nil && (got.Volume == nil || *got.Volume != *want.Volume) {
			t.Fatalf("volume did not round trip: %+v", got)
		}
	}
}

func TestStateMessage(t *testing.T) {
	end := time.UnixMilli(1762839120000)
	st := engine.State{
		Status:    engine.Running,
		Duration:  5 * time.Minute,
		Remaining: 271500 * time.Millisecond,
		Label:     "5 min",
		PresetID:  "p5",
		FinishSeq: 3,
		EndAt:     end,
	}
	m := NewState(st)
	if m.Type != TypeState || m.Status != "running" || m.DurationMS != 300000 ||
		m.RemainingMS != 271500 || m.FinishSeq != 3 || m.EndAtUnixMS != 1762839120000 {
		t.Fatalf("unexpected state message: %+v", m)
	}
	data, _ := json.Marshal(m)
	back, err := DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer: %v", err)
	}
	sm, ok := back.(StateMessage)
	if !ok || sm != m {
		t.Fatalf("state did not round trip: %#v", back)
	}
}

func TestStateWithoutDeadline(t *testing.T) {
	m := NewState(engine.State{Status: engine.Paused, Duration: time.Minute, Remaining: time.Minute})
	if m.EndAtUnixMS != 0 {
		t.Fatalf("paused state should not carry an end time: %+v", m)
	}
}

func TestHelloAndConfigRoundTrip(t *testing.T) {
	c := config.Default()
	c.Theme = config.ThemeVantablack
	c.Background = config.BackgroundWaves
	c.ReadableText = false
	c.QuickCountdown = config.QuickCountdownBackground
	c.WindowWidth, c.WindowHeight = 140, 45
	c.WindowPosition = &config.WindowPosition{X: -120, Y: 100}
	upd := &UpdatePayload{Latest: "v0.2.0", URL: "https://github.com/Juankyyy/tuick-tack/releases/tag/v0.2.0", Notes: "## What's new\n\n- Faster\n"}
	hello := NewHello("dev", c, upd, true)
	data, _ := json.Marshal(hello)
	back, err := DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer: %v", err)
	}
	h, ok := back.(HelloMessage)
	if !ok || h.Protocol != Version || h.Config.Theme != config.ThemeVantablack ||
		h.Config.Background != config.BackgroundWaves ||
		h.Config.ReadableText == nil || *h.Config.ReadableText ||
		h.Config.QuickCountdown == nil || *h.Config.QuickCountdown != config.QuickCountdownBackground ||
		len(h.Config.Presets) != 3 || h.Config.SoundName != c.SoundName ||
		h.Config.Volume != c.Volume || h.Update == nil || h.Update.Latest != "v0.2.0" ||
		h.Update.URL != upd.URL || h.Update.Notes != upd.Notes {
		t.Fatalf("unexpected hello: %#v", back)
	}
	if h.Window == nil || h.Window.Width != 140 || h.Window.Height != 45 {
		t.Fatalf("window size did not round trip: %#v", h.Window)
	}
	if h.Window.Position == nil || *h.Window.Position != *c.WindowPosition {
		t.Fatalf("window position did not round trip: %#v", h.Window.Position)
	}

	cfg := NewConfig(c)
	data, _ = json.Marshal(cfg)
	back, err = DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer config: %v", err)
	}
	cm, ok := back.(ConfigMessage)
	if !ok || cm.Sound != c.Sound || len(cm.Presets) != 3 ||
		cm.Background != config.BackgroundWaves ||
		cm.SoundName != c.SoundName || cm.Volume != c.Volume {
		t.Fatalf("unexpected config: %#v", back)
	}
}

func TestConfigWithoutBackgroundDecodesEmpty(t *testing.T) {
	// An older daemon omits the field; the TUI treats it as "keep the local
	// background" instead of failing the handshake.
	data := []byte(`{"type":"config","presets":[],"theme":"catppuccin","sound":true,"sound_name":"digital","volume":80}`)
	back, err := DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer: %v", err)
	}
	cm, ok := back.(ConfigMessage)
	if !ok {
		t.Fatalf("decoded %#v, want ConfigMessage", back)
	}
	if cm.Background != "" {
		t.Fatalf("missing background decoded as %q, want empty", cm.Background)
	}
	if cm.ReadableText != nil {
		t.Fatalf("missing readable_text decoded as %v, want nil", *cm.ReadableText)
	}
	if cm.QuickCountdown != nil {
		t.Fatalf("missing quick_countdown decoded as %v, want nil", *cm.QuickCountdown)
	}
}

func TestStartQuickResultRoundTrip(t *testing.T) {
	data, _ := json.Marshal(NewStartQuickResult(config.QuickCountdownBackground))
	back, err := DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer: %v", err)
	}
	res, ok := back.(StartQuickResultMessage)
	if !ok || res.Type != TypeStartQuickResult || res.QuickCountdown != config.QuickCountdownBackground {
		t.Fatalf("unexpected quick start result: %#v", back)
	}
}

func TestHelloAlwaysAdvertisesWindowSupport(t *testing.T) {
	hello := NewHello("dev", config.Default(), nil, true)
	if hello.Window == nil || hello.Window.Width != 0 || hello.Window.Height != 0 {
		t.Fatalf("fresh hello should advertise an unset window: %#v", hello.Window)
	}
	if hello.Window.Position != nil {
		t.Fatalf("fresh hello should not carry a position: %#v", hello.Window.Position)
	}
	data, _ := json.Marshal(hello)
	if !strings.Contains(string(data), `"window"`) || strings.Contains(string(data), `"position"`) {
		t.Fatalf("window support must be visible without a phantom position: %s", data)
	}
}

func TestHelloOmitsWindowWhenUnsupported(t *testing.T) {
	c := config.Default()
	c.WindowWidth, c.WindowHeight = 140, 45
	c.WindowPosition = &config.WindowPosition{X: 10, Y: 20}
	hello := NewHello("dev", c, nil, false)
	if hello.Window != nil {
		t.Fatalf("unsupported hello must not advertise a window: %#v", hello.Window)
	}
	data, _ := json.Marshal(hello)
	if strings.Contains(string(data), `"window"`) {
		t.Fatalf("window must be omitted on the wire: %s", data)
	}
}

func TestUpdateRoundTrip(t *testing.T) {
	upd := UpdatePayload{Latest: "v0.2.0", URL: "https://github.com/Juankyyy/tuick-tack/releases/tag/v0.2.0", Notes: "## What's new\n- Faster\n"}
	data, _ := json.Marshal(NewUpdate(upd))
	back, err := DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer: %v", err)
	}
	um, ok := back.(UpdateMessage)
	if !ok || um.Type != TypeUpdate || um.Latest != upd.Latest || um.URL != upd.URL || um.Notes != upd.Notes {
		t.Fatalf("unexpected update: %#v", back)
	}

	// The handshake may omit the update entirely.
	hello := NewHello("dev", config.Default(), nil, true)
	if hello.Update != nil {
		t.Fatalf("nil update should stay nil: %+v", hello.Update)
	}
	if data, _ := json.Marshal(hello); strings.Contains(string(data), `"update"`) {
		t.Fatalf("nil update should be omitted: %s", data)
	}
}

func TestUpdateResultRoundTrip(t *testing.T) {
	res := NewUpdateResult(UpdateResultMessage{
		Current: "v0.1.2",
		Latest:  "v0.2.0",
		URL:     "https://github.com/Juankyyy/tuick-tack/releases/tag/v0.2.0",
		Notes:   "## What's new\n- Faster\n",
	})
	data, _ := json.Marshal(res)
	back, err := DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer: %v", err)
	}
	rm, ok := back.(UpdateResultMessage)
	if !ok || rm.Type != TypeUpdateResult || rm.Current != res.Current ||
		rm.Latest != res.Latest || rm.URL != res.URL || rm.Notes != res.Notes || rm.Error != "" {
		t.Fatalf("unexpected result: %#v", back)
	}

	failed := NewUpdateResult(UpdateResultMessage{Current: "v0.1.2", Error: "failed"})
	data, _ = json.Marshal(failed)
	back, err = DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer failure: %v", err)
	}
	rm, ok = back.(UpdateResultMessage)
	if !ok || rm.Error != "failed" || rm.Latest != "" {
		t.Fatalf("unexpected failure result: %#v", back)
	}
}

func TestErrorRoundTrip(t *testing.T) {
	e := NewError(CodeInvalidDuration, "nope")
	data, _ := json.Marshal(e)
	back, err := DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer: %v", err)
	}
	em, ok := back.(ErrorMessage)
	if !ok || em.Code != CodeInvalidDuration || em.Message != "nope" {
		t.Fatalf("unexpected error: %#v", back)
	}
}

func TestDaemonClosingRoundTrip(t *testing.T) {
	data, _ := json.Marshal(NewDaemonClosing())
	back, err := DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer: %v", err)
	}
	m, ok := back.(DaemonClosingMessage)
	if !ok || m.Type != TypeDaemonClosing || m.Reason != CloseReasonQuit {
		t.Fatalf("unexpected daemon closing message: %#v", back)
	}

	data, _ = json.Marshal(NewDaemonClosing(CloseReasonUpdate))
	back, err = DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer update: %v", err)
	}
	m, ok = back.(DaemonClosingMessage)
	if !ok || m.Reason != CloseReasonUpdate {
		t.Fatalf("unexpected update closing message: %#v", back)
	}
}

func TestUpdateProgressRoundTrip(t *testing.T) {
	msg := NewUpdateProgress(UpdateProgressMessage{
		Kind:     "portable",
		Phase:    "done",
		Received: 42,
		Total:    100,
		Path:     `C:\Users\A\Downloads\tuick-tack-v9.exe`,
	})
	data, _ := json.Marshal(msg)
	back, err := DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer: %v", err)
	}
	pm, ok := back.(UpdateProgressMessage)
	if !ok || pm.Type != TypeUpdateProgress || pm.Kind != msg.Kind ||
		pm.Phase != msg.Phase || pm.Received != 42 || pm.Total != 100 || pm.Path != msg.Path {
		t.Fatalf("unexpected progress: %#v", back)
	}
}

func TestUpdatePayloadCapabilities(t *testing.T) {
	payload := UpdatePayload{Latest: "v9", URL: "https://example.test", Setup: true, Portable: true, Notes: "notes"}
	data, _ := json.Marshal(payload)
	var back UpdatePayload
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if !back.Setup || !back.Portable || back.Notes != payload.Notes {
		t.Fatalf("payload = %+v", back)
	}
}

func TestDecodeServerUnknown(t *testing.T) {
	msg, err := DecodeServer([]byte(`{"type":"nope"}`))
	if err != nil {
		t.Fatalf("unknown types must decode to IgnoredMessage: %v", err)
	}
	if _, ok := msg.(IgnoredMessage); !ok {
		t.Fatalf("unknown type decoded to %#v", msg)
	}
	if _, err := DecodeServer([]byte(`{`)); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

func TestValidate(t *testing.T) {
	enabled := true
	disabled := false
	followTUI, badTheme := "", "neon"
	volume := 35
	volumeZero := 0
	volumeLow := -1
	volumeHigh := 101
	tests := []struct {
		name string
		msg  ClientMessage
		code string
	}{
		{"hello", ClientMessage{Type: TypeHello, Protocol: Version}, ""},
		{"bad protocol", ClientMessage{Type: TypeHello, Protocol: Version + 1}, CodeUnsupportedProtocol},
		{"start", ClientMessage{Type: TypeStart, Seconds: 300, Label: "5 min", PresetID: "p5"}, ""},
		{"start bad seconds", ClientMessage{Type: TypeStart, Seconds: 0, Label: "5 min"}, CodeInvalidDuration},
		{"start bad label", ClientMessage{Type: TypeStart, Seconds: 300, Label: " "}, CodeInvalidLabel},
		{"start bad preset", ClientMessage{Type: TypeStart, Seconds: 300, Label: "x", PresetID: "bad id"}, CodeInvalidCommand},
		{"start quick", ClientMessage{Type: TypeStartQuick, Seconds: 300, Label: "5 min"}, ""},
		{"start quick bad seconds", ClientMessage{Type: TypeStartQuick, Seconds: 0, Label: "5 min"}, CodeInvalidDuration},
		{"start quick bad label", ClientMessage{Type: TypeStartQuick, Seconds: 300, Label: " "}, CodeInvalidLabel},
		{"pause", ClientMessage{Type: TypePause}, ""},
		{"adjust", ClientMessage{Type: TypeAdjust, DeltaSeconds: -60}, ""},
		{"adjust zero", ClientMessage{Type: TypeAdjust}, CodeInvalidDuration},
		{"add", ClientMessage{Type: TypePresetAdd, Label: "Focus", Seconds: 1500}, ""},
		{"add bad label", ClientMessage{Type: TypePresetAdd, Label: "", Seconds: 1500}, CodeInvalidLabel},
		{"add bad duration", ClientMessage{Type: TypePresetAdd, Label: "Focus", Seconds: 86401}, CodeInvalidDuration},
		{"update", ClientMessage{Type: TypePresetUpdate, ID: "p5", Label: "Five", Seconds: 300}, ""},
		{"update missing id", ClientMessage{Type: TypePresetUpdate, Label: "Five", Seconds: 300}, CodeInvalidCommand},
		{"delete", ClientMessage{Type: TypePresetDelete, ID: "p5"}, ""},
		{"delete missing id", ClientMessage{Type: TypePresetDelete}, CodeInvalidCommand},
		{"restore", ClientMessage{Type: TypePresetsRestoreDefault}, ""},
		{"theme", ClientMessage{Type: TypeSetTheme, Name: config.ThemeDracula}, ""},
		{"bad theme", ClientMessage{Type: TypeSetTheme, Name: "neon"}, CodeInvalidTheme},
		{"background", ClientMessage{Type: TypeSetBackground, Name: config.BackgroundStars}, ""},
		{"bad background", ClientMessage{Type: TypeSetBackground, Name: "neon"}, CodeInvalidBackground},
		{"missing background", ClientMessage{Type: TypeSetBackground}, CodeInvalidBackground},
		{"readable text", ClientMessage{Type: TypeSetReadableText, Enabled: &disabled}, ""},
		{"readable text missing", ClientMessage{Type: TypeSetReadableText}, CodeInvalidCommand},
		{"toggle mini timer", ClientMessage{Type: TypeToggleMiniTimer}, ""},
		{"toggle mini timer display", ClientMessage{Type: TypeToggleMiniTimer, Name: MiniTimerDisplayOption}, ""},
		{"toggle mini timer fullscreen", ClientMessage{Type: TypeToggleMiniTimer, Name: MiniTimerFullscreenOption}, ""},
		{"mini timer off", ClientMessage{Type: TypeSetMiniTimer, MiniTimer: &MiniTimerPatch{Enabled: &disabled}}, ""},
		{"mini timer follow TUI", ClientMessage{Type: TypeSetMiniTimer, MiniTimer: &MiniTimerPatch{Theme: &followTUI}}, ""},
		{"mini timer bad theme", ClientMessage{Type: TypeSetMiniTimer, MiniTimer: &MiniTimerPatch{Theme: &badTheme}}, CodeInvalidTheme},
		{"mini timer empty patch", ClientMessage{Type: TypeSetMiniTimer, MiniTimer: &MiniTimerPatch{}}, CodeInvalidCommand},
		{"quick countdown", ClientMessage{Type: TypeSetQuickCountdown, Name: config.QuickCountdownBackground}, ""},
		{"quick countdown invalid", ClientMessage{Type: TypeSetQuickCountdown, Name: "tray"}, CodeInvalidCommand},
		{"quick countdown missing", ClientMessage{Type: TypeSetQuickCountdown}, CodeInvalidCommand},
		{"sound on", ClientMessage{Type: TypeSetSound, Enabled: &enabled}, ""},
		{"sound off", ClientMessage{Type: TypeSetSound, Enabled: &disabled}, ""},
		{"sound missing", ClientMessage{Type: TypeSetSound}, CodeInvalidCommand},
		{"sound name", ClientMessage{Type: TypeSetSoundName, SoundName: config.SoundDeep}, ""},
		{"bad sound name", ClientMessage{Type: TypeSetSoundName, SoundName: "airhorn"}, CodeInvalidSound},
		{"volume", ClientMessage{Type: TypeSetVolume, Volume: &volume}, ""},
		{"volume zero", ClientMessage{Type: TypeSetVolume, Volume: &volumeZero}, ""},
		{"volume low", ClientMessage{Type: TypeSetVolume, Volume: &volumeLow}, CodeInvalidVolume},
		{"volume high", ClientMessage{Type: TypeSetVolume, Volume: &volumeHigh}, CodeInvalidVolume},
		{"volume missing", ClientMessage{Type: TypeSetVolume}, CodeInvalidCommand},
		{"window size", ClientMessage{Type: TypeSetWindowSize, Width: 140, Height: 45}, ""},
		{"window size missing", ClientMessage{Type: TypeSetWindowSize}, CodeInvalidWindowSize},
		{"window size low", ClientMessage{Type: TypeSetWindowSize, Width: 0, Height: 45}, CodeInvalidWindowSize},
		{"window size high", ClientMessage{
			Type: TypeSetWindowSize, Width: config.MaxWindowCols + 1, Height: 45,
		}, CodeInvalidWindowSize},
		{"window position", ClientMessage{
			Type: TypeSetWindowSize, Width: 140, Height: 45,
			Position: &config.WindowPosition{X: 93, Y: 100},
		}, ""},
		{"window position low", ClientMessage{
			Type: TypeSetWindowSize, Width: 140, Height: 45,
			Position: &config.WindowPosition{X: config.MinWindowPos - 1, Y: 100},
		}, CodeInvalidWindowSize},
		{"window position high", ClientMessage{
			Type: TypeSetWindowSize, Width: 140, Height: 45,
			Position: &config.WindowPosition{X: 93, Y: config.MaxWindowPos + 1},
		}, CodeInvalidWindowSize},
		{"preview sound", ClientMessage{Type: TypePreviewSound}, ""},
		{"stop sound", ClientMessage{Type: TypeStopSound}, ""},
		{"check update", ClientMessage{Type: TypeCheckUpdate}, ""},
		{"install update", ClientMessage{Type: TypeInstallUpdate}, ""},
		{"download portable", ClientMessage{Type: TypeDownloadPortable}, ""},
		{"get state", ClientMessage{Type: TypeGetState}, ""},
		{"quit", ClientMessage{Type: TypeQuitDaemon}, ""},
		{"empty", ClientMessage{}, CodeInvalidMessage},
		{"unknown", ClientMessage{Type: "wat"}, CodeInvalidCommand},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.msg.Validate()
			if tt.code == "" {
				if err != nil {
					t.Fatalf("Validate() = %+v, want nil", err)
				}
				return
			}
			if err == nil || err.Code != tt.code || err.Type != TypeError {
				t.Fatalf("Validate() = %+v, want code %q", err, tt.code)
			}
		})
	}
}

func TestStatsRoundTrip(t *testing.T) {
	payload := StatsPayload{
		Daily:   []StatsDay{{Date: "2026-11-18", MS: 1500000, N: 2}},
		Hourly:  []StatsBucket{{MS: 600000, N: 1}},
		Weekday: []StatsBucket{{MS: 900000, N: 2}},
		Labels:  []StatsLabel{{Label: "Focus", MS: 1200000, N: 1, Completed: 1}},
		Records: StatsRecords{
			StreakDays: 4, BestStreakDays: 12, LongestMS: 3000000,
			LongestLabel: "Focus", BusiestWeekday: 1, BusiestHour: 14,
		},
		Recent: []StatsEvent{{
			StartedMS: 1762839120000, PlannedMS: 300000,
			ElapsedMS: 120000, Label: "5 min", Outcome: "stopped",
		}},
		Totals: StatsTotals{
			All: StatsRange{Sessions: 9, Completed: 7, Stopped: 1, Replaced: 1, MS: 9300000},
			D7:  StatsRange{Sessions: 2, Completed: 1, MS: 1500000},
		},
		Retained: 9,
	}
	m := NewStats(payload)
	if m.Type != TypeStats {
		t.Fatalf("type = %q, want %q", m.Type, TypeStats)
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeServer(data)
	if err != nil {
		t.Fatalf("DecodeServer: %v", err)
	}
	back, ok := decoded.(StatsMessage)
	if !ok {
		t.Fatalf("decoded %T, want StatsMessage", decoded)
	}
	if back.Stats.Retained != 9 || len(back.Stats.Daily) != 1 ||
		back.Stats.Records.BusiestHour != 14 || back.Stats.Recent[0].Outcome != "stopped" {
		t.Fatalf("round trip lost data: %+v", back.Stats)
	}
	if err := (ClientMessage{Type: TypeGetStats}).Validate(); err != nil {
		t.Fatalf("get_stats rejected: %+v", err)
	}
}

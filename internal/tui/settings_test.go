package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"tuick-tack/internal/config"
	"tuick-tack/internal/ipc"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/tui/copy"
)

func TestSettingsPanelLayout(t *testing.T) {
	for _, size := range [][2]int{{48, 22}, {80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		press(m, ',', ",")
		if m.modal != modalSettings {
			t.Fatalf("%dx%d: comma did not open Settings", size[0], size[1])
		}
		frame := assertFrame(t, m, size[0], size[1])
		for _, key := range []copy.Key{
			copy.SettingsTitle, copy.SettingsQuickCountdown, copy.SettingsOpenTUI,
			copy.SettingsOpenTUINote, copy.SettingsHint,
		} {
			if !strings.Contains(frame, copy.T(key)) {
				t.Errorf("settings at %dx%d missing %q", size[0], size[1], copy.T(key))
			}
		}

		cfg := config.Default()
		cfg.QuickCountdown = config.QuickCountdownBackground
		m.applyConfig(protocol.NewConfig(cfg))
		frame = assertFrame(t, m, size[0], size[1])
		if m.modal != modalSettings {
			t.Fatal("config broadcast closed the settings panel")
		}
		for _, key := range []copy.Key{copy.SettingsBackground, copy.SettingsBackgroundNote} {
			if !strings.Contains(frame, copy.T(key)) {
				t.Errorf("settings at %dx%d missing %q", size[0], size[1], copy.T(key))
			}
		}
		press(m, tea.KeyEscape, "")
		if m.modal != modalNone {
			t.Fatalf("%dx%d: Esc did not close Settings", size[0], size[1])
		}
	}
}

func TestSettingsToggleSendsQuickCountdownMode(t *testing.T) {
	pipe := testEndpoint(t)
	backend := &quitBackend{cmds: make(chan protocol.ClientMessage, 4)}
	server := ipc.NewServer(pipe, "test", backend, true)
	if err := server.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	defer server.Close()
	client, _, err := ipc.Dial(pipe)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer client.Close()

	m, _ := testModel(80, 24)
	m.client = client
	m.connected = true
	press(m, ',', ",")
	cmd := press(m, tea.KeyEnter, "")
	if cmd == nil {
		t.Fatal("Enter did not send the setting")
	}
	if sent, ok := cmd().(sentMsg); !ok || sent.err != nil {
		t.Fatalf("send result = %#v", cmd())
	}
	select {
	case got := <-backend.cmds:
		if got.Type != protocol.TypeSetQuickCountdown || got.Name != config.QuickCountdownBackground {
			t.Fatalf("daemon got %+v, want background setting", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("daemon did not receive set_quick_countdown")
	}

	// The daemon broadcast is the source of truth for the displayed value.
	cfg := config.Default()
	cfg.QuickCountdown = config.QuickCountdownBackground
	m.applyConfig(protocol.NewConfig(cfg))
	frame := assertFrame(t, m, 80, 24)
	if !strings.Contains(frame, copy.T(copy.SettingsBackground)) {
		t.Fatalf("panel did not refresh to background:\n%s", frame)
	}

	cmd = press(m, tea.KeyLeft, "")
	if cmd == nil {
		t.Fatal("Left did not toggle the setting")
	}
	_ = cmd()
	select {
	case got := <-backend.cmds:
		if got.Type != protocol.TypeSetQuickCountdown || got.Name != config.QuickCountdownOpenTUI {
			t.Fatalf("daemon got %+v, want open_tui setting", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("daemon did not receive the toggled setting")
	}

	// Clicking the row uses the same handler.
	click := m.performHit(hitbox{action: hitSettingsRow})
	if click == nil {
		t.Fatal("clicking the row did not toggle the setting")
	}
	_ = click()
	select {
	case got := <-backend.cmds:
		if got.Type != protocol.TypeSetQuickCountdown {
			t.Fatalf("click sent %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("click did not send set_quick_countdown")
	}
}

func TestSettingsUnsupportedByOldDaemon(t *testing.T) {
	m, _ := testModel(80, 24)
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.ConfigPayload{
		Theme: config.ThemeCatppuccin, Background: config.BackgroundAurora,
		Sound: true, SoundName: config.DefaultSound, Volume: config.DefaultVolume,
	}})
	if m.quickCountdownSupported {
		t.Fatal("old daemon must not advertise quick countdown settings")
	}
	press(m, ',', ",")
	if m.modal != modalNone || m.toast != copy.T(copy.SettingsUnsupported) {
		t.Fatalf("old daemon modal=%v toast=%q, want unsupported", m.modal, m.toast)
	}

	// A reconnect to an old daemon closes an already open panel.
	m.applyConfig(protocol.NewConfig(config.Default()))
	press(m, ',', ",")
	if m.modal != modalSettings {
		t.Fatal("cannot reopen settings with a supporting daemon")
	}
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.ConfigPayload{
		Theme: config.ThemeCatppuccin, Background: config.BackgroundAurora,
		Sound: true, SoundName: config.DefaultSound, Volume: config.DefaultVolume,
	}})
	if m.modal != modalNone {
		t.Fatal("old daemon config should close Settings")
	}
}

func TestSettingsIgnoredOfflineAndCompact(t *testing.T) {
	m, _ := testModel(80, 24)
	m.connected = false
	press(m, ',', ",")
	if m.modal != modalNone || m.toast != copy.T(copy.ErrorOffline) {
		t.Fatalf("offline comma modal=%v toast=%q", m.modal, m.toast)
	}
	m.connected = true
	m.width, m.height = 40, 20
	press(m, ',', ",")
	if m.modal != modalNone {
		t.Fatal("compact view should ignore comma")
	}
}

func TestHelpShowsSettingsHint(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		press(m, '?', "?")
		frame := assertFrame(t, m, size[0], size[1])
		key, desc := splitHelpKey(copy.T(copy.HelpSettings))
		if !strings.Contains(frame, key) || !strings.Contains(frame, desc) {
			t.Errorf("help at %dx%d is missing %q", size[0], size[1], copy.T(copy.HelpSettings))
		}
	}
	m, _ := testModel(48, 22)
	press(m, '?', "?")
	frame := assertFrame(t, m, 48, 22)
	if !strings.Contains(frame, copy.T(copy.HelpNarrowSettings)) {
		t.Errorf("narrow help is missing %q:\n%s", copy.T(copy.HelpNarrowSettings), frame)
	}
}

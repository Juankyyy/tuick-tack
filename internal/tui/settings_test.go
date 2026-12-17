package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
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
			copy.SettingsTitle, copy.SettingsGeneral, copy.SettingsQuickCountdown, copy.SettingsOpenTUI,
			copy.SettingsOpenTUINote, copy.SettingsAppearance, copy.SettingsTheme, copy.SettingsBackdrop,
			copy.SettingsReadable, copy.SoundTitle, copy.SettingsHint,
		} {
			if !strings.Contains(frame, copy.T(key)) {
				t.Errorf("settings at %dx%d missing %q", size[0], size[1], copy.T(key))
			}
		}
		if strings.Contains(frame, copy.T(copy.MiniTimerTitle)) != platformMiniTimer {
			t.Errorf("%dx%d: Mini timer row does not match platform", size[0], size[1])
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
	frame := assertFrame(t, m, 80, 24)
	if m.modal != modalSettings || !strings.Contains(frame, copy.T(copy.SettingsUnsupported)) {
		t.Fatalf("old daemon should only disable its unsupported rows:\n%s", frame)
	}
	if cmd := press(m, tea.KeyEnter, ""); cmd != nil {
		t.Fatal("unsupported setting sent a command")
	}
	m.applyConfig(protocol.NewConfig(config.Default()))
	if !strings.Contains(assertFrame(t, m, 80, 24), copy.T(copy.SettingsOpenTUI)) {
		t.Fatal("connecting to a supporting daemon did not enable Quick countdown")
	}
	if platformMiniTimer {
		clickSettingsHit(t, m, hitSettingsRow, int(settingMiniTimer))
		if m.modal != modalMiniTimer {
			t.Fatal("could not open Mini timer from Settings")
		}
	}
	m.applyConfig(protocol.ConfigMessage{ConfigPayload: protocol.ConfigPayload{
		Theme: config.ThemeCatppuccin, Background: config.BackgroundAurora,
		Sound: true, SoundName: config.DefaultSound, Volume: config.DefaultVolume,
	}})
	if m.modal != modalSettings {
		t.Fatal("old daemon should keep the Settings hub open")
	}
	if platformMiniTimer && m.settingsCursor != settingMiniTimer {
		t.Fatal("losing Mini timer support should return to its row")
	}
}

func TestSettingsOfflineAndCompact(t *testing.T) {
	m, _ := testModel(80, 24)
	m.connected = false
	press(m, ',', ",")
	if m.modal != modalSettings || m.settingUnavailable(settingQuickCountdown) != copy.ErrorOffline {
		t.Fatal("offline Settings should open and disable Quick countdown")
	}
	press(m, tea.KeyEscape, "")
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
		clickSettingsHit(t, m, hitOpenSettings, 0)
		if m.modal != modalSettings {
			t.Fatal("clicking Settings in Help did not open it")
		}
	}
	m, _ := testModel(48, 22)
	press(m, '?', "?")
	frame := assertFrame(t, m, 48, 22)
	if !strings.Contains(frame, copy.T(copy.HelpSettings)) {
		t.Errorf("narrow help is missing %q:\n%s", copy.T(copy.HelpSettings), frame)
	}
	clickSettingsHit(t, m, hitOpenSettings, 0)
	if m.modal != modalSettings {
		t.Fatal("clicking Settings in narrow Help did not open it")
	}
}

func TestSettingsReachableFromEveryStage(t *testing.T) {
	for _, size := range [][2]int{{48, 22}, {80, 24}, {120, 40}} {
		for _, status := range []engine.Status{engine.Idle, engine.Running, engine.Paused, engine.Finished} {
			m, _ := testModel(size[0], size[1])
			m.applyState(protocol.StateMessage{Status: string(status), DurationMS: 60000})
			frame := assertFrame(t, m, size[0], size[1])
			if !strings.Contains(frame, copy.T(copy.HelpSettings)) {
				t.Fatalf("%dx%d %s: missing Settings hint", size[0], size[1], status)
			}
			clickSettingsHit(t, m, hitOpenSettings, 0)
			if m.modal != modalSettings || m.status() != status {
				t.Fatalf("%dx%d %s: the Settings link did not open over the stage", size[0], size[1], status)
			}
		}
	}
}

func TestSettingsNavigationAndPreviews(t *testing.T) {
	m, _ := testModel(48, 22)
	press(m, ',', ",")
	press(m, tea.KeyDown, "")
	if platformMiniTimer {
		press(m, tea.KeyDown, "")
	}
	press(m, tea.KeyEnter, "")
	if m.modal != modalTheme {
		t.Fatal("Enter did not open the selected Theme picker")
	}
	original := m.pal.Name
	press(m, tea.KeyDown, "")
	if m.pal.Name == original || m.cfg.Theme != config.DefaultTheme {
		t.Fatal("moving the theme cursor should preview without applying")
	}
	press(m, tea.KeyEscape, "")
	if m.modal != modalSettings || m.settingsCursor != settingTheme || m.pal.Name != original {
		t.Fatal("cancelling the theme preview should restore Settings and its focus")
	}

	press(m, tea.KeyDown, "")
	press(m, tea.KeyLeft, "")
	if m.cfg.Background != config.BackgroundNone || !m.noneBackground() {
		t.Fatal("Left should wrap from Aurora to None")
	}
	before := m.cfg.ReadableText
	clickSettingsHit(t, m, hitSettingsRow, int(settingReadable))
	if m.cfg.ReadableText == before || m.settingsCursor != settingReadable {
		t.Fatal("clicking Readable bands should change it and focus its row")
	}

	clickSettingsHit(t, m, hitSettingsRow, int(settingSound))
	if m.modal != modalSound {
		t.Fatal("click did not open Sound")
	}
	clickSettingsHit(t, m, hitSoundClose, 0)
	if m.modal != modalSettings || m.settingsCursor != settingSound {
		t.Fatal("Sound Back should restore Settings and its focus")
	}

	if platformMiniTimer {
		clickSettingsHit(t, m, hitSettingsRow, int(settingMiniTimer))
		if m.modal != modalMiniTimer {
			t.Fatal("click did not open Mini timer")
		}
		clickSettingsHit(t, m, hitMiniTimerThemeStep, 1)
		if !m.miniTimerPreview || m.miniTimerThemeName() != config.Themes[0] || m.cfg.MiniTimerTheme != "" {
			t.Fatal("the theme arrow should preview without applying")
		}
		clickSettingsHit(t, m, hitClose, 0)
		if m.modal != modalSettings || m.settingsCursor != settingMiniTimer || m.miniTimerPreview {
			t.Fatal("Mini timer Back should clear the preview and restore Settings focus")
		}
	}
}

func TestFinishInterruptsSettingsPreview(t *testing.T) {
	m, _ := testModel(80, 24)
	applyRunning(m)
	press(m, ',', ",")
	clickSettingsHit(t, m, hitSettingsRow, int(settingTheme))
	press(m, tea.KeyDown, "")
	original := m.cfg.Theme
	if m.pal.Name == original {
		t.Fatal("expected an active theme preview before finishing")
	}
	finish := protocol.StateMessage{Status: string(engine.Finished), DurationMS: 60000, FinishSeq: 1}
	m.applyState(finish)
	if m.modal != modalNone || !m.celebrating || m.pal.Name != original || m.settingsChild {
		t.Fatal("finish should reveal the celebration and cancel the active preview")
	}
	press(m, ',', ",")
	m.applyState(finish)
	if m.modal != modalSettings {
		t.Fatal("a duplicate finished snapshot should not close Settings")
	}
}

func TestSettingsAdditionalPreferencesLayout(t *testing.T) {
	m, _ := testModel(48, 22)
	m.noteHelloWindow(&protocol.WindowSizePayload{CanReset: true})
	enabled := true
	m.startup = &enabled
	press(m, ',', ",")
	frame := assertFrame(t, m, 48, 22)
	if !strings.Contains(frame, copy.T(copy.SettingsReduceMotion)) {
		t.Fatal("missing Reduce motion")
	}
	if !platformMiniTimer {
		return
	}
	for _, key := range []copy.Key{copy.TrayStartup, copy.SettingsCompletionNotifications, copy.SettingsAdvanced} {
		if !strings.Contains(frame, copy.T(key)) {
			t.Errorf("missing Windows setting %q", copy.T(key))
		}
	}
	clickSettingsHit(t, m, hitSettingsRow, int(settingAdvanced))
	if m.modal != modalSettingsAdvanced || !strings.Contains(assertFrame(t, m, 48, 22), copy.T(copy.SettingsWindowReset)) {
		t.Fatal("window reset is not reachable through Advanced")
	}
	press(m, tea.KeyEscape, "")
	if m.modal != modalSettings || m.settingsCursor != settingAdvanced {
		t.Fatal("Advanced did not return to its Settings row")
	}
}

func TestReduceMotionKeepsFinishWithoutConfetti(t *testing.T) {
	m, clock := testModel(80, 24)
	cfg := config.Default()
	cfg.ReduceMotion = true
	m.applyConfig(protocol.NewConfig(cfg))
	m.applyState(protocol.StateMessage{Status: string(engine.Finished), FinishSeq: 1, DurationMS: 1000})
	if m.confetti != nil || !m.finishAutoArmed {
		t.Fatal("Reduce motion should suppress confetti but retain the finished screen")
	}
	clock.Advance(finishAutoClose)
	m.handleTick()
	if m.finishAutoArmed || m.celebrating || m.backdropTime != 0 || m.animTime != 0 {
		t.Fatal("animations should stay still while the finished screen auto-closes")
	}
}

func clickSettingsHit(t *testing.T, m *Model, action hitAction, index int) {
	t.Helper()
	m.View()
	for _, hit := range m.hits {
		if hit.action == action && hit.index == index {
			m.Update(tea.MouseClickMsg{X: hit.x, Y: hit.y, Button: tea.MouseLeft})
			return
		}
	}
	t.Fatalf("missing clickable target %v (%d)", action, index)
}

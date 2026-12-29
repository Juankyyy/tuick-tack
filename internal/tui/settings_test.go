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
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/copy"
)

func TestSettingsPanelLayout(t *testing.T) {
	for _, size := range [][2]int{{48, 22}, {80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		press(m, ',', ",")
		if m.modal != modalNone {
			t.Fatalf("%dx%d: comma still opens Settings", size[0], size[1])
		}
		press(m, 'c', "c")
		if m.modal != modalSettings {
			t.Fatalf("%dx%d: c did not open Settings", size[0], size[1])
		}
		frame := assertFrame(t, m, size[0], size[1])
		for _, key := range []copy.Key{
			copy.SettingsTitle, copy.SettingsGeneral, copy.SettingsQuickCountdown, copy.SettingsOpenTUI,
			copy.SettingsOpenTUINote, copy.SettingsAppearance, copy.SettingsTheme, copy.SettingsBackdrop,
			copy.SettingsAdvanced, copy.SoundTitle, copy.SettingsChangeHint,
		} {
			if !strings.Contains(frame, copy.T(key)) {
				t.Errorf("settings at %dx%d missing %q", size[0], size[1], copy.T(key))
			}
		}
		for _, key := range []copy.Key{copy.SettingsReadable, copy.SettingsReduceMotion} {
			if strings.Contains(frame, copy.T(key)) {
				t.Errorf("settings at %dx%d should keep %q inside Advanced", size[0], size[1], copy.T(key))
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

func TestSettingsFooterTracksSelectedRow(t *testing.T) {
	m, _ := testModel(48, 22)
	press(m, 'c', "c")
	r := m.modalRect(rect{w: 48, h: 22}, 72, 24)
	for _, tc := range []struct {
		row        setting
		background string
		note       copy.Key
		hint       copy.Key
	}{
		{settingTheme, config.BackgroundAcrylic, copy.SettingsThemeNote, copy.SettingsOpenHint},
		{settingBackground, config.BackgroundAuroraVeil, copy.VeilStyleSettingsNote, copy.SettingsStyleHint},
		{settingBackground, config.BackgroundAcrylic, copy.SettingsBackdropNote, copy.SettingsChangeHint},
		{settingCompletionNotifications, config.BackgroundAcrylic, copy.SettingsCompletionNote, copy.SettingsToggleHint},
		{settingStartup, config.BackgroundAcrylic, copy.SettingsUnsupported, ""},
	} {
		if !settingOnPlatform(tc.row) {
			continue
		}
		m.settingsCursor = tc.row
		m.cfg.Background = tc.background
		frame := strings.Split(assertFrame(t, m, 48, 22), "\n")
		hintY := r.y + r.h - 2
		if tc.hint == copy.SettingsStyleHint {
			hintY--
		}
		note := strings.TrimSpace(string([]rune(frame[hintY-1])[r.x+2 : r.x+r.w-2]))
		hint := strings.TrimSpace(string([]rune(frame[hintY])[r.x+2 : r.x+r.w-2]))
		hint = strings.TrimSpace(strings.TrimSuffix(hint, copy.T(copy.SettingsCloseHint)))
		wantHint := copy.T(copy.SettingsMoveHint)
		if tc.hint != "" {
			wantHint += "  " + copy.T(tc.hint)
		}
		if note != copy.T(tc.note) || hint != wantHint {
			t.Errorf("%s (%s): footer = %q / %q, want %q / %q",
				copy.T(settingsRows[tc.row].label), tc.background, note, hint, copy.T(tc.note), wantHint)
		}
	}
}

func TestSettingsFooterReflowsWhenResized(t *testing.T) {
	m, _ := testModel(48, 22)
	press(m, 'c', "c")
	m.settingsCursor = settingBackground
	m.cfg.Background = config.BackgroundAuroraVeil
	for _, size := range [][2]int{{48, 22}, {80, 24}, {48, 22}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		frame := strings.Split(assertFrame(t, m, size[0], size[1]), "\n")
		closeY := -1
		for _, hit := range m.hits {
			if hit.action == hitClose {
				closeY = hit.y
				if got := string([]rune(frame[hit.y])[hit.x : hit.x+hit.w]); got != copy.T(copy.SettingsCloseHint) {
					t.Errorf("%dx%d: close hit covers %q", size[0], size[1], got)
				}
			}
		}
		if closeY < 1 {
			t.Fatalf("%dx%d: missing clickable close control", size[0], size[1])
		}
		hintY := closeY
		if size[0] == 48 {
			hintY--
		}
		if !strings.Contains(frame[hintY], copy.T(copy.SettingsStyleHint)) {
			t.Errorf("%dx%d: Aurora Veil shortcuts missing from row %d", size[0], size[1], hintY)
		}
	}
	clickSettingsHit(t, m, hitClose, 0)
	if m.modal != modalNone {
		t.Fatal("clicking [Esc] Close did not close Settings")
	}
}

func TestSettingsToggleSendsQuickCountdownMode(t *testing.T) {
	pipe := testEndpoint(t)
	backend := &quitBackend{cmds: make(chan protocol.ClientMessage, 4)}
	server := ipc.NewServer(pipe, "test", backend)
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
	press(m, 'c', "c")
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

func TestSettingsAuroraVeilStylePreviewAndApply(t *testing.T) {
	pipe := testEndpoint(t)
	backend := &quitBackend{cmds: make(chan protocol.ClientMessage, 4)}
	server := ipc.NewServer(pipe, "test", backend)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	client, _, err := ipc.Dial(pipe)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	m, _ := testModel(48, 22)
	m.client = client
	cfg := config.Default()
	cfg.Background = config.BackgroundAuroraVeil
	m.applyConfig(protocol.NewConfig(cfg))
	press(m, 'c', "c")
	clickSettingsHit(t, m, hitSettingsRow, int(settingBackground))
	if m.modal != modalVeilStyle || m.visibleVeilStyle() != config.VeilFreeEnds {
		t.Fatal("clicking Aurora Veil should preview the saved style")
	}
	assertFrame(t, m, 48, 22)
	clickSettingsHit(t, m, hitVeilStyleStep, 1)
	if m.visibleVeilStyle() != config.VeilLowerEcho || m.cfg.AuroraVeilStyle != config.VeilFreeEnds {
		t.Fatal("the style arrow should preview without saving")
	}
	press(m, tea.KeyEscape, "")
	if m.modal != modalSettings || m.settingsCursor != settingBackground || m.visibleVeilStyle() != config.VeilFreeEnds {
		t.Fatal("cancel should restore the saved style and focus the Background row")
	}
	press(m, tea.KeyEnter, "")
	press(m, tea.KeyLeft, "")
	if frame := assertFrame(t, m, 48, 22); !strings.Contains(frame, copy.T(copy.VeilClassic)) {
		t.Fatal("Left from Free Ends should display Classic")
	}
	cmd := press(m, tea.KeyEnter, "")
	if cmd == nil || m.modal != modalSettings {
		t.Fatal("Enter should apply the style and return to Settings")
	}
	if sent, ok := cmd().(sentMsg); !ok || sent.err != nil {
		t.Fatalf("send result = %#v", sent)
	}
	select {
	case got := <-backend.cmds:
		if got.Type != protocol.TypeSetAuroraVeilStyle || got.Name != config.VeilClassic {
			t.Fatalf("unexpected style command: %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("daemon did not receive the veil style")
	}
	cfg.AuroraVeilStyle = config.VeilClassic
	m.applyConfig(protocol.NewConfig(cfg))
	press(m, tea.KeyEnter, "")
	if m.visibleVeilStyle() != config.VeilClassic {
		t.Fatal("reopening the picker should show the saved style")
	}
	press(m, tea.KeyEscape, "")
	assertFrame(t, m, 48, 22)
	clickSettingsHit(t, m, hitBackgroundStep, 1)
	if m.cfg.Background != config.BackgroundStars || m.cfg.AuroraVeilStyle != config.VeilClassic {
		t.Fatal("the Background arrow should cycle without changing the saved style")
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
	press(m, 'c', "c")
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

func TestOlderDaemonSkipsAuroraVeilInBackgroundCycle(t *testing.T) {
	m, _ := testModel(80, 24)
	cfg := protocol.NewConfig(config.Default())
	cfg.AuroraVeilStyle = nil
	m.applyConfig(cfg)
	press(m, 'b', "b")
	if m.cfg.Background != config.BackgroundStars {
		t.Fatal("b should skip Aurora Veil when the daemon cannot persist it")
	}
	press(m, 'c', "c")
	m.settingsCursor = settingBackground
	press(m, tea.KeyLeft, "")
	if m.cfg.Background != config.BackgroundAcrylic {
		t.Fatal("Settings should skip Aurora Veil when cycling backward too")
	}
}

func TestSettingsOfflineAndCompact(t *testing.T) {
	m, _ := testModel(80, 24)
	m.connected = false
	press(m, 'c', "c")
	if m.modal != modalSettings || m.settingUnavailable(settingQuickCountdown) != copy.ErrorOffline {
		t.Fatal("offline Settings should open and disable Quick countdown")
	}
	press(m, tea.KeyEscape, "")
	m.connected = true
	m.width, m.height = 40, 20
	press(m, 'c', "c")
	if m.modal != modalNone {
		t.Fatal("compact view should ignore c")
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
	press(m, 'c', "c")
	if m.modal != modalNone {
		t.Fatal("c did not close Settings")
	}
	press(m, '?', "?")
	press(m, 'c', "c")
	if m.modal != modalSettings {
		t.Fatal("c did not open Settings from Help")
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
			press(m, 'c', "c")
			if m.modal != modalNone {
				t.Fatalf("%dx%d %s: c did not close Settings", size[0], size[1], status)
			}
			press(m, 'c', "c")
			if m.modal != modalSettings || m.status() != status {
				t.Fatalf("%dx%d %s: c did not open Settings over the stage", size[0], size[1], status)
			}
		}
	}
}

func TestBackgroundLabelMatchesTerminal(t *testing.T) {
	for _, tc := range []struct {
		acrylic bool
		label   string
	}{{false, "Solid"}, {true, "Acrylic"}} {
		t.Run(tc.label, func(t *testing.T) {
			m, _ := testModel(80, 24)
			m.terminalAcrylic = tc.acrylic
			press(m, 'c', "c")
			m.settingsCursor = settingBackground
			press(m, tea.KeyLeft, "")
			if m.cfg.Background != config.BackgroundAcrylic {
				t.Fatalf("stored preference = %q, want %q", m.cfg.Background, config.BackgroundAcrylic)
			}
			if frame := assertFrame(t, m, 80, 24); !strings.Contains(frame, tc.label) {
				t.Fatalf("Settings does not display %q:\n%s", tc.label, frame)
			}
			if want := copy.T(copy.ToastBackground, tc.label); m.toast != want {
				t.Fatalf("toast = %q, want %q", m.toast, want)
			}
			press(m, tea.KeyEscape, "")
			press(m, '?', "?")
			if frame := assertFrame(t, m, 80, 24); !strings.Contains(frame, copy.T(copy.HelpReadableNote, tc.label)) {
				t.Fatalf("Help does not use the %q label:\n%s", tc.label, frame)
			}
		})
	}
}

func TestSettingsNavigationAndPreviews(t *testing.T) {
	m, _ := testModel(48, 22)
	press(m, 'c', "c")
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
	press(m, tea.KeyRight, "")
	if m.cfg.Background != config.BackgroundStars || m.backdrop.Name() != config.BackgroundStars {
		t.Fatal("Right should switch from Aurora Veil to Stars")
	}
	assertFrame(t, m, 48, 22)
	press(m, tea.KeyLeft, "")
	press(m, tea.KeyLeft, "")
	if m.cfg.Background != config.BackgroundAcrylic || !m.acrylicBackground() {
		t.Fatal("Left should wrap from Aurora Veil to Acrylic")
	}
	press(m, tea.KeyDown, "")
	press(m, tea.KeyEnter, "")
	if m.modal != modalSettingsAdvanced || m.advancedCursor != advancedReadable {
		t.Fatal("Enter did not open Advanced on Readable bands")
	}
	before := m.cfg.ReadableText
	clickSettingsHit(t, m, hitAdvancedRow, int(advancedReadable))
	if m.cfg.ReadableText == before || m.advancedCursor != advancedReadable {
		t.Fatal("clicking Readable bands should change it and focus its row")
	}
	press(m, tea.KeyEscape, "")
	if m.modal != modalSettings || m.settingsCursor != settingAdvanced {
		t.Fatal("Esc should return from Advanced to its Settings row")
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
	press(m, 'c', "c")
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
	press(m, 'c', "c")
	m.applyState(finish)
	if m.modal != modalSettings {
		t.Fatal("a duplicate finished snapshot should not close Settings")
	}
}

func TestSettingsAdditionalPreferencesLayout(t *testing.T) {
	m, _ := testModel(48, 22)

	enabled := true
	m.startup = &enabled
	press(m, 'c', "c")
	frame := assertFrame(t, m, 48, 22)
	for _, key := range []copy.Key{copy.SettingsReadable, copy.SettingsReduceMotion} {
		if strings.Contains(frame, copy.T(key)) {
			t.Errorf("main Settings should not list Advanced option %q", copy.T(key))
		}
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
	if m.modal != modalSettingsAdvanced {
		t.Fatal("clicking Advanced did not open the Advanced panel")
	}
	advancedFrame := assertFrame(t, m, 48, 22)
	for _, key := range []copy.Key{copy.SettingsReadable, copy.SettingsReduceMotion} {
		if !strings.Contains(advancedFrame, copy.T(key)) {
			t.Errorf("Advanced panel missing %q", copy.T(key))
		}
	}
	readableValue := settingOnOff(m.cfg.ReadableText)
	if got := m.advancedSettingValue(advancedReadable); got != readableValue {
		t.Errorf("Readable bands value = %q, want %q", got, readableValue)
	}
	readableNote := copy.T(copy.HelpReadableNote, "Solid")
	if !strings.Contains(advancedFrame, readableNote) || !strings.Contains(advancedFrame, readableValue) {
		t.Fatalf("Readable bands should explain the Solid-only condition:\n%s", advancedFrame)
	}
	r := m.modalRect(rect{x: 0, y: 0, w: 48, h: 22}, 72, 11)
	x, right := r.x+2, r.x+2+(r.w-4)-1
	advancedScreen := strings.Split(advancedFrame, "\n")
	for _, key := range []copy.Key{copy.SettingsReadable, copy.SettingsReduceMotion} {
		found := false
		for _, text := range advancedScreen {
			cells := []rune(text)
			label := copy.T(key)
			if len(cells) <= right || len(cells) < x+2+len([]rune(label)) ||
				string(cells[x+2:x+2+len([]rune(label))]) != label {
				continue
			}
			found = true
			inner := strings.TrimRight(string(cells[x:right+1]), " ")
			if got := x + len([]rune(inner)) - 1; got != right {
				t.Errorf("Advanced %q value ends at %d, want %d", label, got, right)
			}
			break
		}
		if !found {
			t.Errorf("Advanced row %q is not aligned in the shared row layout", copy.T(key))
		}
	}
	if got := strings.TrimRight(string([]rune(advancedScreen[r.y+r.h-3])[x:right+1]), " "); got != readableNote {
		t.Errorf("Advanced note = %q, want %q", got, readableNote)
	}
	if row := string([]rune(advancedScreen[r.y+r.h-2])[x : right+1]); !strings.Contains(row, copy.T(copy.SettingsToggleHint)) {
		t.Errorf("Advanced hint row = %q", row)
	}
	if row := string([]rune(advancedScreen[r.y+r.h-2])[x : right+1]); !strings.HasSuffix(row, copy.T(copy.SettingsBackHint)) {
		t.Errorf("Advanced close row = %q", row)
	}
	if row := string([]rune(advancedScreen[r.y+r.h-1])[x : right+1]); strings.TrimSpace(row) != "" {
		t.Errorf("Advanced bottom padding is not blank: %q", row)
	}
	if row := string([]rune(advancedScreen[r.y+r.h-4])[x : right+1]); row != strings.Repeat("─", right-x+1) {
		t.Errorf("Advanced note is missing the divider: %q", row)
	}
	press(m, tea.KeyDown, "")
	if m.advancedCursor != advancedReduceMotion ||
		!strings.Contains(assertFrame(t, m, 48, 22), copy.T(copy.SettingsMotionNote)) {
		t.Fatal("Advanced keyboard navigation did not focus Reduce motion with its note")
	}
	press(m, tea.KeyDown, "")
	if m.advancedCursor != advancedReadable {
		t.Fatal("Advanced navigation should wrap to Readable bands")
	}
	clickSettingsHit(t, m, hitClose, 0)
	if m.modal != modalSettings || m.settingsCursor != settingAdvanced {
		t.Fatal("Advanced did not return to its Settings row")
	}
}

func TestSettingsLayoutColumnsAndTitleStyle(t *testing.T) {
	for _, size := range [][2]int{{48, 22}, {48, 23}, {64, 24}, {80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		off := false
		m.startup = &off

		press(m, 'c', "c")
		frame := assertFrame(t, m, size[0], size[1])
		screen := strings.Split(frame, "\n")
		base := rect{x: 0, y: 0, w: size[0], h: size[1]}
		r := m.modalRect(base, 72, 24)
		x, innerW := r.x+2, r.w-4
		right := x + innerW - 1
		labelX := x + 2

		rowsSeen := 0
		for i, row := range settingsRows {
			id := setting(i)
			if !settingOnPlatform(id) {
				continue
			}
			label := copy.T(row.label)
			labelRunes := []rune(label)
			found := false
			for _, text := range screen {
				cells := []rune(text)
				if len(cells) <= right ||
					string(cells[labelX:labelX+len(labelRunes)]) != label {
					continue
				}
				found = true
				rowsSeen++
				inner := strings.TrimRight(string(cells[x:right+1]), " ")
				if got := x + len([]rune(inner)) - 1; got != right {
					t.Errorf("%dx%d: value for %q ends at %d, want %d (%q)",
						size[0], size[1], label, got, right, inner)
				}
				break
			}
			if !found {
				t.Errorf("%dx%d: row %q is not aligned at column %d", size[0], size[1], label, labelX)
			}
		}
		if rowsSeen == 0 {
			t.Fatalf("%dx%d: no Settings rows found", size[0], size[1])
		}
		noteRow := string([]rune(screen[r.y+r.h-3])[x : right+1])
		if got := strings.TrimRight(noteRow, " "); got != copy.T(copy.SettingsOpenTUINote) {
			t.Errorf("%dx%d: footer note = %q, want %q", size[0], size[1], got, copy.T(copy.SettingsOpenTUINote))
		}
		closeRow := string([]rune(screen[r.y+r.h-2])[x : right+1])
		if !strings.Contains(closeRow, copy.T(copy.SettingsChangeHint)) || !strings.HasSuffix(closeRow, copy.T(copy.SettingsCloseHint)) {
			t.Errorf("%dx%d: combined controls row = %q", size[0], size[1], closeRow)
		}
		if row := string([]rune(screen[r.y+r.h-1])[x : right+1]); strings.TrimSpace(row) != "" {
			t.Errorf("%dx%d: bottom padding is not blank: %q", size[0], size[1], row)
		}
		footerGap := string([]rune(screen[r.y+r.h-4])[x : right+1])
		wantGap := strings.Repeat(" ", innerW)
		if len(m.settingsLines()) <= r.h-7 {
			wantGap = strings.Repeat("─", innerW)
		}
		if footerGap != wantGap {
			t.Errorf("%dx%d: footer separator = %q, want %q", size[0], size[1], footerGap, wantGap)
		}

		groups := []copy.Key{copy.SettingsGeneral, copy.SettingsAppearance, copy.SettingsAlerts}
		if platformMiniTimer {
			groups = append(groups, copy.SettingsTaskbar)
		}
		compact := len(m.settingsLines()) >= r.h-5
		previousGroup := -1
		for _, key := range groups {
			group := copy.T(key)
			ruleStart := x + canvas.Width(group) + 2
			found := -1
			for y, text := range screen {
				cells := []rune(text)
				if len(cells) <= right || string(cells[x:x+canvas.Width(group)]) != group {
					continue
				}
				if cells[ruleStart] != '─' {
					t.Errorf("%dx%d: group %q has no separator rule", size[0], size[1], group)
				}
				found = y
				break
			}
			if found < 0 {
				t.Errorf("%dx%d: missing group heading %q", size[0], size[1], group)
				continue
			}
			if previousGroup >= 0 {
				previous := []rune(screen[found-1])
				blank := strings.TrimSpace(string(previous[x:right+1])) == ""
				if !compact && !blank {
					t.Errorf("%dx%d: group %q is not separated by a blank line", size[0], size[1], group)
				}
				if compact && blank {
					t.Errorf("%dx%d: compact Settings should not keep group gaps", size[0], size[1])
				}
			}
			previousGroup = found
		}

		// The selected row has a bold marker and title colour; group headings
		// use the secondary accent rather than the muted note colour.
		c := canvas.New(size[0], size[1])
		m.drawSettings(c, base)
		groupTitle := []rune(copy.T(copy.SettingsGeneral))
		titleY := -1
		for y := 0; y < size[1] && titleY < 0; y++ {
			match := true
			for i, r := range groupTitle {
				if c.At(x+i, y).Ch != r {
					match = false
					break
				}
			}
			if match {
				titleY = y
			}
		}
		if titleY < 0 {
			t.Fatalf("%dx%d: group title is missing from the canvas", size[0], size[1])
		}
		title := c.At(x, titleY)
		if title.Ch != 'G' || !title.Bold || !title.HasFG || title.FG != m.pal.Accent2 {
			t.Errorf("%dx%d: group title style = %+v, want bold accent2", size[0], size[1], title)
		}
		marker := c.At(x, titleY+1)
		if marker.Ch != '›' || !marker.Bold {
			t.Errorf("%dx%d: selected row marker = %+v, want bold ›", size[0], size[1], marker)
		}
		label := c.At(labelX, titleY+1)
		if label.Ch != 'Q' || !label.Bold {
			t.Errorf("%dx%d: selected row label = %+v, want bold", size[0], size[1], label)
		}

		press(m, tea.KeyDown, "")
		next := m.settingsCursor
		for i, row := range settingsRows {
			if setting(i) != next {
				continue
			}
			for _, text := range strings.Split(assertFrame(t, m, size[0], size[1]), "\n") {
				cells := []rune(text)
				if len(cells) > labelX && string(cells[labelX:labelX+len([]rune(copy.T(row.label)))]) == copy.T(row.label) {
					if cells[x] != '›' {
						t.Errorf("%dx%d: focus marker did not move to %q", size[0], size[1], copy.T(row.label))
					}
					break
				}
			}
		}
	}
}

func TestAdvancedResizesWithTerminal(t *testing.T) {
	m, _ := testModel(80, 24)
	press(m, 'c', "c")
	clickSettingsHit(t, m, hitSettingsRow, int(settingAdvanced))
	for _, size := range [][2]int{{48, 22}, {48, 23}, {80, 24}, {120, 40}} {
		_, cmd := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		if cmd != nil {
			t.Fatal("resizing should only update the local layout")
		}
		frame := assertFrame(t, m, size[0], size[1])
		for _, label := range []copy.Key{copy.SettingsReadable, copy.SettingsReduceMotion} {
			if !strings.Contains(frame, copy.T(label)) {
				t.Errorf("%dx%d: missing Advanced row %q", size[0], size[1], copy.T(label))
			}
		}
		rows := 0
		for _, hit := range m.hits {
			if hit.action == hitAdvancedRow {
				rows++
			}
		}
		if rows != 2 {
			t.Errorf("%dx%d: got %d Advanced rows, want 2", size[0], size[1], rows)
		}
	}
}

func TestAdvancedSettingsSendCommands(t *testing.T) {
	pipe := testEndpoint(t)
	backend := &quitBackend{cmds: make(chan protocol.ClientMessage, 8)}
	server := ipc.NewServer(pipe, "test", backend)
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

	press(m, 'c', "c")
	clickSettingsHit(t, m, hitSettingsRow, int(settingAdvanced))
	if m.modal != modalSettingsAdvanced {
		t.Fatal("clicking Advanced did not open the panel")
	}

	// Readable bands always toggles, even with another background selected.
	// Both Enter and the change arrows work.
	if m.advancedSettingValue(advancedReadable) != settingOnOff(m.cfg.ReadableText) {
		t.Fatalf("Readable bands shows %q with background %q", m.advancedSettingValue(advancedReadable), m.cfg.Background)
	}
	if frame := assertFrame(t, m, 80, 24); !strings.Contains(frame, copy.T(copy.HelpReadableNote, "Solid")) {
		t.Fatalf("Readable bands note missing while editable:\n%s", frame)
	}
	before := m.cfg.ReadableText
	cmd := press(m, tea.KeyEnter, "")
	if cmd == nil {
		t.Fatal("Enter on Readable bands did not send a command")
	}
	if sent, ok := cmd().(sentMsg); !ok || sent.err != nil {
		t.Fatalf("send result = %#v", sent)
	}
	if m.cfg.ReadableText == before {
		t.Fatal("Readable bands did not toggle without Acrylic")
	}
	select {
	case got := <-backend.cmds:
		if got.Type != protocol.TypeSetReadableText || got.Enabled == nil || *got.Enabled != m.cfg.ReadableText {
			t.Fatalf("daemon got %+v, want set_readable_text %v", got, m.cfg.ReadableText)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("daemon did not receive set_readable_text")
	}
	cmd = press(m, tea.KeyRight, "")
	if cmd == nil {
		t.Fatal("Right on Readable bands did not send a command")
	}
	if sent, ok := cmd().(sentMsg); !ok || sent.err != nil {
		t.Fatalf("send result = %#v", sent)
	}
	if m.cfg.ReadableText != before {
		t.Fatal("Right on Readable bands did not toggle it back")
	}
	select {
	case got := <-backend.cmds:
		if got.Type != protocol.TypeSetReadableText || got.Enabled == nil || *got.Enabled != before {
			t.Fatalf("daemon got %+v, want set_readable_text %v", got, before)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("daemon did not receive the second set_readable_text")
	}

	press(m, tea.KeyDown, "")
	if m.advancedCursor != advancedReduceMotion {
		t.Fatalf("cursor = %v, want Reduce motion", m.advancedCursor)
	}
	cmd = press(m, tea.KeyEnter, "")
	if cmd == nil {
		t.Fatal("Enter on Reduce motion did not send a command")
	}
	if sent, ok := cmd().(sentMsg); !ok || sent.err != nil {
		t.Fatalf("send result = %#v", sent)
	}
	select {
	case got := <-backend.cmds:
		if got.Type != protocol.TypeSetReduceMotion || got.Enabled == nil || !*got.Enabled {
			t.Fatalf("daemon got %+v, want Reduce motion on", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("daemon did not receive set_reduce_motion")
	}

	press(m, tea.KeyEscape, "")
	if m.modal != modalSettings || m.settingsCursor != settingAdvanced {
		t.Fatal("Esc should return to the Settings row that opened Advanced")
	}
}

func TestReadableBandsTogglesOfflineWithoutAcrylic(t *testing.T) {
	m, _ := testModel(80, 24)
	m.connected = false
	m.modal = modalSettingsAdvanced
	m.advancedCursor = advancedReadable
	before := m.cfg.ReadableText
	if cmd := press(m, tea.KeyEnter, ""); cmd != nil {
		t.Fatalf("offline Readable bands returned a command")
	}
	if m.cfg.ReadableText == before {
		t.Fatal("Readable bands should still toggle locally while offline")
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

package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"tuick-tack/internal/config"
	"tuick-tack/internal/ipc"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/tui/copy"
)

func TestMiniTimerPanel(t *testing.T) {
	if !platformMiniTimer {
		t.Skip("Windows overlay only")
	}
	for _, size := range [][2]int{{48, 22}, {80, 24}, {120, 40}} {
		m, _ := testModel(size[0], size[1])
		m.handleKey(tea.KeyPressMsg{Code: 'w', Text: "w"})
		if m.modal != modalMiniTimer {
			t.Fatal("w did not open Mini timer")
		}
		frame := assertFrame(t, m, size[0], size[1])
		for _, key := range []copy.Key{copy.MiniTimerTitle, copy.MiniTimerFullscreen, copy.MiniTimerAutomatic, copy.MiniTimerFollowTUI, copy.MiniTimerSolid} {
			if !strings.Contains(frame, copy.T(key)) {
				t.Errorf("panel at %dx%d missing %q", size[0], size[1], copy.T(key))
			}
		}
		lines := strings.Split(frame, "\n")
		previewTop := strings.Index(frame, "╭")
		if previewTop < 0 {
			t.Fatalf("missing preview frame at %dx%d", size[0], size[1])
		}
		top := strings.Count(frame[:previewTop], "\n")
		if top < 1 || top+10 >= len(lines) ||
			!strings.Contains(lines[top-1], copy.T(copy.MiniTimerPreviewTitle)) ||
			!strings.Contains(lines[top+1], "▀") ||
			!strings.Contains(lines[top+5], "▀") ||
			!strings.Contains(lines[top+6], "╰") ||
			!strings.Contains(lines[top+10], copy.T(copy.Close)) {
			t.Errorf("preview at %dx%d should show four clock rows and a progress row, with space above and below", size[0], size[1])
		}

		cfg := config.Default()
		cfg.MiniTimer = false
		cfg.MiniTimerBackground = config.MiniTimerBackgroundAcrylic
		m.applyConfig(protocol.NewConfig(cfg))
		if m.cfg.MiniTimer {
			t.Fatal("tray toggle should update Enabled")
		}
		if frame := assertFrame(t, m, size[0], size[1]); !strings.Contains(frame, copy.T(copy.MiniTimerAcrylic)) {
			t.Fatal("background preference broadcast did not update the panel")
		}
		m.handleMiniTimerKey(tea.Key{Code: tea.KeyEscape})
		if m.modal != modalNone {
			t.Fatal("Esc did not close the panel")
		}
	}
}

func TestMiniTimerThemeFailureRestoresConfirmedValue(t *testing.T) {
	m, _ := testModel(80, 24)
	m.client = &ipc.Client{}
	m.openMiniTimer()
	m.miniTimerRow = miniTimerThemeRow
	if m.stepMiniTimerTheme(1) == nil {
		t.Fatal("theme change should schedule a send")
	}
	seq := m.miniTimerSeq
	m.miniTimerThemeSent(miniTimerThemeSentMsg{seq: seq, err: errors.New("pipe closed")})
	if m.miniTimerPending || m.miniTimerSending || m.miniTimerThemeName() != m.cfg.MiniTimerTheme || !m.toastActive() {
		t.Fatal("send failure should restore the confirmed theme and show an error")
	}
	if m.stepMiniTimerTheme(1) == nil {
		t.Fatal("a new change should be possible after failure")
	}
	m.miniTimerThemeSent(miniTimerThemeSentMsg{seq: seq})
	if !m.miniTimerSending || !m.miniTimerPending {
		t.Fatal("a stale completion must not alter a newer selection")
	}
	m.handleServerEvent(serverEventMsg{msg: protocol.ErrorMessage{Code: protocol.CodeConfigWrite, Message: "save failed"}})
	failed := protocol.NewConfig(m.cfg)
	failed.RequestSeq, failed.RequestFailed = m.miniTimerSeq, true
	m.applyConfig(failed)
	m.confirmMiniTimerTheme(failed)
	if m.miniTimerPending || m.miniTimerThemeName() != m.cfg.MiniTimerTheme || m.toast != "save failed" {
		t.Fatal("save failure should restore the confirmed theme and show the error")
	}
}

func TestMiniTimerThemeAutoApplySerializesRapidChanges(t *testing.T) {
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

	m, _ := testModel(80, 24)
	m.client = client
	m.openMiniTimer()
	m.miniTimerRow = miniTimerThemeRow
	first := m.handleMiniTimerKey(tea.Key{Code: tea.KeyRight})
	if first == nil || !m.miniTimerPending || m.miniTimerThemeName() != config.Themes[0] {
		t.Fatal("Right should immediately send the first theme")
	}
	if next := m.handleMiniTimerKey(tea.Key{Code: tea.KeyRight}); next != nil || m.miniTimerThemeName() != config.Themes[1] {
		t.Fatal("rapid changes should retain the latest choice without sending out of order")
	}
	m.closeModal()
	msg := first().(miniTimerThemeSentMsg)
	next := m.miniTimerThemeSent(msg)
	if msg.err != nil || next == nil {
		t.Fatalf("first send should schedule the latest theme: %v", msg.err)
	}
	msg = next().(miniTimerThemeSentMsg)
	m.miniTimerThemeSent(msg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	for _, want := range []string{config.Themes[0], config.Themes[1]} {
		got := <-backend.cmds
		if got.Type != protocol.TypeSetMiniTimer || got.MiniTimer == nil || got.MiniTimer.Theme == nil || *got.MiniTimer.Theme != want {
			t.Fatalf("sent %+v, want theme %q", got, want)
		}
	}
	cfg := config.Default()
	cfg.MiniTimerTheme = config.Themes[0]
	m.applyConfig(protocol.NewConfig(cfg))
	old := protocol.NewConfig(cfg)
	old.RequestSeq = msg.seq - 1
	m.confirmMiniTimerTheme(old)
	if !m.miniTimerPending || m.miniTimerThemeName() != config.Themes[1] {
		t.Fatal("an older confirmation must not overwrite the latest selection")
	}
	cfg.MiniTimerTheme = config.Themes[1]
	m.applyConfig(protocol.NewConfig(cfg))
	confirmed := protocol.NewConfig(cfg)
	confirmed.RequestSeq = msg.seq
	m.confirmMiniTimerTheme(confirmed)
	if m.miniTimerPending || m.cfg.MiniTimerTheme != config.Themes[1] {
		t.Fatal("the latest confirmation should finish the pending change")
	}
}

func TestMiniTimerThemeWaitsForMatchingConfirmationAndQuit(t *testing.T) {
	m, _ := testModel(80, 24)
	m.client = &ipc.Client{}
	m.openMiniTimer()
	m.miniTimerRow = miniTimerThemeRow
	m.stepMiniTimerTheme(1)
	firstSeq := m.miniTimerSeq
	m.stepMiniTimerTheme(-1) // Follow TUI again before the first write finishes.
	m.closeModal()
	if m.handleKey(tea.KeyPressMsg{Code: 'q', Text: "q"}) == nil || !m.miniTimerQuit {
		t.Fatal("quit should wait for the latest theme to be confirmed")
	}
	next := m.miniTimerThemeSent(miniTimerThemeSentMsg{seq: firstSeq, name: config.Themes[0]})
	if next == nil {
		t.Fatal("the last selection should be sent before quitting")
	}
	lastSeq := m.miniTimerSeq
	m.miniTimerThemeSent(miniTimerThemeSentMsg{seq: lastSeq, name: ""})
	if !m.miniTimerPending || !m.miniTimerQuit {
		t.Fatal("old config must not confirm a new selection")
	}
	old := protocol.NewConfig(config.Default())
	old.RequestSeq = firstSeq
	m.applyConfig(old)
	m.confirmMiniTimerTheme(old)
	if !m.miniTimerPending || !m.miniTimerQuit {
		t.Fatal("an older acknowledgment must not finish the pending selection")
	}
	m.client = nil // Close is not needed for this synthetic client.
	confirmed := protocol.NewConfig(config.Default())
	confirmed.RequestSeq = lastSeq
	m.applyConfig(confirmed)
	if cmd := m.confirmMiniTimerTheme(confirmed); cmd == nil || m.miniTimerPending || m.miniTimerQuit {
		t.Fatal("the matching acknowledgment should finish the change and quit")
	}
}

func TestMiniTimerThemeQuitTimeoutKeepsTUIOpen(t *testing.T) {
	m, _ := testModel(80, 24)
	m.client = &ipc.Client{}
	m.openMiniTimer()
	m.stepMiniTimerTheme(1)
	m.closeModal()
	m.handleKey(tea.KeyPressMsg{Code: 'q', Text: "q"})
	seq := m.miniTimerQuitSeq
	_, cmd := m.Update(miniTimerQuitTimeoutMsg{seq: seq})
	if cmd != nil || m.miniTimerQuit || !m.miniTimerPending || !m.miniTimerSending || m.toast != copy.T(copy.MiniTimerSaveTimeout) {
		t.Fatal("a confirmation timeout must leave the TUI open and report the error")
	}
	if cmd := m.stepMiniTimerTheme(1); cmd != nil || m.miniTimerThemeName() != config.Themes[1] {
		t.Fatal("a timed-out write must retain its send slot while accepting the latest choice")
	}
	if cmd := m.miniTimerThemeSent(miniTimerThemeSentMsg{seq: m.miniTimerSeq, name: config.Themes[0]}); cmd == nil {
		t.Fatal("the queued choice should be sent after the old write completes")
	}
}

func TestMiniTimerThemeSupersededFailureKeepsLatest(t *testing.T) {
	m, _ := testModel(80, 24)
	m.client = &ipc.Client{}
	m.openMiniTimer()
	m.stepMiniTimerTheme(1)
	firstSeq := m.miniTimerSeq
	m.stepMiniTimerTheme(1)
	m.deferMiniTimerQuit(false)
	failed := protocol.NewConfig(config.Default())
	failed.RequestSeq, failed.RequestFailed = firstSeq, true
	m.applyConfig(failed)
	m.confirmMiniTimerTheme(failed)
	if !m.miniTimerPending || !m.miniTimerQuit || m.miniTimerThemeName() != config.Themes[1] {
		t.Fatal("a failed superseded selection must not discard the newest choice")
	}
	if cmd := m.miniTimerThemeSent(miniTimerThemeSentMsg{seq: firstSeq, name: config.Themes[0]}); cmd == nil {
		t.Fatal("the latest selection must be sent after the failed request")
	}
}

func TestMiniTimerThemeRequiresConfirmationSupport(t *testing.T) {
	m, _ := testModel(80, 24)
	m.client = &ipc.Client{}
	cfg := protocol.NewConfig(config.Default())
	cfg.MiniTimerThemeConfirm = false
	m.applyConfig(cfg)
	m.openMiniTimer()
	m.miniTimerRow = miniTimerThemeRow
	if cmd := m.stepMiniTimerTheme(1); cmd != nil || m.miniTimerPending || m.miniTimerThemeName() != "" {
		t.Fatal("an older daemon must not accept a change that cannot be confirmed")
	}
	if !strings.Contains(assertFrame(t, m, 80, 24), copy.T(copy.MiniTimerUnsupported)) {
		t.Fatal("the unavailable theme row should explain that the daemon is old")
	}
}

func TestMiniTimerBackgroundWithOlderDaemon(t *testing.T) {
	if !platformMiniTimer {
		t.Skip("Windows overlay only")
	}
	m, _ := testModel(48, 22)
	cfg := protocol.NewConfig(config.Default())
	cfg.MiniTimer.Background = ""
	m.applyConfig(cfg)
	m.openMiniTimer()
	m.miniTimerRow = miniTimerBackgroundRow
	frame := assertFrame(t, m, 48, 22)
	if !strings.Contains(frame, copy.T(copy.MiniTimerBackgroundNA)) ||
		m.cfg.MiniTimerBackground != config.MiniTimerBackgroundSolid {
		t.Fatal("missing capability should give an unavailable setting and a solid preview")
	}
	if cmd := m.handleMiniTimerKey(tea.Key{Code: tea.KeyRight}); cmd != nil || m.toastActive() {
		t.Fatal("background interaction should be ignored when the daemon does not support it")
	}
}

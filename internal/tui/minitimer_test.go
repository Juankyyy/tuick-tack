package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"tuick-tack/internal/config"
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
		if top < 2 || top+8 >= len(lines) ||
			!strings.Contains(lines[top-2], copy.T(copy.MiniTimerFollowTUI)) ||
			!strings.Contains(lines[top+1], "▀") ||
			!strings.Contains(lines[top+5], "▀") ||
			!strings.Contains(lines[top+6], "╰") ||
			!strings.Contains(lines[top+8], copy.T(copy.Close)) {
			t.Errorf("preview at %dx%d should show four clock rows and a progress row, with space above and below", size[0], size[1])
		}

		m.handleMiniTimerKey(tea.Key{Code: tea.KeyUp})
		m.handleMiniTimerKey(tea.Key{Code: tea.KeyRight})
		if !m.miniTimerPreview || m.miniTimerThemeName() != config.Themes[0] || m.cfg.MiniTimerTheme != "" {
			t.Fatal("theme preview did not stay local")
		}
		cfg := config.Default()
		cfg.MiniTimer = false
		cfg.MiniTimerBackground = config.MiniTimerBackgroundAcrylic
		m.applyConfig(protocol.NewConfig(cfg))
		if m.cfg.MiniTimer || !m.miniTimerPreview {
			t.Fatal("tray toggle should update Enabled without cancelling the preview")
		}
		if frame := assertFrame(t, m, size[0], size[1]); !strings.Contains(frame, copy.T(copy.MiniTimerAcrylic)) {
			t.Fatal("background preference broadcast did not update the panel")
		}
		m.handleMiniTimerKey(tea.Key{Code: tea.KeyEscape})
		if m.modal != modalNone || m.miniTimerPreview || m.miniTimerThemeName() != "" {
			t.Fatal("Esc did not discard the theme preview")
		}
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

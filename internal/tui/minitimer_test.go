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
		for _, key := range []copy.Key{copy.MiniTimerTitle, copy.MiniTimerFullscreen, copy.MiniTimerAutomatic, copy.MiniTimerFollowTUI} {
			if !strings.Contains(frame, copy.T(key)) {
				t.Errorf("panel at %dx%d missing %q", size[0], size[1], copy.T(key))
			}
		}

		m.handleMiniTimerKey(tea.Key{Code: tea.KeyUp})
		m.handleMiniTimerKey(tea.Key{Code: tea.KeyRight})
		if !m.miniTimerPreview || m.miniTimerThemeName() != config.Themes[0] || m.cfg.MiniTimerTheme != "" {
			t.Fatal("theme preview did not stay local")
		}
		cfg := config.Default()
		cfg.MiniTimer = false
		m.applyConfig(protocol.NewConfig(cfg))
		if m.cfg.MiniTimer || !m.miniTimerPreview {
			t.Fatal("tray toggle should update Enabled without cancelling the preview")
		}
		m.handleMiniTimerKey(tea.Key{Code: tea.KeyEscape})
		if m.modal != modalNone || m.miniTimerPreview || m.miniTimerThemeName() != "" {
			t.Fatal("Esc did not discard the theme preview")
		}
	}
}

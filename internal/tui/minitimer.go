package tui

import (
	"time"

	"charm.land/bubbletea/v2"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
	"tuick-tack/internal/minitimer"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/copy"
	"tuick-tack/internal/tui/theme"
)

const (
	miniTimerEnabledRow = iota
	miniTimerDisplayRow
	miniTimerFullscreenRow
	miniTimerThemeRow
	miniTimerRows
)

func (m *Model) openMiniTimer() {
	if !m.connected {
		m.showToast(copy.T(copy.ErrorOffline))
		return
	}
	if !m.miniTimerSupported {
		m.showToast(copy.T(copy.MiniTimerUnsupported))
		return
	}
	m.modal = modalMiniTimer
	m.miniTimerRow = miniTimerEnabledRow
	m.resetMiniTimerPreview()
}

func (m *Model) resetMiniTimerPreview() {
	m.miniTimerPreview = false
	m.miniTimerTheme = miniTimerThemeIndex(m.cfg.MiniTimerTheme)
}

// Index zero follows the TUI; the remaining indices match the existing
// theme picker order.
func miniTimerThemeIndex(name string) int {
	if config.ValidTheme(name) {
		return themeIndex(name) + 1
	}
	return 0
}

func (m *Model) miniTimerThemeName() string {
	if m.miniTimerTheme == 0 {
		return ""
	}
	return config.Themes[m.miniTimerTheme-1]
}

func (m *Model) handleMiniTimerKey(key tea.Key) tea.Cmd {
	switch {
	case key.Code == tea.KeyEscape || key.Text == "w":
		m.closeModal()
	case key.Code == tea.KeyUp || key.Code == tea.KeyDown:
		delta := 1
		if key.Code == tea.KeyUp {
			delta = -1
		}
		m.resetMiniTimerPreview()
		m.miniTimerRow = (m.miniTimerRow + delta + miniTimerRows) % miniTimerRows
	case key.Code == tea.KeyLeft || key.Code == tea.KeyRight:
		if m.miniTimerRow == miniTimerThemeRow {
			delta := 1
			if key.Code == tea.KeyLeft {
				delta = -1
			}
			m.previewMiniTimerTheme(delta)
			return nil
		}
		return m.changeMiniTimerRow()
	case key.Code == tea.KeyEnter || key.Code == tea.KeySpace:
		return m.changeMiniTimerRow()
	case key.Text == "M":
		return m.toggleMiniTimer()
	}
	return nil
}

func (m *Model) previewMiniTimerTheme(delta int) {
	count := len(config.Themes) + 1
	m.miniTimerRow = miniTimerThemeRow
	m.miniTimerTheme = (m.miniTimerTheme + delta + count) % count
	m.miniTimerPreview = true
}

func (m *Model) changeMiniTimerRow() tea.Cmd {
	if !m.connected || !m.miniTimerSupported {
		if !m.connected {
			m.showToast(copy.T(copy.ErrorOffline))
		}
		return nil
	}
	switch m.miniTimerRow {
	case miniTimerEnabledRow:
		return m.send(protocol.ClientMessage{Type: protocol.TypeToggleMiniTimer})
	case miniTimerDisplayRow:
		return m.send(protocol.ClientMessage{Type: protocol.TypeToggleMiniTimer, Name: protocol.MiniTimerDisplayOption})
	case miniTimerFullscreenRow:
		return m.send(protocol.ClientMessage{Type: protocol.TypeToggleMiniTimer, Name: protocol.MiniTimerFullscreenOption})
	case miniTimerThemeRow:
		name := m.miniTimerThemeName()
		m.resetMiniTimerPreview()
		if name == m.cfg.MiniTimerTheme {
			return nil
		}
		return m.send(protocol.ClientMessage{
			Type: protocol.TypeSetMiniTimer, MiniTimer: &protocol.MiniTimerPatch{Theme: &name},
		})
	}
	return nil
}

func (m *Model) drawMiniTimer(c *canvas.Canvas, base rect) {
	r := m.modalRect(base, 54, 20)
	m.drawOverlay(c, r, copy.T(copy.MiniTimerTitle))

	settings := m.cfg.MiniTimerSettings()
	onOff := func(on bool) string {
		if on {
			return copy.T(copy.MiniTimerOn)
		}
		return copy.T(copy.MiniTimerOff)
	}
	display := copy.T(copy.MiniTimerAutomatic)
	if settings.PrimaryOnly {
		display = copy.T(copy.MiniTimerPrimaryOnly)
	}
	name := m.miniTimerThemeName()
	themeLabel := copy.T(copy.MiniTimerFollowTUI)
	if name == "" {
		name = m.cfg.Theme
	} else {
		themeLabel = copy.ThemeLabel(name)
	}

	rows := [...]struct {
		label copy.Key
		value string
	}{
		{copy.MiniTimerEnabled, onOff(settings.Enabled)},
		{copy.MiniTimerDisplay, display},
		{copy.MiniTimerFullscreen, onOff(settings.AllowFullscreen)},
		{copy.MiniTimerTheme, themeLabel},
	}
	for i, row := range rows {
		x, y := r.x+2, r.y+3+i
		style := canvas.Fg(m.pal.Text)
		if i == m.miniTimerRow {
			style = canvas.Full(m.pal.Accent, theme.Lerp(m.pal.Panel, m.pal.Accent, 0.15))
			c.Fill(x, y, r.w-4, 1, style)
		}
		c.Text(x, y, copy.T(row.label), style)
		value := fitText(row.value, r.w-25)
		c.Text(x+r.w-4-canvas.Width(value), y, value, style)
		m.addHit(x, y, r.w-4, 1, hitMiniTimerRow, i)
	}

	pal := theme.Get(name)
	preview := minitimer.Render(engine.State{
		Status: engine.Running, Duration: 5 * time.Minute, Remaining: 3*time.Minute + 24*time.Second,
	}, pal, 0)
	// The preview's pixels fit the 48-column layout with a one-cell border.
	x, y := r.x+(r.w-preview.W)/2, r.y+8
	c.Box(x-1, y-1, preview.W+2, preview.H+2, pal.Border, pal.Panel)
	c.Blit(preview, x, y)

	hint := copy.MiniTimerHint
	if m.miniTimerRow == miniTimerThemeRow {
		hint = copy.MiniTimerThemeHint
	}
	y = r.y + r.h - 2
	bx := m.drawHelpClose(c, r, y)
	if m.toastActive() {
		c.Text(r.x+2, y, fitText(m.toast, bx-r.x-4), canvas.Fg(m.pal.Warn))
	} else {
		m.drawHelpHint(c, r.x+2, y, bx-r.x-4, copy.T(hint))
	}
}

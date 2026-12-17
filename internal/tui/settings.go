package tui

import (
	"charm.land/bubbletea/v2"

	"tuick-tack/internal/config"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/copy"
	"tuick-tack/internal/tui/theme"
)

func (m *Model) openSettings() {
	if !m.connected {
		m.showToast(copy.T(copy.ErrorOffline))
		return
	}
	if !m.quickCountdownSupported {
		m.showToast(copy.T(copy.SettingsUnsupported))
		return
	}
	m.modal = modalSettings
}

func (m *Model) handleSettingsKey(key tea.Key) tea.Cmd {
	switch {
	case key.Code == tea.KeyEscape || key.Text == ",":
		m.closeModal()
	case key.Code == tea.KeyLeft || key.Code == tea.KeyRight ||
		key.Code == tea.KeyEnter || key.Code == tea.KeySpace:
		return m.toggleQuickCountdown()
	}
	return nil
}

func (m *Model) quickCountdownValue() string {
	if m.cfg.QuickCountdown == config.QuickCountdownBackground {
		return copy.T(copy.SettingsBackground)
	}
	return copy.T(copy.SettingsOpenTUI)
}

func (m *Model) quickCountdownNote() string {
	if m.cfg.QuickCountdown == config.QuickCountdownBackground {
		return copy.T(copy.SettingsBackgroundNote)
	}
	return copy.T(copy.SettingsOpenTUINote)
}

func (m *Model) toggleQuickCountdown() tea.Cmd {
	if !m.connected {
		m.showToast(copy.T(copy.ErrorOffline))
		return nil
	}
	if !m.quickCountdownSupported {
		m.showToast(copy.T(copy.SettingsUnsupported))
		return nil
	}
	next := config.NextQuickCountdown(m.cfg.QuickCountdown)
	return m.send(protocol.ClientMessage{Type: protocol.TypeSetQuickCountdown, Name: next})
}

func (m *Model) drawSettings(c *canvas.Canvas, base rect) {
	r := m.modalRect(base, 54, 10)
	m.drawOverlay(c, r, copy.T(copy.SettingsTitle))

	x, y := r.x+2, r.y+3
	highlight := canvas.Full(m.pal.Accent, theme.Lerp(m.pal.Panel, m.pal.Accent, 0.15))
	c.Fill(x, y, r.w-4, 1, highlight)
	c.Text(x, y, copy.T(copy.SettingsQuickCountdown), highlight)
	value := fitText(m.quickCountdownValue(), r.w-25)
	c.Text(x+r.w-4-canvas.Width(value), y, value, highlight)
	m.addHit(x, y, r.w-4, 1, hitSettingsRow, 0)

	c.Text(x, y+2, fitText(m.quickCountdownNote(), r.w-4), canvas.Fg(m.pal.Muted))

	hintY := r.y + r.h - 3
	bx := m.drawHelpClose(c, r, hintY)
	if m.toastActive() {
		c.Text(r.x+2, hintY, fitText(m.toast, bx-r.x-4), canvas.Fg(m.pal.Warn))
	} else {
		m.drawHelpHint(c, r.x+2, hintY, bx-r.x-4, copy.T(copy.SettingsHint))
	}
}

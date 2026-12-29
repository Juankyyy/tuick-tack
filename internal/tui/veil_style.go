package tui

import (
	"charm.land/bubbletea/v2"

	"tuick-tack/internal/config"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/copy"
)

var veilStyles = [...]struct {
	id    string
	label copy.Key
}{
	{config.VeilFreeEnds, copy.VeilFreeEnds},
	{config.VeilLowerEcho, copy.VeilLowerEcho},
	{config.VeilSideEmbrace, copy.VeilSideEmbrace},
	{config.VeilDiagonalDrift, copy.VeilDiagonalDrift},
	{config.VeilClassic, copy.VeilClassic},
}

func (m *Model) openVeilStyles() {
	m.modal = modalVeilStyle
	m.veilStyleCursor = 0
	for i, option := range veilStyles {
		if option.id == m.cfg.AuroraVeilStyle {
			m.veilStyleCursor = i
			break
		}
	}
}

func (m *Model) visibleVeilStyle() string {
	if m.modal == modalVeilStyle {
		return veilStyles[m.veilStyleCursor].id
	}
	return m.cfg.AuroraVeilStyle
}

func (m *Model) moveVeilStyle(delta int) {
	m.veilStyleCursor = (m.veilStyleCursor + delta + len(veilStyles)) % len(veilStyles)
}

func (m *Model) handleVeilStyleKey(key tea.Key) tea.Cmd {
	switch key.Code {
	case tea.KeyEscape:
		m.closeModal()
	case tea.KeyLeft, tea.KeyUp:
		m.moveVeilStyle(-1)
	case tea.KeyRight, tea.KeyDown:
		m.moveVeilStyle(1)
	case tea.KeyEnter, tea.KeySpace:
		return m.applyVeilStyle()
	}
	return nil
}

func (m *Model) applyVeilStyle() tea.Cmd {
	style := m.visibleVeilStyle()
	if style == m.cfg.AuroraVeilStyle {
		m.closeModal()
		return nil
	}
	if m.connected && !m.veilStyleSupported {
		m.showToast(copy.T(copy.SettingsUnsupported))
		return nil
	}
	cmd := m.send(protocol.ClientMessage{Type: protocol.TypeSetAuroraVeilStyle, Name: style})
	if cmd != nil {
		m.closeModal()
	}
	return cmd
}

func (m *Model) drawVeilStyles(c *canvas.Canvas, base rect) {
	r := m.modalRect(base, 42, 6)
	r.y = base.y + base.h - r.h - 1
	m.drawOverlay(c, r, copy.T(copy.SettingsSectionTitle, copy.T(copy.VeilStyleTitle)))
	center := r.x + r.w/2
	y := r.y + 2
	style := copy.T(veilStyles[m.veilStyleCursor].label)
	m.drawCenteredIn(c, r.x+4, y, r.w-8, style, canvas.Fg(m.pal.Text))
	const arrowGap = 10
	c.Set(center-arrowGap, y, '‹', canvas.Fg(m.pal.Accent))
	c.Set(center+arrowGap, y, '›', canvas.Fg(m.pal.Accent))
	m.addHit(center-arrowGap-1, y, 3, 1, hitVeilStyleStep, -1)
	m.addHit(center+arrowGap-1, y, 3, 1, hitVeilStyleStep, 1)
	y = r.y + r.h - 2
	back := m.drawOverlayButton(c, r.x+r.w-2, y, copy.T(copy.Back), hitClose)
	apply := m.drawOverlayButton(c, back-1, y, copy.T(copy.Apply), hitVeilStyleApply)
	hint := copy.T(copy.VeilStyleHint)
	if m.toastActive() {
		hint = m.toast
	}
	m.drawHelpHint(c, r.x+2, y, apply-r.x-3, hint)
}

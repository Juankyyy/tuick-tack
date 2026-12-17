package tui

import (
	"fmt"

	"charm.land/bubbletea/v2"

	"tuick-tack/internal/config"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/copy"
	"tuick-tack/internal/tui/theme"
)

type setting int

const (
	settingQuickCountdown setting = iota
	settingStartup
	settingTheme
	settingBackground
	settingReadable
	settingReduceMotion
	settingAdvanced
	settingSound
	settingCompletionNotifications
	settingMiniTimer
)

var settingsRows = [...]struct {
	group copy.Key
	label copy.Key
}{
	{copy.SettingsGeneral, copy.SettingsQuickCountdown},
	{"", copy.TrayStartup},
	{copy.SettingsAppearance, copy.SettingsTheme},
	{"", copy.SettingsBackdrop},
	{"", copy.SettingsReadable},
	{"", copy.SettingsReduceMotion},
	{"", copy.SettingsAdvanced},
	{copy.SettingsAlerts, copy.SoundTitle},
	{"", copy.SettingsCompletionNotifications},
	{copy.SettingsTaskbar, copy.MiniTimerTitle},
}

func (m *Model) openSettings() {
	if m.compact() {
		return
	}
	m.settingsCursor = settingQuickCountdown
	m.modal = modalSettings
}

func (m *Model) reportFocus(focused bool) tea.Cmd {
	if !platformMiniTimer || (m.focusSeq != 0 && m.tuiFocused == focused) {
		return nil
	}
	m.tuiFocused = focused
	m.focusSeq++
	return m.sendFocus()
}

func (m *Model) sendFocus() tea.Cmd {
	if !m.connected || m.client == nil || !m.completionNotificationsSupported {
		return nil
	}
	focused := m.tuiFocused
	return m.send(protocol.ClientMessage{Type: protocol.TypeSetTUIFocus, Enabled: &focused, FocusSeq: m.focusSeq})
}

func settingOnPlatform(row setting) bool {
	switch row {
	case settingStartup, settingAdvanced, settingCompletionNotifications, settingMiniTimer:
		return platformMiniTimer
	}
	return true
}

func (m *Model) moveSetting(delta int) {
	for {
		m.settingsCursor = setting((int(m.settingsCursor) + delta + len(settingsRows)) % len(settingsRows))
		if settingOnPlatform(m.settingsCursor) {
			return
		}
	}
}

// leaveSettingsPanel is also used by the old shortcuts. Only a panel entered
// from Settings returns there, leaving the current settings row selected.
func (m *Model) leaveSettingsPanel() {
	m.modal = modalNone
	if m.settingsChild {
		m.modal = modalSettings
	}
	m.settingsChild = false
}

func (m *Model) settingsPanelExitLabel(standalone copy.Key) string {
	if m.settingsChild {
		return copy.T(copy.Back)
	}
	return copy.T(standalone)
}

func (m *Model) settingsPanelTitle(title copy.Key) string {
	if m.settingsChild {
		return copy.T(copy.SettingsSectionTitle, copy.T(title))
	}
	return copy.T(title)
}

func (m *Model) handleSettingsKey(key tea.Key) tea.Cmd {
	switch {
	case key.Code == tea.KeyEscape || key.Text == ",":
		m.closeModal()
	case key.Code == tea.KeyUp:
		m.moveSetting(-1)
	case key.Code == tea.KeyDown:
		m.moveSetting(1)
	case key.Code == tea.KeyLeft:
		return m.changeSetting(-1, false)
	case key.Code == tea.KeyRight:
		return m.changeSetting(1, false)
	case key.Code == tea.KeyEnter || key.Code == tea.KeySpace:
		return m.changeSetting(1, true)
	}
	return nil
}

func (m *Model) settingUnavailable(row setting) copy.Key {
	switch row {
	case settingQuickCountdown, settingStartup, settingTheme, settingReduceMotion,
		settingAdvanced, settingSound, settingCompletionNotifications, settingMiniTimer:
		if !m.connected {
			return copy.ErrorOffline
		}
	}
	switch row {
	case settingQuickCountdown:
		if !m.quickCountdownSupported {
			return copy.SettingsUnsupported
		}
	case settingStartup:
		if m.startup == nil {
			return copy.SettingsUnsupported
		}
	case settingReduceMotion:
		if !m.reduceMotionSupported {
			return copy.SettingsUnsupported
		}
	case settingAdvanced:
		if !m.windowResetSupported {
			return copy.SettingsUnsupported
		}
	case settingCompletionNotifications:
		if !m.completionNotificationsSupported {
			return copy.SettingsUnsupported
		}
	case settingMiniTimer:
		if !m.miniTimerSupported {
			return copy.SettingsUnsupported
		}
	case settingReadable:
		if !m.noneBackground() {
			return copy.HelpReadableNote
		}
	}
	return ""
}

func (m *Model) changeSetting(delta int, openPanel bool) tea.Cmd {
	if m.settingUnavailable(m.settingsCursor) != "" {
		return nil
	}
	switch m.settingsCursor {
	case settingQuickCountdown:
		next := config.NextQuickCountdown(m.cfg.QuickCountdown)
		return m.send(protocol.ClientMessage{Type: protocol.TypeSetQuickCountdown, Name: next})
	case settingStartup:
		enabled := !*m.startup
		return m.send(protocol.ClientMessage{Type: protocol.TypeSetStartup, Enabled: &enabled})
	case settingTheme:
		if openPanel {
			m.openThemes()
		}
	case settingBackground:
		name := config.NextBackground(m.cfg.Background)
		if delta < 0 {
			for i, candidate := range config.Backgrounds {
				if candidate == m.cfg.Background {
					name = config.Backgrounds[(i-1+len(config.Backgrounds))%len(config.Backgrounds)]
					break
				}
			}
		}
		return m.changeBackground(name)
	case settingReadable:
		return m.toggleReadableText()
	case settingReduceMotion:
		enabled := !m.cfg.ReduceMotion
		return m.send(protocol.ClientMessage{Type: protocol.TypeSetReduceMotion, Enabled: &enabled})
	case settingAdvanced:
		if openPanel {
			m.modal = modalSettingsAdvanced
		}
	case settingSound:
		if openPanel {
			m.openSound()
		}
	case settingCompletionNotifications:
		enabled := !m.cfg.CompletionNotifications
		return m.send(protocol.ClientMessage{Type: protocol.TypeSetCompletionNotifications, Enabled: &enabled})
	case settingMiniTimer:
		if openPanel {
			m.openMiniTimer()
		}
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

func (m *Model) drawSettings(c *canvas.Canvas, base rect) {
	r := m.modalRect(base, 56, 22)
	m.drawOverlay(c, r, copy.T(copy.SettingsTitle))

	x, y, w := r.x+2, r.y+2+(r.h-20)/2, r.w-4
	highlight := canvas.Full(m.pal.Accent, theme.Lerp(m.pal.Panel, m.pal.Accent, 0.15))
	for i, row := range settingsRows {
		id := setting(i)
		if !settingOnPlatform(id) {
			continue
		}
		if row.group != "" {
			c.Text(x, y, copy.T(row.group), canvas.Fg(m.pal.Muted))
			y++
		}
		style := canvas.Fg(m.pal.Text)
		if id == m.settingsCursor {
			c.Fill(x, y, w, 1, highlight)
			style = highlight
		}
		value := m.settingValue(id)
		if m.settingUnavailable(id) != "" {
			if id != settingReadable {
				value = copy.T(copy.SettingsUnavailable)
			}
			if id != m.settingsCursor {
				style = canvas.Fg(m.pal.Muted)
			}
		}
		label := copy.T(row.label)
		c.Text(x+1, y, label, style)
		value = fitText(value, w-canvas.Width(label)-4)
		c.Text(x+w-1-canvas.Width(value), y, value, style)
		m.addHit(x, y, w, 1, hitSettingsRow, i)
		y++
	}

	if note := m.settingsNote(); note != "" {
		c.Text(x, r.y+r.h-4, fitText(note, w), canvas.Fg(m.pal.Muted))
	}
	// Keep the navigation visible even when a command reports an error.
	if m.toastActive() {
		c.Text(x, r.y+r.h-3, fitText(m.toast, w), canvas.Fg(m.pal.Warn))
	}
	m.drawHelpHint(c, x, r.y+r.h-2, w, copy.T(copy.SettingsHint))
	m.drawHelpHint(c, x, r.y+r.h-1, w, copy.T(copy.SettingsCloseHint))
	m.drawHelpClose(c, r, r.y+r.h-1)
}

func (m *Model) settingValue(row setting) string {
	switch row {
	case settingQuickCountdown:
		return m.quickCountdownValue()
	case settingStartup:
		if m.startup != nil {
			return settingOnOff(*m.startup)
		}
	case settingTheme:
		return copy.ThemeLabel(m.cfg.Theme) + " ›"
	case settingBackground:
		return copy.BackgroundName(m.cfg.Background)
	case settingReadable:
		return settingOnOff(m.cfg.ReadableText)
	case settingReduceMotion:
		return settingOnOff(m.cfg.ReduceMotion)
	case settingAdvanced:
		return "›"
	case settingSound:
		return fmt.Sprintf("%s · %d%% ›", settingOnOff(m.cfg.Sound), m.cfg.Volume)
	case settingMiniTimer:
		return settingOnOff(m.cfg.MiniTimer) + " ›"
	case settingCompletionNotifications:
		return settingOnOff(m.cfg.CompletionNotifications)
	}
	return ""
}

func (m *Model) settingsNote() string {
	if unavailable := m.settingUnavailable(m.settingsCursor); unavailable != "" {
		return copy.T(unavailable)
	}
	switch m.settingsCursor {
	case settingQuickCountdown:
		return m.quickCountdownNote()
	case settingStartup:
		return copy.T(copy.SettingsStartupNote)
	case settingCompletionNotifications:
		return copy.T(copy.SettingsCompletionNote)
	case settingReduceMotion:
		return copy.T(copy.SettingsMotionNote)
	}
	return ""
}

func (m *Model) drawSettingsAdvanced(c *canvas.Canvas, base rect) {
	r := m.modalRect(base, 56, 10)
	m.drawOverlay(c, r, copy.T(copy.SettingsAdvancedTitle))
	x, w := r.x+2, r.w-4
	c.Text(x, r.y+3, fitText(copy.T(copy.SettingsWindowResetNote), w), canvas.Fg(m.pal.Text))
	if m.toastActive() {
		c.Text(x, r.y+4, fitText(m.toast, w), canvas.Fg(m.pal.Warn))
	}
	disabled := m.windowResetPending || !m.connected || !m.windowResetSupported
	m.drawButtons(c, r.y+6, x, w, []button{
		{copy.T(copy.SettingsWindowReset), hitResetWindowPlacement, disabled},
		{copy.T(copy.Back), hitClose, false},
	}, hitResetWindowPlacement)
	m.drawHelpHint(c, x, r.y+8, w, copy.T(copy.SettingsAdvancedHint))
}

func settingOnOff(on bool) string {
	if on {
		return copy.T(copy.MiniTimerOn)
	}
	return copy.T(copy.MiniTimerOff)
}

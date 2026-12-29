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
	settingAdvanced
	settingSound
	settingCompletionNotifications
	settingMiniTimer
	settingTrayTooltip
)

type advancedSetting int

const (
	advancedReadable advancedSetting = iota
	advancedReduceMotion
)

var settingsRows = [...]struct {
	group copy.Key
	label copy.Key
}{
	{copy.SettingsGeneral, copy.SettingsQuickCountdown},
	{"", copy.TrayStartup},
	{copy.SettingsAppearance, copy.SettingsTheme},
	{"", copy.SettingsBackdrop},
	{"", copy.SettingsAdvanced},
	{copy.SettingsAlerts, copy.SoundTitle},
	{"", copy.SettingsCompletionNotifications},
	{copy.SettingsTaskbar, copy.MiniTimerTitle},
	{"", copy.SettingsTrayTooltip},
}

var trayTooltipOptions = [...]struct {
	style string
	label copy.Key
}{
	{config.TrayTooltipNone, copy.SettingsTrayTooltipNone},
	{config.TrayTooltipCompact, copy.SettingsTrayTooltipCompact},
	{config.TrayTooltipDetailed, copy.SettingsTrayTooltipDetailed},
}

var advancedRows = [...]copy.Key{
	copy.SettingsReadable,
	copy.SettingsReduceMotion,
}

func (m *Model) openSettings() {
	if m.compact() {
		return
	}
	m.settingsCursor = settingQuickCountdown
	m.modal = modalSettings
}

func (m *Model) openSettingsAdvanced() {
	m.advancedCursor = advancedReadable
	m.modal = modalSettingsAdvanced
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
	case settingStartup, settingCompletionNotifications, settingMiniTimer, settingTrayTooltip:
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

const settingsKey = "c"

func (m *Model) handleSettingsKey(key tea.Key) tea.Cmd {
	switch {
	case key.Code == tea.KeyEscape || key.Text == settingsKey:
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

func (m *Model) handleSettingsAdvancedKey(key tea.Key) tea.Cmd {
	last := advancedSetting(len(advancedRows) - 1)
	switch {
	case key.Code == tea.KeyEscape:
		m.closeModal()
	case key.Code == tea.KeyUp:
		if m.advancedCursor == 0 {
			m.advancedCursor = last
		} else {
			m.advancedCursor--
		}
	case key.Code == tea.KeyDown:
		if m.advancedCursor == last {
			m.advancedCursor = 0
		} else {
			m.advancedCursor++
		}
	case key.Code == tea.KeyLeft || key.Code == tea.KeyRight ||
		key.Code == tea.KeyEnter || key.Code == tea.KeySpace:
		return m.changeAdvancedSetting()
	}
	return nil
}

func (m *Model) settingUnavailable(row setting) copy.Key {
	switch row {
	case settingQuickCountdown, settingStartup, settingTheme, settingSound,
		settingCompletionNotifications, settingMiniTimer, settingTrayTooltip:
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
	case settingCompletionNotifications:
		if !m.completionNotificationsSupported {
			return copy.SettingsUnsupported
		}
	case settingMiniTimer:
		if !m.miniTimerSupported {
			return copy.SettingsUnsupported
		}
	case settingTrayTooltip:
		if !m.trayTooltipSupported {
			return copy.SettingsUnsupported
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
		if openPanel && m.cfg.Background == config.BackgroundAuroraVeil {
			m.openVeilStyles()
			return nil
		}
		return m.changeBackground(m.backgroundStep(delta))
	case settingAdvanced:
		if openPanel {
			m.openSettingsAdvanced()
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
	case settingTrayTooltip:
		index := (m.trayTooltipIndex() + delta + len(trayTooltipOptions)) % len(trayTooltipOptions)
		return m.send(protocol.ClientMessage{Type: protocol.TypeSetTrayTooltip, Name: trayTooltipOptions[index].style})
	}
	return nil
}

func (m *Model) trayTooltipIndex() int {
	for i, option := range trayTooltipOptions {
		if option.style == m.cfg.TrayTooltip {
			return i
		}
	}
	return 0
}

func (m *Model) advancedSettingUnavailable(row advancedSetting) copy.Key {
	switch row {
	case advancedReduceMotion:
		if !m.connected {
			return copy.ErrorOffline
		}
		if !m.reduceMotionSupported {
			return copy.SettingsUnsupported
		}
	}
	return ""
}

func (m *Model) changeAdvancedSetting() tea.Cmd {
	if m.advancedSettingUnavailable(m.advancedCursor) != "" {
		return nil
	}
	switch m.advancedCursor {
	case advancedReadable:
		return m.toggleReadableText()
	case advancedReduceMotion:
		enabled := !m.cfg.ReduceMotion
		return m.send(protocol.ClientMessage{Type: protocol.TypeSetReduceMotion, Enabled: &enabled})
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

type settingsLineKind int

const (
	settingsLineBlank settingsLineKind = iota
	settingsLineGroup
	settingsLineRow
)

type settingsLine struct {
	kind     settingsLineKind
	group    string
	label    string
	value    string
	selected bool
	disabled bool
	action   hitAction
	index    int
}

func (m *Model) settingsLines() []settingsLine {
	lines := make([]settingsLine, 0, len(settingsRows)+4)
	for i, row := range settingsRows {
		id := setting(i)
		if !settingOnPlatform(id) {
			continue
		}
		if row.group != "" {
			if len(lines) > 0 {
				lines = append(lines, settingsLine{kind: settingsLineBlank})
			}
			lines = append(lines, settingsLine{kind: settingsLineGroup, group: copy.T(row.group)})
		}
		unavailable := m.settingUnavailable(id) != ""
		value := m.settingValue(id)
		if unavailable {
			value = copy.T(copy.SettingsUnavailable)
		}
		lines = append(lines, settingsLine{
			kind:     settingsLineRow,
			label:    copy.T(row.label),
			value:    value,
			selected: id == m.settingsCursor,
			disabled: unavailable,
			action:   hitSettingsRow,
			index:    i,
		})
	}
	return lines
}

func (m *Model) advancedLines() []settingsLine {
	lines := []settingsLine{{kind: settingsLineGroup, group: copy.T(copy.SettingsAppearance)}}
	for i, label := range advancedRows {
		id := advancedSetting(i)
		unavailable := m.advancedSettingUnavailable(id) != ""
		value := m.advancedSettingValue(id)
		if unavailable {
			value = copy.T(copy.SettingsUnavailable)
		}
		lines = append(lines, settingsLine{
			kind:     settingsLineRow,
			label:    copy.T(label),
			value:    value,
			selected: id == m.advancedCursor,
			disabled: unavailable,
			action:   hitAdvancedRow,
			index:    i,
		})
	}
	return lines
}

func (m *Model) drawSettings(c *canvas.Canvas, base rect) {
	note, actionHint := m.settingsHelp()
	m.drawSettingsPanel(c, base, 24, copy.T(copy.SettingsTitle),
		m.settingsLines(), note, actionHint, copy.SettingsCloseHint)
}

func (m *Model) drawSettingsAdvanced(c *canvas.Canvas, base rect) {
	note, actionHint := m.advancedHelp()
	m.drawSettingsPanel(c, base, 11, copy.T(copy.SettingsSectionTitle, copy.T(copy.SettingsAdvanced)),
		m.advancedLines(), note, actionHint, copy.SettingsBackHint)
}

func (m *Model) drawSettingsPanel(c *canvas.Canvas, base rect, modalH int, title string,
	lines []settingsLine, note string, actionHint, closeHint copy.Key) {
	r := m.modalRect(base, 72, modalH)
	m.drawOverlay(c, r, title)

	x, w := r.x+2, r.w-4
	right := x + w - 1

	hint := copy.T(copy.SettingsMoveHint)
	if actionHint != "" {
		hint += "  " + copy.T(actionHint)
	}
	closeText := copy.T(closeHint)
	closeWidth := canvas.Width(closeText)
	closeX := x + w - closeWidth
	closeY := r.y + r.h - 2
	hintY := closeY
	hintWidth := closeX - x - 2
	if canvas.Width(hint) > hintWidth {
		hintY--
		hintWidth = w
	}
	noteY := hintY - 1

	top := r.y + 2
	available := noteY - top
	compactLayout := len(lines) >= available
	if compactLayout {
		// Keep the headings and rules; drop group gaps to make room for the footer.
		compact := make([]settingsLine, 0, len(lines))
		for _, line := range lines {
			if line.kind != settingsLineBlank {
				compact = append(compact, line)
			}
		}
		lines = compact
	}
	const labelIndent = 2
	labelX := x + labelIndent
	labelWidth := right - labelX + 1
	highlight := canvas.Full(m.pal.Accent, theme.Lerp(m.pal.Panel, m.pal.Accent, 0.16))
	valueStyle := canvas.Fg(theme.Lerp(m.pal.Text, m.pal.Muted, 0.35))
	groupStyle := canvas.Style{FG: m.pal.Accent2, HasFG: true, Bold: true}
	ruleStyle := canvas.Fg(theme.Lerp(m.pal.Panel, m.pal.Accent2, 0.32))

	if extra := available - len(lines); extra > 0 {
		top += extra / 2
		if !compactLayout && extra >= 2 {
			for col := x; col <= right; col++ {
				c.Set(col, noteY-1, '─', ruleStyle)
			}
		}
	}

	for i, line := range lines {
		y := top + i
		if y >= noteY {
			break
		}
		switch line.kind {
		case settingsLineBlank:
			continue
		case settingsLineGroup:
			group := fitText(line.group, w)
			c.Text(x, y, group, groupStyle)
			for rx := x + canvas.Width(group) + 2; rx < x+w; rx++ {
				c.Set(rx, y, '─', ruleStyle)
			}
		case settingsLineRow:
			labelColor, valueColor := canvas.Fg(m.pal.Text), valueStyle
			if line.selected {
				c.Fill(x, y, w, 1, highlight)
				labelColor = canvas.Full(m.pal.Text, highlight.BG)
				labelColor.Bold = true
				valueColor = canvas.Full(m.pal.Accent, highlight.BG)
				marker := highlight
				marker.Bold = true
				c.Set(x, y, '›', marker)
			}
			if line.disabled {
				labelColor.FG = m.pal.Muted
				valueColor.FG = m.pal.Muted
			}
			value := fitText(line.value, labelWidth-3)
			valueX := right - canvas.Width(value) + 1
			label := fitText(line.label, valueX-labelX-2)
			c.Text(labelX, y, label, labelColor)
			c.Text(valueX, y, value, valueColor)
			m.addHit(x, y, w, 1, line.action, line.index)
			if line.action == hitSettingsRow && setting(line.index) == settingBackground &&
				m.cfg.Background == config.BackgroundAuroraVeil {
				m.addHit(valueX, y, 2, 1, hitBackgroundStep, -1)
				m.addHit(right-3, y, 2, 1, hitBackgroundStep, 1)
			}
		}
	}

	status := note
	statusStyle := canvas.Fg(m.pal.Muted)
	if m.toastActive() {
		status = m.toast
		statusStyle = canvas.Fg(m.pal.Warn)
	}
	if status != "" {
		c.Text(x, noteY, fitText(status, w), statusStyle)
	}
	m.drawHelpHint(c, x, hintY, hintWidth, hint)
	buttonStyle := canvas.Full(m.pal.Accent, theme.Lerp(m.pal.Panel, m.pal.Accent, 0.18))
	c.Fill(closeX, closeY, closeWidth, 1, buttonStyle)
	m.drawHelpHint(c, closeX, closeY, closeWidth, closeText)
	m.addHit(closeX, closeY, closeWidth, 1, hitClose, 0)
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
		if m.cfg.Background == config.BackgroundAuroraVeil {
			return "← " + m.backgroundLabel(m.cfg.Background) + " → ›"
		}
		return m.backgroundLabel(m.cfg.Background)
	case settingAdvanced:
		return "›"
	case settingSound:
		return fmt.Sprintf("%s · %d%% ›", settingOnOff(m.cfg.Sound), m.cfg.Volume)
	case settingCompletionNotifications:
		return settingOnOff(m.cfg.CompletionNotifications)
	case settingMiniTimer:
		return settingOnOff(m.cfg.MiniTimer) + " ›"
	case settingTrayTooltip:
		return copy.T(trayTooltipOptions[m.trayTooltipIndex()].label)
	}
	return ""
}

func (m *Model) advancedSettingValue(row advancedSetting) string {
	switch row {
	case advancedReadable:
		return settingOnOff(m.cfg.ReadableText)
	case advancedReduceMotion:
		return settingOnOff(m.cfg.ReduceMotion)
	}
	return ""
}

func (m *Model) settingsHelp() (note string, actionHint copy.Key) {
	if unavailable := m.settingUnavailable(m.settingsCursor); unavailable != "" {
		return copy.T(unavailable), ""
	}
	switch m.settingsCursor {
	case settingQuickCountdown:
		return m.quickCountdownNote(), copy.SettingsChangeHint
	case settingStartup:
		return copy.T(copy.SettingsStartupNote), copy.SettingsToggleHint
	case settingTheme:
		return copy.T(copy.SettingsThemeNote), copy.SettingsOpenHint
	case settingBackground:
		if m.cfg.Background == config.BackgroundAuroraVeil {
			return copy.T(copy.VeilStyleSettingsNote), copy.SettingsStyleHint
		}
		return copy.T(copy.SettingsBackdropNote), copy.SettingsChangeHint
	case settingAdvanced:
		return copy.T(copy.SettingsAdvancedNote), copy.SettingsOpenHint
	case settingSound:
		return copy.T(copy.SettingsSoundNote), copy.SettingsOpenHint
	case settingCompletionNotifications:
		return copy.T(copy.SettingsCompletionNote), copy.SettingsToggleHint
	case settingMiniTimer:
		return copy.T(copy.SettingsMiniTimerNote), copy.SettingsOpenHint
	case settingTrayTooltip:
		return copy.T(copy.SettingsTrayTooltipNote), copy.SettingsChangeHint
	}
	return "", ""
}

func (m *Model) advancedHelp() (note string, actionHint copy.Key) {
	if unavailable := m.advancedSettingUnavailable(m.advancedCursor); unavailable != "" {
		return copy.T(unavailable), ""
	}
	switch m.advancedCursor {
	case advancedReadable:
		if !m.acrylicBackground() {
			return copy.T(copy.HelpReadableNote, m.backgroundLabel(config.BackgroundAcrylic)), copy.SettingsToggleHint
		}
		return copy.T(copy.SettingsReadableNote), copy.SettingsToggleHint
	case advancedReduceMotion:
		return copy.T(copy.SettingsMotionNote), copy.SettingsToggleHint
	}
	return "", ""
}

func settingOnOff(on bool) string {
	if on {
		return copy.T(copy.MiniTimerOn)
	}
	return copy.T(copy.MiniTimerOff)
}

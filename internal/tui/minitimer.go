package tui

import (
	"image/color"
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
	miniTimerBackgroundRow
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
	m.settingsChild = m.modal == modalSettings
	m.modal = modalMiniTimer
	m.miniTimerRow = miniTimerEnabledRow
	if !m.miniTimerPending {
		m.miniTimerTheme = miniTimerThemeIndex(m.cfg.MiniTimerTheme)
	}
}

func (m *Model) resetMiniTimerTheme() {
	m.miniTimerPending = false
	m.miniTimerSending = false
	m.miniTimerInFlight = ""
	m.miniTimerSeq++
	m.miniTimerAck = 0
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
		m.miniTimerRow = (m.miniTimerRow + delta + miniTimerRows) % miniTimerRows
	case key.Code == tea.KeyLeft || key.Code == tea.KeyRight:
		if m.miniTimerRow == miniTimerThemeRow {
			delta := 1
			if key.Code == tea.KeyLeft {
				delta = -1
			}
			return m.stepMiniTimerTheme(delta)
		}
		return m.changeMiniTimerRow()
	case key.Code == tea.KeyEnter || key.Code == tea.KeySpace:
		return m.changeMiniTimerRow()
	case key.Text == "M":
		return m.toggleMiniTimer()
	}
	return nil
}

func (m *Model) stepMiniTimerTheme(delta int) tea.Cmd {
	if !m.connected || m.client == nil || !m.miniTimerSupported {
		m.showToast(copy.T(copy.ErrorOffline))
		return nil
	}
	if !m.miniTimerConfirm {
		m.showToast(copy.T(copy.MiniTimerUnsupported))
		return nil
	}
	count := len(config.Themes) + 1
	m.miniTimerRow = miniTimerThemeRow
	m.miniTimerTheme = (m.miniTimerTheme + delta + count) % count
	m.miniTimerPending = true
	if m.miniTimerSending {
		return nil
	}
	return m.sendMiniTimerTheme()
}

// Serialize theme writes so rapid key presses cannot arrive out of order.
func (m *Model) sendMiniTimerTheme() tea.Cmd {
	name := m.miniTimerThemeName()
	client := m.client
	m.miniTimerSending = true
	m.miniTimerInFlight = name
	m.miniTimerSeq++
	seq := m.miniTimerSeq
	return func() tea.Msg {
		err := client.Send(protocol.ClientMessage{
			Type: protocol.TypeSetMiniTimer, RequestSeq: seq, MiniTimer: &protocol.MiniTimerPatch{Theme: &name},
		})
		return miniTimerThemeSentMsg{name: name, err: err, seq: seq}
	}
}

func (m *Model) miniTimerThemeSent(msg miniTimerThemeSentMsg) tea.Cmd {
	if !m.miniTimerSending || msg.seq != m.miniTimerSeq {
		return nil
	}
	m.miniTimerSending = false
	if msg.err != nil || !m.connected || m.client == nil {
		m.resetMiniTimerTheme()
		m.miniTimerQuit = false
		m.showToast(copy.T(copy.DaemonLost))
		return nil
	}
	if m.miniTimerPending && msg.name != m.miniTimerThemeName() {
		return m.sendMiniTimerTheme()
	}
	if m.miniTimerAck == msg.seq {
		return m.finishMiniTimerTheme()
	}
	return nil
}

func (m *Model) confirmMiniTimerTheme(msg protocol.ConfigMessage) tea.Cmd {
	if !m.miniTimerPending {
		return nil
	}
	if m.miniTimerConfirm {
		if msg.RequestSeq != m.miniTimerSeq || msg.RequestSeq == 0 {
			return nil
		}
		if msg.RequestFailed {
			if m.miniTimerInFlight != m.miniTimerThemeName() {
				// A newer selection still needs to be sent when this write finishes.
				return nil
			}
			m.resetMiniTimerTheme()
			m.miniTimerQuit = false
			return nil
		}
		m.miniTimerAck = msg.RequestSeq
		if m.miniTimerSending {
			return nil
		}
	} else {
		return nil
	}
	return m.finishMiniTimerTheme()
}

func (m *Model) finishMiniTimerTheme() tea.Cmd {
	if m.cfg.MiniTimerTheme != m.miniTimerThemeName() {
		// Another client changed the theme after this request was processed.
		m.resetMiniTimerTheme()
		m.miniTimerQuit = false
		m.showToast(copy.T(copy.MiniTimerChangedElsewhere))
		return nil
	}
	m.miniTimerPending = false
	if !m.miniTimerQuit {
		return nil
	}
	all := m.miniTimerQuitAll
	m.miniTimerQuit = false
	if all {
		return m.quitAll()
	}
	m.Close()
	return tea.Quit
}

func (m *Model) deferMiniTimerQuit(all bool) tea.Cmd {
	m.miniTimerQuit = true
	m.miniTimerQuitAll = all
	m.miniTimerQuitSeq++
	seq := m.miniTimerQuitSeq
	m.showToast(copy.T(copy.MiniTimerSaving))
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg {
		return miniTimerQuitTimeoutMsg{seq: seq}
	})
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
	case miniTimerBackgroundRow:
		if !m.miniTimerBackgroundSupported {
			return nil
		}
		background := config.MiniTimerBackgroundAcrylic
		if m.cfg.MiniTimerBackground == config.MiniTimerBackgroundAcrylic {
			background = config.MiniTimerBackgroundSolid
		}
		return m.send(protocol.ClientMessage{
			Type: protocol.TypeSetMiniTimer, MiniTimer: &protocol.MiniTimerPatch{Background: &background},
		})
	case miniTimerThemeRow:
		return m.stepMiniTimerTheme(1)
	}
	return nil
}

func (m *Model) drawMiniTimer(c *canvas.Canvas, base rect) {
	r := m.modalRect(base, 62, 20)
	m.drawOverlay(c, r, m.settingsPanelTitle(copy.MiniTimerTitle))

	settings := m.cfg.MiniTimerSettings()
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
	backgroundLabel := copy.MiniTimerBackgroundNA
	if m.miniTimerBackgroundSupported {
		backgroundLabel = copy.MiniTimerSolid
		if settings.Background == config.MiniTimerBackgroundAcrylic {
			backgroundLabel = copy.MiniTimerAcrylic
		}
	}

	rows := [...]struct {
		label copy.Key
		value string
	}{
		{copy.MiniTimerEnabled, settingOnOff(settings.Enabled)},
		{copy.MiniTimerDisplay, display},
		{copy.MiniTimerFullscreen, settingOnOff(settings.AllowFullscreen)},
		{copy.MiniTimerBackground, copy.T(backgroundLabel)},
		{copy.MiniTimerTheme, themeLabel},
	}
	for i, row := range rows {
		x, y := r.x+2, r.y+2+i
		style := canvas.Fg(m.pal.Text)
		valueStyle := canvas.Fg(theme.Lerp(m.pal.Text, m.pal.Muted, 0.35))
		if i == m.miniTimerRow {
			style = canvas.Full(m.pal.Accent, theme.Lerp(m.pal.Panel, m.pal.Accent, 0.15))
			c.Fill(x, y, r.w-4, 1, style)
			c.Set(x, y, '›', style)
			valueStyle = style
		}
		disabled := (i == miniTimerBackgroundRow && !m.miniTimerBackgroundSupported) ||
			(i == miniTimerThemeRow && !m.miniTimerConfirm)
		if disabled {
			style.FG, valueStyle.FG = m.pal.Muted, m.pal.Muted
		}
		label := copy.T(row.label)
		c.Text(x+2, y, label, style)
		m.addHit(x, y, r.w-4, 1, hitMiniTimerRow, i)
		right := x + r.w - 4
		valueWidth := minInt(19, right-(x+2)-canvas.Width(label)-9)
		value := fitText(row.value, valueWidth)
		const stepWidth = 3
		right -= stepWidth
		prev := right - valueWidth - stepWidth - 2
		arrowStyle := canvas.Fg(m.pal.Accent)
		if disabled {
			arrowStyle = canvas.Fg(m.pal.Muted)
		} else {
			// Register step hits after the row so arrows take precedence.
			if i == miniTimerThemeRow {
				m.addHit(prev, y, stepWidth, 1, hitMiniTimerThemeStep, -1)
				m.addHit(right, y, stepWidth, 1, hitMiniTimerThemeStep, 1)
			} else {
				m.addHit(prev, y, stepWidth, 1, hitMiniTimerStep, i)
				m.addHit(right, y, stepWidth, 1, hitMiniTimerStep, i)
			}
		}
		c.Text(prev, y, "[‹]", arrowStyle)
		c.Text(right, y, "[›]", arrowStyle)
		c.Text(prev+stepWidth+1+(valueWidth-canvas.Width(value))/2, y, value, valueStyle)
	}

	c.Text(r.x+2, r.y+7, copy.T(copy.MiniTimerPreviewTitle), canvas.Fg(m.pal.Accent2))
	pal := theme.Get(name)
	preview := minitimer.Render(engine.State{
		Status: engine.Running, Duration: 5 * time.Minute, Remaining: 3*time.Minute + 24*time.Second,
	}, pal, 0)
	panel := pal.Panel
	if settings.Background == config.MiniTimerBackgroundAcrylic {
		panel = miniTimerAcrylicSample
	}
	drawMiniTimerPreview(c, r.x+(r.w-preview.W)/2, r.y+9, preview, pal.Border, panel)

	notes := [...]copy.Key{
		copy.MiniTimerEnabledNote, copy.MiniTimerDisplayNote, copy.MiniTimerFullscreenNote,
		copy.MiniTimerBackgroundNote, copy.MiniTimerThemeNote,
	}
	note := copy.T(notes[m.miniTimerRow])
	if m.miniTimerRow == miniTimerDisplayRow && settings.PrimaryOnly {
		note = copy.T(copy.MiniTimerPrimaryNote)
	}
	if m.miniTimerRow == miniTimerThemeRow && !m.miniTimerConfirm {
		note = copy.T(copy.MiniTimerUnsupported)
	} else if m.miniTimerRow == miniTimerBackgroundRow && !m.miniTimerBackgroundSupported {
		note = copy.T(copy.SettingsUnsupported)
	}
	if m.toastActive() {
		note = m.toast
	}
	c.Text(r.x+2, r.y+r.h-4, fitText(note, r.w-4), canvas.Fg(m.pal.Muted))
	y := r.y + r.h - 2
	bx := m.drawOverlayButton(c, r.x+r.w-2, y, m.settingsPanelExitLabel(copy.Close), hitClose)
	m.drawHelpHint(c, r.x+2, y, bx-r.x-4, copy.T(copy.MiniTimerHint))
}

// Use a neutral swatch in place of the desktop backdrop.
var miniTimerAcrylicSample = color.RGBA{R: 48, G: 48, B: 48, A: 255}

func drawMiniTimerPreview(c *canvas.Canvas, x, y int, pixels *canvas.Canvas, border, panel color.RGBA) {
	c.Box(x-1, y-1, pixels.W+2, (pixels.H+1)/2+2, border, panel)
	for row := 0; row < pixels.H; row += 2 {
		for col := 0; col < pixels.W; col++ {
			top := miniTimerPixelColor(pixels.At(col, row), panel)
			bottom := miniTimerPixelColor(pixels.At(col, row+1), panel)
			// Two square widget pixels fit into one tall terminal cell.
			if top == bottom {
				c.Set(x+col, y+row/2, ' ', canvas.Bg(top))
			} else {
				c.Set(x+col, y+row/2, '▀', canvas.Full(top, bottom))
			}
		}
	}
}

func miniTimerPixelColor(pixel canvas.Cell, panel color.RGBA) color.RGBA {
	// Match the native widget, which paints foreground over background.
	if pixel.HasFG {
		return pixel.FG
	}
	if pixel.HasBG {
		return pixel.BG
	}
	return panel
}

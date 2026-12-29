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
	r := m.modalRect(base, 54, 19)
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
		x, y := r.x+2, r.y+3+i
		style := canvas.Fg(m.pal.Text)
		if i == m.miniTimerRow {
			style = canvas.Full(m.pal.Accent, theme.Lerp(m.pal.Panel, m.pal.Accent, 0.15))
			c.Fill(x, y, r.w-4, 1, style)
		}
		c.Text(x, y, copy.T(row.label), style)
		m.addHit(x, y, r.w-4, 1, hitMiniTimerRow, i)
		right := x + r.w - 4
		valueWidth := r.w - 25
		value := fitText(row.value, valueWidth)
		if i == miniTimerThemeRow {
			const stepWidth = 3
			right -= stepWidth
			prev := right - valueWidth - stepWidth - 2
			// Register the step buttons after the row so their hits win.
			m.addHit(prev, y, stepWidth, 1, hitMiniTimerThemeStep, -1)
			m.addHit(right, y, stepWidth, 1, hitMiniTimerThemeStep, 1)
			c.Text(prev, y, "[‹]", canvas.Fg(m.pal.Accent))
			c.Text(right, y, "[›]", canvas.Fg(m.pal.Accent))
			c.Text(prev+stepWidth+1+(valueWidth-canvas.Width(value))/2, y, value, style)
		} else {
			c.Text(right-canvas.Width(value), y, value, style)
		}
	}

	pal := theme.Get(name)
	preview := minitimer.Render(engine.State{
		Status: engine.Running, Duration: 5 * time.Minute, Remaining: 3*time.Minute + 24*time.Second,
	}, pal, 0)
	panel := pal.Panel
	if settings.Background == config.MiniTimerBackgroundAcrylic {
		panel = miniTimerAcrylicSample
	}
	drawMiniTimerPreview(c, r.x+(r.w-preview.W)/2, r.y+10, preview, pal.Border, panel)

	hint := copy.MiniTimerHint
	if m.miniTimerRow == miniTimerThemeRow {
		hint = copy.MiniTimerThemeHint
	}
	y := r.y + r.h - 2
	bx := m.drawOverlayButton(c, r.x+r.w-2, y, m.settingsPanelExitLabel(copy.Close), hitClose)
	if m.miniTimerPreview {
		bx = m.drawOverlayButton(c, bx-2, y, copy.T(copy.Apply), hitMiniTimerThemeApply)
		hint = copy.MiniTimerApplyHint
	}
	if m.toastActive() {
		c.Text(r.x+2, y, fitText(m.toast, bx-r.x-4), canvas.Fg(m.pal.Warn))
	} else {
		m.drawHelpHint(c, r.x+2, y, bx-r.x-4, copy.T(hint))
	}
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

package tray

import (
	"strings"

	"fyne.io/systray"

	"tuick-tack/internal/config"
	"tuick-tack/internal/duration"
	"tuick-tack/internal/engine"
	"tuick-tack/internal/tui/copy"
)

const compactTrayMenu = true

// initTray wires the left-click action. The Windows systray supports a tap
// callback, so a click on the icon opens the TUI directly.
func initTray(actions Actions) {
	systray.SetOnTapped(actions.OpenTUI)
	var popup *roundedPopup
	menuOpen := false
	systray.SetOnSecondaryTapped(func() {
		// TrackPopupMenuEx pumps messages on the tray thread.
		if menuOpen {
			return
		}
		menuOpen = true
		defer func() { menuOpen = false }()
		if popup != nil {
			popup.close()
		}
		state := actions.Snapshot()
		menu := windowsMenu(actions, state, actions.Config().Presets)
		var action func()
		popup, action = showWindowsMenu(menu, state.Status, actions.Snapshot)
		if action != nil {
			go action()
		}
	})
}

func windowsMenu(actions Actions, st engine.State, presets []config.Preset) []popupItem {
	controls := compactMenuControls(st.Status, len(presets) > 0)
	var items []popupItem
	if heading := windowsCountdownStatus(st); heading != "" {
		items = append(items, popupItem{label: heading, heading: true}, popupItem{})
	}
	if controls.start {
		start := popupItem{label: copy.T(copy.TrayStart)}
		for _, preset := range presets {
			start.children = append(start.children, popupItem{
				label: presetMenuLabel(preset), action: func() { actions.StartPreset(preset) },
			})
		}
		items = append(items, start)
	}
	if controls.pause {
		items = append(items, popupItem{label: copy.T(copy.TrayPause), action: actions.TogglePause})
	}
	if controls.resume {
		items = append(items, popupItem{label: copy.T(copy.TrayResume), action: actions.TogglePause})
	}
	if controls.stop {
		items = append(items, popupItem{label: copy.T(copy.TrayStop), action: actions.Stop})
	}
	if controls.dismiss {
		items = append(items, popupItem{label: copy.T(copy.TrayDismiss), action: actions.Dismiss})
	}
	return append(items,
		popupItem{label: copy.T(copy.TrayOpen), action: actions.OpenTUI},
		popupItem{}, // Separator before Quit.
		popupItem{label: copy.T(copy.TrayQuit), action: actions.Quit},
	)
}

func windowsCountdownStatus(st engine.State) string {
	var key copy.Key
	switch st.Status {
	case engine.Running:
		key = copy.TrayRemainingStatus
	case engine.Paused:
		key = copy.TrayPausedStatus
	default:
		return ""
	}
	text := copy.T(key, duration.Format(st.Remaining))
	if label := strings.TrimSpace(st.Label); label != "" {
		return copy.T(copy.TrayNamedStatus, label, text)
	}
	return text
}

// setMenuBarTitle is macOS-only; the notification area has no title text.
func setMenuBarTitle(string) {}

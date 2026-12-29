package daemon

import (
	"errors"

	"tuick-tack/internal/config"
	"tuick-tack/internal/ipc"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/tui/copy"
)

func (d *Daemon) setAuroraVeilStyle(c *ipc.Session, style string) {
	if !config.ValidVeilStyle(style) {
		if c != nil {
			c.Send(protocol.NewError(protocol.CodeInvalidBackground, "unknown Aurora Veil style"))
		}
		return
	}
	d.configMu.Lock()
	defer d.configMu.Unlock()
	cfg := d.Config()
	if cfg.AuroraVeilStyle != style {
		cfg.AuroraVeilStyle = style
		d.commitConfig(c, cfg)
	}
}

func (d *Daemon) setTrayTooltip(c *ipc.Session, style string) {
	if !supportsWindowsSettings || !config.ValidTrayTooltip(style) {
		if c != nil {
			c.Send(protocol.NewError(protocol.CodeInvalidCommand, "unsupported tray tooltip style"))
		}
		return
	}
	d.configMu.Lock()
	defer d.configMu.Unlock()
	cfg := d.Config()
	if cfg.TrayTooltip != style {
		cfg.TrayTooltip = style
		d.commitConfig(c, cfg)
	}
}

// The Windows leaf supplies the native completion notifier.
var nativeCompletionNotifier func(pipe, label string, focusKnown bool) error

// StartupSetting supplies the IPC handshake with the live registry preference.
// The startup state is not stored in config.json.
func (d *Daemon) StartupSetting() *bool {
	if !supportsWindowsSettings || d.exePath == "" || d.writeAutostart == nil {
		return nil
	}
	enabled := d.AutostartEnabled()
	return &enabled
}

func (d *Daemon) setAutostartLocked(c *ipc.Session, enabled bool) {
	if enabled == d.AutostartEnabled() {
		return
	}
	var err error
	if d.exePath == "" || d.writeAutostart == nil {
		err = errors.New("executable path unavailable")
	} else {
		err = d.writeAutostart(d.exePath, enabled)
	}
	if err != nil {
		d.logger.Printf("autostart: %v", err)
		if c != nil {
			c.Send(protocol.NewError(protocol.CodeConfigWrite, copy.T(copy.SettingsStartupFailed)))
		}
		return
	}
	d.mu.Lock()
	d.autostart = enabled
	d.mu.Unlock()
	if supportsWindowsSettings && d.server != nil {
		d.server.Broadcast(protocol.StartupMessage{Type: protocol.TypeStartup, Enabled: enabled})
	}
	if d.tray != nil {
		d.tray.Refresh()
	}
}

func (d *Daemon) setPresentationPreference(c *ipc.Session, kind string, enabled bool) {
	d.configMu.Lock()
	defer d.configMu.Unlock()
	cfg := d.Config()
	switch kind {
	case protocol.TypeSetReduceMotion:
		if cfg.ReduceMotion == enabled {
			return
		}
		cfg.ReduceMotion = enabled
	case protocol.TypeSetCompletionNotifications:
		if !supportsWindowsSettings || cfg.CompletionNotifications == enabled {
			return
		}
		cfg.CompletionNotifications = enabled
	}
	d.commitConfig(c, cfg)
}

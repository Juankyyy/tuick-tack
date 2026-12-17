package daemon

import (
	"errors"

	"tuick-tack/internal/config"
	"tuick-tack/internal/ipc"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/tui/copy"
)

// The Windows leaf supplies the native completion notifier.
var nativeCompletionNotifier func(pipe, label string, focusKnown bool) error

// WindowPlacementSnapshot binds an IPC connection to the generation of the
// geometry in its handshake. A later reset invalidates saves from older pipes.
func (d *Daemon) WindowPlacementSnapshot() (config.Config, uint64) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.cfg.Copy(), d.windowGeneration
}

// StartupSetting supplies the IPC handshake with the live registry preference.
// The startup state is not stored in config.json.
func (d *Daemon) StartupSetting() *bool {
	if !supportsWindowPlacement || d.exePath == "" || d.writeAutostart == nil {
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
	if supportsWindowPlacement && d.server != nil {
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
		if !supportsWindowPlacement || cfg.CompletionNotifications == enabled {
			return
		}
		cfg.CompletionNotifications = enabled
	}
	d.commitConfig(c, cfg)
}

func (d *Daemon) resetWindowPlacement() (uint64, bool) {
	d.configMu.Lock()
	defer d.configMu.Unlock()
	cfg := d.Config()
	if cfg.WindowWidth != 0 || cfg.WindowHeight != 0 || cfg.WindowPosition != nil {
		cfg.WindowWidth, cfg.WindowHeight, cfg.WindowPosition = 0, 0, nil
		if err := d.store.Save(cfg); err != nil {
			d.logger.Printf("reset window placement: %v", err)
			return 0, false
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cfg = cfg
	d.windowGeneration++
	return d.windowGeneration, true
}

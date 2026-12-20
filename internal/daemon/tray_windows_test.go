package daemon

import (
	"testing"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
)

func TestTrayActionsPreserveActiveCountdown(t *testing.T) {
	cfg := config.Default()
	cfg.Sound = false
	d, _, _, _ := newQuickTestDaemon(t, cfg)

	d.StartPreset(cfg.Presets[0])
	if st := d.Snapshot(); st.Status != engine.Running || st.PresetID != cfg.Presets[0].ID {
		t.Fatalf("Start from idle: %+v", st)
	}
	for _, status := range []engine.Status{engine.Running, engine.Paused} {
		before := d.Snapshot()
		if before.Status != status {
			t.Fatalf("status = %s, want %s", before.Status, status)
		}
		d.StartPreset(cfg.Presets[1])
		d.Dismiss()
		if after := d.Snapshot(); after != before {
			t.Fatalf("tray actions changed an active countdown: before=%+v after=%+v", before, after)
		}
		if status == engine.Running {
			d.TogglePause()
		}
	}
}

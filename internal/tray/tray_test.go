package tray

import (
	"testing"
	"time"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
)

func TestPresetMenuLabel(t *testing.T) {
	tests := []struct {
		preset config.Preset
		want   string
	}{
		{config.Preset{Label: "5 min", Seconds: 300}, "5 min"},
		{config.Preset{Label: "Focus", Seconds: 1500}, "Focus · 25 min"},
		{config.Preset{Label: "", Seconds: 90}, "1:30"},
		{config.Preset{Label: "  Deep work  ", Seconds: 5400}, "Deep work · 1h 30m"},
	}
	for _, tt := range tests {
		if got := presetMenuLabel(tt.preset); got != tt.want {
			t.Errorf("presetMenuLabel(%+v) = %q, want %q", tt.preset, got, tt.want)
		}
	}
}

func TestSamePresets(t *testing.T) {
	a := []config.Preset{{ID: "a", Label: "A", Seconds: 60}}
	if !samePresets(a, append([]config.Preset(nil), a...)) {
		t.Fatal("equal slices should match")
	}
	if samePresets(a, nil) {
		t.Fatal("different lengths should not match")
	}
	b := append([]config.Preset(nil), a...)
	b[0].Seconds = 61
	if samePresets(a, b) {
		t.Fatal("different values should not match")
	}
}

func TestStatusText(t *testing.T) {
	tests := []struct {
		state   engine.State
		menu    string
		tooltip string
	}{
		{engine.State{Status: engine.Idle}, "Tuick-Tack · ready", "Tuick-Tack · ready"},
		{engine.State{Status: engine.Running, Remaining: 4*time.Minute + 32*time.Second, Label: "5 min"},
			"Tuick-Tack · 04:32 remaining", "Tuick-Tack · 04:32 remaining (5 min)"},
		{engine.State{Status: engine.Paused, Remaining: 90 * time.Second, Label: "Focus"},
			"Tuick-Tack · 01:30 paused", "Tuick-Tack · 01:30 paused (Focus)"},
		{engine.State{Status: engine.Finished}, "Tuick-Tack · time's up!", "Tuick-Tack · time's up!"},
	}
	for _, tt := range tests {
		menu, tooltip := statusText(tt.state)
		if menu != tt.menu || tooltip != tt.tooltip {
			t.Errorf("statusText(%+v) = %q, %q; want %q, %q",
				tt.state, menu, tooltip, tt.menu, tt.tooltip)
		}
	}
}

func TestCompactMenuControls(t *testing.T) {
	tests := []struct {
		status     engine.Status
		hasPresets bool
		want       menuControls
	}{
		{engine.Idle, true, menuControls{start: true}},
		{engine.Idle, false, menuControls{}},
		{engine.Running, true, menuControls{pause: true, stop: true}},
		{engine.Paused, true, menuControls{resume: true, stop: true}},
		{engine.Finished, true, menuControls{start: true, dismiss: true}},
		{engine.Finished, false, menuControls{dismiss: true}},
	}
	for _, tt := range tests {
		if got := compactMenuControls(tt.status, tt.hasPresets); got != tt.want {
			t.Errorf("compactMenuControls(%q, %t) = %+v, want %+v", tt.status, tt.hasPresets, got, tt.want)
		}
	}
}

func TestUpdateMenuLabel(t *testing.T) {
	if got, want := updateMenuLabel("v0.2.0"), "Update available: v0.2.0"; got != want {
		t.Fatalf("updateMenuLabel = %q, want %q", got, want)
	}
}

func TestUpdateCheckMenu(t *testing.T) {
	tests := []struct {
		state   string
		current string
		label   string
		enabled bool
	}{
		{"idle", "v0.1.2", "Check for updates", true},
		{"", "v0.1.2", "Check for updates", true},
		{"checking", "v0.1.2", "Checking for updates…", false},
		{"up_to_date", "v0.1.2", "Up to date (v0.1.2)", true},
		{"failed", "v0.1.2", "Update check failed", true},
	}
	for _, tt := range tests {
		label, enabled := updateCheckMenu(tt.state, tt.current)
		if label != tt.label || enabled != tt.enabled {
			t.Errorf("updateCheckMenu(%q, %q) = %q, %v; want %q, %v",
				tt.state, tt.current, label, enabled, tt.label, tt.enabled)
		}
	}
}

func TestVolumeLevels(t *testing.T) {
	if len(volumeLevels) == 0 || volumeLevels[0] != config.MinVolume ||
		volumeLevels[len(volumeLevels)-1] != config.MaxVolume {
		t.Fatalf("volume levels do not cover the full range: %v", volumeLevels)
	}
	for i := 1; i < len(volumeLevels); i++ {
		if volumeLevels[i] <= volumeLevels[i-1] {
			t.Fatalf("volume levels are not ascending: %v", volumeLevels)
		}
	}
}

func TestMenuBarTitle(t *testing.T) {
	tests := []struct {
		state engine.State
		want  string
	}{
		{engine.State{Status: engine.Idle}, ""},
		{engine.State{Status: engine.Running, Remaining: 4*time.Minute + 32*time.Second}, "04:32"},
		{engine.State{Status: engine.Paused, Remaining: 90 * time.Second}, "01:30"},
		{engine.State{Status: engine.Finished}, ""},
	}
	for _, tt := range tests {
		if got := menuBarTitle(tt.state); got != tt.want {
			t.Errorf("menuBarTitle(%+v) = %q, want %q", tt.state, got, tt.want)
		}
	}
}

func TestIconFor(t *testing.T) {
	for _, st := range []engine.Status{engine.Idle, engine.Running, engine.Paused, engine.Finished} {
		if len(iconFor(st)) == 0 {
			t.Errorf("iconFor(%s) is empty", st)
		}
	}
}

func TestFinishedIconWindow(t *testing.T) {
	start := time.Date(2026, time.November, 27, 12, 0, 0, 0, time.UTC)
	finished := engine.State{Status: engine.Finished, FinishSeq: 1}

	var w finishedIconWindow
	if got := w.iconStatus(finished, start); got != engine.Finished {
		t.Fatalf("first observation = %s, want finished", got)
	}
	if got := w.iconStatus(finished, start.Add(finishedIconHold-time.Millisecond)); got != engine.Finished {
		t.Errorf("before hold = %s, want finished", got)
	}
	if got := w.iconStatus(finished, start.Add(finishedIconHold)); got != engine.Idle {
		t.Errorf("at hold = %s, want idle", got)
	}

	// Only a new FinishSeq restarts the window; the same finish stays expired.
	if got := w.iconStatus(finished, start.Add(2*time.Minute)); got != engine.Idle {
		t.Errorf("same finish later = %s, want idle", got)
	}
	next := engine.State{Status: engine.Finished, FinishSeq: 2}
	if got := w.iconStatus(next, start.Add(2*time.Minute)); got != engine.Finished {
		t.Errorf("new FinishSeq = %s, want finished", got)
	}
	if got := w.iconStatus(next, start.Add(2*time.Minute+finishedIconHold-time.Second)); got != engine.Finished {
		t.Errorf("new FinishSeq before hold = %s, want finished", got)
	}
	if got := w.iconStatus(next, start.Add(2*time.Minute+finishedIconHold)); got != engine.Idle {
		t.Errorf("new FinishSeq at hold = %s, want idle", got)
	}

	// Leaving finished clears the window so a later finish starts fresh.
	if got := w.iconStatus(engine.State{Status: engine.Running}, start.Add(10*time.Minute)); got != engine.Running {
		t.Errorf("running = %s, want running", got)
	}
	if got := w.iconStatus(finished, start.Add(10*time.Minute)); got != engine.Finished {
		t.Errorf("finish after running = %s, want finished", got)
	}
}

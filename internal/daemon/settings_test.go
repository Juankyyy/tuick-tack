package daemon

import (
	"testing"
	"time"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
	"tuick-tack/internal/ipc"
	"tuick-tack/internal/protocol"
)

func TestSettingsSync(t *testing.T) {
	if !supportsWindowsSettings {
		t.Skip("Windows startup and notification settings")
	}
	cfg := config.Default()
	d, store, _, pipe := newQuickTestDaemon(t, cfg)
	d.exePath = "test.exe"
	d.writeAutostart = func(string, bool) error { return nil }
	client, hello, err := ipc.Dial(pipe)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if hello.Startup == nil || *hello.Startup {
		t.Fatalf("unexpected startup capability: %+v", hello)
	}
	if err := client.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	read := func() protocol.ServerMessage {
		t.Helper()
		msg, err := client.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		return msg
	}
	send := func(msg protocol.ClientMessage) {
		t.Helper()
		if err := client.Send(msg); err != nil {
			t.Fatal(err)
		}
	}
	read() // initial countdown
	d.ToggleAutostart()
	if msg, ok := read().(protocol.StartupMessage); !ok || !msg.Enabled {
		t.Fatalf("tray startup change was not broadcast: %+v", msg)
	}
	off := false
	send(protocol.ClientMessage{Type: protocol.TypeSetStartup, Enabled: &off})
	if msg, ok := read().(protocol.StartupMessage); !ok || msg.Enabled || d.AutostartEnabled() {
		t.Fatalf("startup change from Settings was not applied: %+v", msg)
	}
	on := true
	send(protocol.ClientMessage{Type: protocol.TypeSetTUIFocus, Enabled: &on, FocusSeq: 2})
	send(protocol.ClientMessage{Type: protocol.TypeSetTUIFocus, Enabled: &off, FocusSeq: 1})
	send(protocol.ClientMessage{Type: protocol.TypeGetState})
	read()
	if focused, known := d.server.TUIFocus(); !focused || !known {
		t.Fatal("an older blur event replaced the focused state")
	}
	send(protocol.ClientMessage{Type: protocol.TypeSetTUIFocus, Enabled: &off, FocusSeq: 3})
	send(protocol.ClientMessage{Type: protocol.TypeGetState})
	read()
	if focused, known := d.server.TUIFocus(); focused || !known {
		t.Fatal("latest blur event was not applied")
	}
	send(protocol.ClientMessage{Type: protocol.TypeSetReduceMotion, Enabled: &on})
	if msg, ok := read().(protocol.ConfigMessage); !ok || msg.ReduceMotion == nil || !*msg.ReduceMotion {
		t.Fatalf("reduce motion was not broadcast: %+v", msg)
	}
	send(protocol.ClientMessage{Type: protocol.TypeSetCompletionNotifications, Enabled: &on})
	if msg, ok := read().(protocol.ConfigMessage); !ok || msg.CompletionNotifications == nil || !*msg.CompletionNotifications {
		t.Fatalf("completion notifications were not broadcast: %+v", msg)
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !saved.ReduceMotion || !saved.CompletionNotifications || len(saved.Presets) != len(cfg.Presets) {
		t.Fatalf("unexpected saved preferences: %+v", saved)
	}
}

func TestCompletionNotificationWorksWithSoundMuted(t *testing.T) {
	cfg := config.Default()
	cfg.Sound = false
	cfg.CompletionNotifications = true
	d, _, _, _ := newQuickTestDaemon(t, cfg)
	got := make(chan string, 1)
	d.completionNotifier = func(_, label string, _ bool) error {
		got <- label
		return nil
	}
	d.publish(engine.State{Status: engine.Finished, Label: "Focus"}, engine.Running)
	select {
	case label := <-got:
		if label != "Focus" {
			t.Fatalf("notification label = %q", label)
		}
	case <-time.After(time.Second):
		t.Fatal("muting sound suppressed the completion notification")
	}
}

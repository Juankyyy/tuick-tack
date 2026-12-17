package daemon

import (
	"testing"
	"time"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
	"tuick-tack/internal/ipc"
	"tuick-tack/internal/protocol"
)

func TestSettingsSyncAndWindowReset(t *testing.T) {
	if !supportsWindowPlacement {
		t.Skip("Windows startup and window settings")
	}
	cfg := config.Default()
	cfg.WindowWidth, cfg.WindowHeight = 100, 30
	cfg.WindowPosition = &config.WindowPosition{X: 20, Y: 50}
	d, store, _, pipe := newQuickTestDaemon(t, cfg)
	d.exePath = "test.exe"
	d.writeAutostart = func(string, bool) error { return nil }
	client, hello, err := ipc.Dial(pipe)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if hello.Startup == nil || *hello.Startup || hello.Window == nil || !hello.Window.CanReset {
		t.Fatalf("unexpected startup or window capability: %+v", hello)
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
	send(protocol.ClientMessage{Type: protocol.TypeResetWindowPlacement})
	if msg, ok := read().(protocol.WindowPlacementResetMessage); !ok || !msg.OK || msg.Stale {
		t.Fatalf("reset did not succeed: %+v", msg)
	}
	if msg, ok := read().(protocol.WindowPlacementResetMessage); !ok || !msg.Stale || msg.Generation == hello.Window.Generation {
		t.Fatalf("new placement generation was not broadcast: %+v", msg)
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if saved.WindowWidth != 0 || saved.WindowHeight != 0 || saved.WindowPosition != nil ||
		!saved.ReduceMotion || !saved.CompletionNotifications || len(saved.Presets) != len(cfg.Presets) {
		t.Fatalf("unexpected preferences after reset: %+v", saved)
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

type delayedWindowBackend struct {
	*Daemon
	started, release, done chan struct{}
	delay                  func(protocol.ClientMessage) bool
}

func (b *delayedWindowBackend) Command(c *ipc.Session, msg protocol.ClientMessage) {
	if b.delay(msg) {
		close(b.started)
		<-b.release
		defer close(b.done)
	}
	b.Daemon.Command(c, msg)
}

func TestWindowResetRejectsSaveFromOldPipe(t *testing.T) {
	if !supportsWindowPlacement {
		t.Skip("Windows window placement")
	}
	d, _, _, _ := newQuickTestDaemon(t, config.Default())
	wait := func(ch <-chan struct{}) {
		t.Helper()
		select {
		case <-ch:
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for the delayed save")
		}
	}
	b := &delayedWindowBackend{
		Daemon: d, started: make(chan struct{}), release: make(chan struct{}), done: make(chan struct{}),
		delay: func(msg protocol.ClientMessage) bool {
			return msg.Type == protocol.TypeSetWindowSize && msg.Width == 140
		},
	}
	pipe := testEndpoint(t)
	server := ipc.NewServer(pipe, "test", b, true)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	defer func() {
		select {
		case <-b.release:
		default:
			close(b.release)
		}
	}()
	old := dialQuick(t, pipe)
	defer old.Close()
	if err := old.Send(protocol.ClientMessage{Type: protocol.TypeSetWindowSize, Width: 140, Height: 40}); err != nil {
		t.Fatal(err)
	}
	wait(b.started)
	old.Close()
	active := dialQuick(t, pipe)
	defer active.Close()
	active.SetReadDeadline(time.Now().Add(3 * time.Second))
	active.ReadMessage() // initial countdown
	if err := active.Send(protocol.ClientMessage{Type: protocol.TypeResetWindowPlacement}); err != nil {
		t.Fatal(err)
	}
	msg, err := active.ReadMessage()
	if reset, ok := msg.(protocol.WindowPlacementResetMessage); err != nil || !ok || !reset.OK {
		t.Fatalf("reset reply = %#v, %v", msg, err)
	}
	close(b.release)
	wait(b.done)
	if got := d.Config().WindowWidth; got != 0 {
		t.Fatalf("old connection restored the width to %d", got)
	}
	if err := active.Send(protocol.ClientMessage{Type: protocol.TypeSetWindowSize, Width: 81, Height: 24}); err != nil {
		t.Fatal(err)
	}
	if err := active.Send(protocol.ClientMessage{Type: protocol.TypeGetState}); err != nil {
		t.Fatal(err)
	}
	if _, err := active.ReadMessage(); err != nil {
		t.Fatal(err)
	}
	if got := d.Config().WindowWidth; got != 81 {
		t.Fatalf("resetting connection could not save a new width: %d", got)
	}
}

func TestWindowSaveResyncsWhenResetReplyIsLost(t *testing.T) {
	if !supportsWindowPlacement {
		t.Skip("Windows window placement")
	}
	cfg := config.Default()
	cfg.WindowWidth, cfg.WindowHeight = 100, 30
	d, _, _, _ := newQuickTestDaemon(t, cfg)
	b := &delayedWindowBackend{
		Daemon: d, started: make(chan struct{}), release: make(chan struct{}), done: make(chan struct{}),
		delay: func(msg protocol.ClientMessage) bool { return msg.Type == protocol.TypeResetWindowPlacement },
	}
	pipe := testEndpoint(t)
	server := ipc.NewServer(pipe, "test", b, true)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	defer func() {
		select {
		case <-b.release:
		default:
			close(b.release)
		}
	}()
	old := dialQuick(t, pipe)
	defer old.Close()
	if err := old.Send(protocol.ClientMessage{Type: protocol.TypeResetWindowPlacement}); err != nil {
		t.Fatal(err)
	}
	wait := func(ch <-chan struct{}) {
		t.Helper()
		select {
		case <-ch:
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for delayed reset")
		}
	}
	wait(b.started)
	old.Close()
	reconnected, hello, err := ipc.Dial(pipe)
	if err != nil {
		t.Fatal(err)
	}
	defer reconnected.Close()
	reconnected.SetReadDeadline(time.Now().Add(3 * time.Second))
	read := func() protocol.ServerMessage {
		t.Helper()
		msg, err := reconnected.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		return msg
	}
	read() // initial countdown
	close(b.release)
	wait(b.done)
	save := protocol.ClientMessage{
		Type: protocol.TypeSetWindowSize, Width: 120, Height: 40, WindowGeneration: &hello.Window.Generation,
	}
	if err := reconnected.Send(save); err != nil {
		t.Fatal(err)
	}
	stale, ok := read().(protocol.WindowPlacementResetMessage)
	if !ok || !stale.Stale || stale.Generation <= hello.Window.Generation || d.Config().WindowWidth != 0 {
		t.Fatalf("old generation did not receive a resync without restoring stale geometry: %+v", stale)
	}
	save.WindowGeneration = &stale.Generation
	save.Width = 81
	if err := reconnected.Send(save); err != nil {
		t.Fatal(err)
	}
	if err := reconnected.Send(protocol.ClientMessage{Type: protocol.TypeGetState}); err != nil {
		t.Fatal(err)
	}
	read()
	if got := d.Config().WindowWidth; got != 81 {
		t.Fatalf("reconnected client could not save after resync: width = %d", got)
	}
}

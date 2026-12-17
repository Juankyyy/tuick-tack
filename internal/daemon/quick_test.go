package daemon

import (
	"errors"
	"io"
	"log"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"tuick-tack/internal/config"
	"tuick-tack/internal/engine"
	"tuick-tack/internal/ipc"
	"tuick-tack/internal/protocol"
)

func newQuickTestDaemon(t *testing.T, cfg config.Config) (*Daemon, *config.Store, *fixedClock, string) {
	t.Helper()
	store := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	if err := store.Save(cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}
	clock := &fixedClock{t: time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)}
	d := &Daemon{
		logger: log.New(io.Discard, "", 0),
		store:  store,
		engine: engine.New(clock),
		now:    clock.Now,
		loc:    time.UTC,
		cfg:    cfg,
	}
	pipe := testEndpoint(t)
	d.server = ipc.NewServer(pipe, "test", d, true)
	if err := d.server.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() { _ = d.server.Close() })
	return d, store, clock, pipe
}

func dialQuickClient(pipe string) (*ipc.Client, error) {
	client, _, err := ipc.Dial(pipe)
	return client, err
}

func dialQuick(t *testing.T, pipe string) *ipc.Client {
	t.Helper()
	client, err := dialQuickClient(pipe)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	return client
}

func quickEnvFor(pipe string) quickEnv {
	return quickEnv{ensure: func(string) (*ipc.Client, error) {
		return dialQuickClient(pipe)
	}}
}

func TestQuickStartStartsDaemonWhenClosed(t *testing.T) {
	cfg := config.Default()
	cfg.Sound = false
	_, _, _, pipe := newQuickTestDaemon(t, cfg)
	ensured := 0
	env := quickEnv{ensure: func(got string) (*ipc.Client, error) {
		ensured++
		if got != pipe {
			t.Fatalf("ensure pipe = %q, want %q", got, pipe)
		}
		return dialQuickClient(pipe)
	}}
	mode, err := startQuick(env, pipe, 300, "5 min")
	if err != nil {
		t.Fatalf("startQuick: %v", err)
	}
	if ensured != 1 {
		t.Fatalf("ensure calls = %d, want 1", ensured)
	}
	if mode != config.QuickCountdownOpenTUI {
		t.Fatalf("mode = %q, want %q", mode, config.QuickCountdownOpenTUI)
	}

	// A failed connector is reported without inventing a started countdown.
	wantErr := errors.New("daemon unavailable")
	if _, err := startQuick(quickEnv{ensure: func(string) (*ipc.Client, error) {
		return nil, wantErr
	}}, pipe, 60, "1 min"); !errors.Is(err, wantErr) {
		t.Fatalf("startQuick connector error = %v, want %v", err, wantErr)
	}
}

func TestQuickStartUsesStoredModeAcrossRestart(t *testing.T) {
	cfg := config.Default()
	cfg.Sound = false
	d, store, _, _ := newQuickTestDaemon(t, cfg)

	d.Command(nil, protocol.ClientMessage{Type: protocol.TypeSetQuickCountdown, Name: config.QuickCountdownBackground})
	if got := d.Config().QuickCountdown; got != config.QuickCountdownBackground {
		t.Fatalf("quick mode = %q, want background", got)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("reload config: %v", err)
	}
	if loaded.QuickCountdown != config.QuickCountdownBackground {
		t.Fatalf("persisted mode = %q, want background", loaded.QuickCountdown)
	}

	// Simulate restarting the daemon from the persisted file.
	restarted, _, _, restartedPipe := newQuickTestDaemon(t, loaded)
	mode, err := startQuick(quickEnvFor(restartedPipe), restartedPipe, 300, "5 min")
	if err != nil {
		t.Fatalf("startQuick after restart: %v", err)
	}
	if mode != config.QuickCountdownBackground {
		t.Fatalf("mode after restart = %q, want background", mode)
	}
	if got := restarted.Snapshot(); got.Status != engine.Running || got.Duration != 5*time.Minute || got.Label != "5 min" {
		t.Fatalf("quick countdown state = %+v", got)
	}
}

func TestSetQuickCountdownPersistsValidModesOnly(t *testing.T) {
	cfg := config.Default()
	d, store, _, _ := newQuickTestDaemon(t, cfg)
	d.setQuickCountdown(nil, config.QuickCountdownBackground)
	d.setQuickCountdown(nil, "not-a-mode")
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.QuickCountdown != config.QuickCountdownBackground {
		t.Fatalf("invalid mode overwrote config: %q", loaded.QuickCountdown)
	}
	d.setQuickCountdown(nil, config.QuickCountdownOpenTUI)
	loaded, err = store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.QuickCountdown != config.QuickCountdownOpenTUI {
		t.Fatalf("quick mode = %q, want open_tui", loaded.QuickCountdown)
	}
}

func TestQuickStartPreservesActiveCountdown(t *testing.T) {
	for _, paused := range []bool{false, true} {
		name := "running"
		if paused {
			name = "paused"
		}
		t.Run(name, func(t *testing.T) {
			cfg := config.Default()
			cfg.Sound = false
			d, _, clock, pipe := newQuickTestDaemon(t, cfg)
			d.startQuick(nil, 300, "5 min")
			if paused {
				if !d.engine.Pause() {
					t.Fatal("could not pause timer")
				}
				clock.Advance(10 * time.Second)
			}
			before := d.Snapshot()

			client := dialQuick(t, pipe)
			defer client.Close()
			if err := client.Send(protocol.ClientMessage{
				Type: protocol.TypeStartQuick, Seconds: 60, Label: "1 min",
			}); err != nil {
				t.Fatalf("send start_quick: %v", err)
			}
			_ = client.SetReadDeadline(time.Now().Add(3 * time.Second))
			var gotError *protocol.ErrorMessage
			for gotError == nil {
				msg, err := client.ReadMessage()
				if err != nil {
					t.Fatalf("read reply: %v", err)
				}
				if em, ok := msg.(protocol.ErrorMessage); ok {
					gotError = &em
				}
			}
			if gotError.Code != protocol.CodeTimerActive {
				t.Fatalf("error = %+v, want %q", gotError, protocol.CodeTimerActive)
			}
			after := d.Snapshot()
			if after.Status != before.Status || after.Duration != before.Duration ||
				after.Label != before.Label || after.Remaining != before.Remaining {
				t.Fatalf("active timer changed: before=%+v after=%+v", before, after)
			}
		})
	}
}

func TestQuickStartBusyDuringUpdate(t *testing.T) {
	cfg := config.Default()
	cfg.Sound = false
	d, _, _, pipe := newQuickTestDaemon(t, cfg)
	d.applyMu.Lock()
	d.updating = true
	d.applyMu.Unlock()
	_, err := startQuick(quickEnvFor(pipe), pipe, 300, "5 min")
	var qe *QuickStartError
	if !errors.As(err, &qe) || qe.Code != protocol.CodeBusy {
		t.Fatalf("err = %v, want busy QuickStartError", err)
	}
	if got := d.Snapshot().Status; got != engine.Idle {
		t.Fatalf("status = %q, want idle", got)
	}
}

func TestQuickStartConcurrentRequestsOnlyOneStarts(t *testing.T) {
	cfg := config.Default()
	cfg.Sound = false
	d, _, _, pipe := newQuickTestDaemon(t, cfg)

	type request struct {
		seconds int
		label   string
	}
	requests := []request{{300, "5 min"}, {60, "1 min"}}
	type result struct {
		req  request
		mode string
		err  error
	}
	start := make(chan struct{})
	results := make(chan result, len(requests))
	var wg sync.WaitGroup
	for _, req := range requests {
		wg.Add(1)
		go func(req request) {
			defer wg.Done()
			<-start
			mode, err := startQuick(quickEnv{ensure: func(string) (*ipc.Client, error) {
				return dialQuickClient(pipe)
			}}, pipe, req.seconds, req.label)
			results <- result{req: req, mode: mode, err: err}
		}(req)
	}
	close(start)
	wg.Wait()
	close(results)

	var winner *request
	for res := range results {
		if res.err == nil {
			if winner != nil {
				t.Fatalf("both concurrent requests succeeded")
			}
			copied := res.req
			winner = &copied
			continue
		}
		var qe *QuickStartError
		if !errors.As(res.err, &qe) || qe.Code != protocol.CodeTimerActive {
			t.Fatalf("losing request error = %v, want timer_active", res.err)
		}
	}
	if winner == nil {
		t.Fatal("no concurrent request started the countdown")
	}
	got := d.Snapshot()
	if got.Status != engine.Running || got.Duration != time.Duration(winner.seconds)*time.Second ||
		got.Label != winner.label {
		t.Fatalf("state = %+v, want winner %+v", got, *winner)
	}
}

func TestQuickStartAllowsReplacingFinishedCountdown(t *testing.T) {
	cfg := config.Default()
	cfg.Sound = false
	d, _, clock, pipe := newQuickTestDaemon(t, cfg)
	d.startQuick(nil, 1, "1s")
	clock.Advance(time.Second)
	d.tickTimer()
	if got := d.Snapshot().Status; got != engine.Finished {
		t.Fatalf("status = %q, want finished", got)
	}
	mode, err := startQuick(quickEnvFor(pipe), pipe, 300, "5 min")
	if err != nil {
		t.Fatalf("startQuick after finish: %v", err)
	}
	if mode != config.QuickCountdownOpenTUI {
		t.Fatalf("mode = %q", mode)
	}
	if got := d.Snapshot(); got.Status != engine.Running || got.Duration != 5*time.Minute {
		t.Fatalf("state after replacing finished = %+v", got)
	}
}

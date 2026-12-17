package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"tuick-tack/internal/config"
	"tuick-tack/internal/daemon"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/tui/copy"
)

func TestQuickCommandRejectsInvalidArgumentsBeforeConnecting(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"no argument", nil, copy.T(copy.QuickUsage)},
		{"extra argument", []string{"5m", "10m"}, copy.T(copy.QuickUsage)},
		{"garbage", []string{"soon"}, copy.T(copy.QuickInvalidDuration)},
		{"zero", []string{"0s"}, copy.T(copy.QuickInvalidDuration)},
		{"too long", []string{"25h"}, copy.T(copy.QuickInvalidDuration)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			connected := 0
			opened := 0
			code := runQuickCommand("pipe", tc.args, quickDeps{
				startQuick: func(string, int, string) (string, error) {
					connected++
					return config.QuickCountdownOpenTUI, nil
				},
				openTUI: func(string) int {
					opened++
					return 0
				},
				out:    &out,
				errOut: &errOut,
			})
			if code != 2 {
				t.Fatalf("exit code = %d, want 2", code)
			}
			if connected != 0 {
				t.Fatalf("startQuick called %d times before validating", connected)
			}
			if opened != 0 {
				t.Fatalf("TUI opened %d times for invalid input", opened)
			}
			if !strings.Contains(errOut.String(), tc.wantErr) {
				t.Fatalf("stderr = %q, want %q", errOut.String(), tc.wantErr)
			}
			if out.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", out.String())
			}
		})
	}
}

func TestQuickCommandStartsBackgroundCountdown(t *testing.T) {
	cases := []struct {
		arg     string
		seconds int
		label   string
	}{
		{"5m", 300, "5 min"},
		{"90s", 90, "1:30"},
		{"1h30m", 5400, "1h 30m"},
		{"12:30", 750, "12:30"},
	}
	for _, tc := range cases {
		t.Run(tc.arg, func(t *testing.T) {
			var out, errOut bytes.Buffer
			var gotPipe string
			var gotSeconds int
			var gotLabel string
			opened := 0
			code := runQuickCommand("named-pipe", []string{tc.arg}, quickDeps{
				startQuick: func(pipe string, seconds int, label string) (string, error) {
					gotPipe, gotSeconds, gotLabel = pipe, seconds, label
					return config.QuickCountdownBackground, nil
				},
				openTUI: func(string) int {
					opened++
					return 0
				},
				out:    &out,
				errOut: &errOut,
			})
			if code != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr %q)", code, errOut.String())
			}
			if gotPipe != "named-pipe" || gotSeconds != tc.seconds || gotLabel != tc.label {
				t.Fatalf("startQuick(%q, %d, %q), want (%q, %d, %q)",
					gotPipe, gotSeconds, gotLabel, "named-pipe", tc.seconds, tc.label)
			}
			if opened != 0 {
				t.Fatalf("background mode opened/focused the TUI %d times", opened)
			}
			want := copy.T(copy.QuickStarted)
			want = strings.Replace(want, "%s", tc.label, 1)
			if !strings.Contains(out.String(), want) {
				t.Fatalf("stdout = %q, want %q", out.String(), want)
			}
			if errOut.Len() != 0 {
				t.Fatalf("stderr = %q, want empty", errOut.String())
			}
		})
	}
}

func TestQuickCommandOpenTUIFocusesExisting(t *testing.T) {
	var out, errOut bytes.Buffer
	focused := 0
	ran := 0
	code := runQuickCommand("pipe", []string{"5m"}, quickDeps{
		startQuick: func(string, int, string) (string, error) {
			return config.QuickCountdownOpenTUI, nil
		},
		openTUI: func(pipe string) int {
			return manageTUI(pipe, tuiRunDeps{
				acquire: func(string) (func(), bool, error) {
					return func() {}, true, nil
				},
				focus: func() bool {
					focused++
					return true
				},
				run: func(string) int {
					ran++
					return 1
				},
				out:    &out,
				errOut: &errOut,
			})
		},
		out:    &out,
		errOut: &errOut,
	})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if focused != 1 {
		t.Fatalf("focus calls = %d, want 1", focused)
	}
	if ran != 0 {
		t.Fatalf("TUI loop ran %d times with an existing TUI", ran)
	}
	if !strings.Contains(out.String(), "Started 5 min countdown.") {
		t.Fatalf("stdout = %q, missing confirmation", out.String())
	}
}

func TestQuickCommandOpenTUIRunsInCurrentTabWhenNoneOpen(t *testing.T) {
	var out, errOut bytes.Buffer
	released := 0
	ranPipe := ""
	code := runQuickCommand("pipe", []string{"12:30"}, quickDeps{
		startQuick: func(string, int, string) (string, error) {
			return config.QuickCountdownOpenTUI, nil
		},
		openTUI: func(pipe string) int {
			return manageTUI(pipe, tuiRunDeps{
				acquire: func(string) (func(), bool, error) {
					return func() { released++ }, false, nil
				},
				focus: func() bool {
					t.Fatal("focus must not be called when no TUI is open")
					return false
				},
				run: func(pipe string) int {
					ranPipe = pipe
					return 0
				},
				out:    &out,
				errOut: &errOut,
			})
		},
		out:    &out,
		errOut: &errOut,
	})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if ranPipe != "pipe" {
		t.Fatalf("TUI ran with pipe %q, want pipe", ranPipe)
	}
	if released != 1 {
		t.Fatalf("TUI lock releases = %d, want 1", released)
	}
	if !strings.Contains(out.String(), "Started 12:30 countdown.") {
		t.Fatalf("stdout = %q, missing confirmation", out.String())
	}
}

func TestQuickCommandReportsDaemonRejections(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		wantErr string
	}{
		{"already active", &daemon.QuickStartError{Code: protocol.CodeTimerActive}, copy.T(copy.QuickTimerActive)},
		{"update busy", &daemon.QuickStartError{Code: protocol.CodeBusy}, copy.T(copy.QuickBusy)},
		{"old daemon", &daemon.QuickStartError{Code: protocol.CodeInvalidCommand}, copy.T(copy.QuickUnsupported)},
		{"generic", errors.New("pipe gone"), "pipe gone"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			opened := 0
			code := runQuickCommand("pipe", []string{"5m"}, quickDeps{
				startQuick: func(string, int, string) (string, error) {
					return "", tc.err
				},
				openTUI: func(string) int {
					opened++
					return 0
				},
				out:    &out,
				errOut: &errOut,
			})
			if code != 1 {
				t.Fatalf("exit code = %d, want 1", code)
			}
			if opened != 0 {
				t.Fatalf("TUI opened %d times after rejection", opened)
			}
			if out.Len() != 0 {
				t.Fatalf("stdout = %q, want no confirmation", out.String())
			}
			if !strings.Contains(errOut.String(), tc.wantErr) {
				t.Fatalf("stderr = %q, want %q", errOut.String(), tc.wantErr)
			}
		})
	}
}

func TestManageTUIHandlesExistingFocusFailureAndAcquireError(t *testing.T) {
	t.Run("focus failure", func(t *testing.T) {
		var out, errOut bytes.Buffer
		ran := 0
		code := manageTUI("pipe", tuiRunDeps{
			acquire: func(string) (func(), bool, error) { return func() {}, true, nil },
			focus:   func() bool { return false },
			run: func(string) int {
				ran++
				return 0
			},
			out: &out, errOut: &errOut,
		})
		if code != 0 || ran != 0 {
			t.Fatalf("code=%d ran=%d, want 0/0", code, ran)
		}
		if !strings.Contains(out.String(), copy.T(copy.AlreadyOpen)) {
			t.Fatalf("stdout = %q, want already-open notice", out.String())
		}
	})

	t.Run("acquire error still runs", func(t *testing.T) {
		var out, errOut bytes.Buffer
		ran := 0
		code := manageTUI("pipe", tuiRunDeps{
			acquire: func(string) (func(), bool, error) {
				return nil, false, errors.New("lock failed")
			},
			focus: func() bool { return false },
			run: func(string) int {
				ran++
				return 3
			},
			out: &out, errOut: &errOut,
		})
		if code != 3 || ran != 1 {
			t.Fatalf("code=%d ran=%d, want 3/1", code, ran)
		}
		if !strings.Contains(errOut.String(), "lock failed") {
			t.Fatalf("stderr = %q, want acquire error", errOut.String())
		}
	})
}

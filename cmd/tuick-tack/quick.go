package main

import (
	"errors"
	"fmt"
	"io"
	"time"

	"tuick-tack/internal/config"
	"tuick-tack/internal/daemon"
	"tuick-tack/internal/duration"
	"tuick-tack/internal/protocol"
	"tuick-tack/internal/tui/copy"
)

// quickDeps lets tests exercise the terminal duration command without a real
// daemon, TUI or console.
type quickDeps struct {
	startQuick func(pipe string, seconds int, label string) (string, error)
	openTUI    func(pipe string) int
	out        io.Writer
	errOut     io.Writer
}

// runQuickCommand handles `tuicktack DURATION`. It validates the arguments
// before touching the daemon, starts the countdown through the dedicated
// start_quick command, then either opens/focuses the TUI or leaves the
// countdown in the background.
func runQuickCommand(pipe string, args []string, deps quickDeps) int {
	if deps.startQuick == nil {
		deps.startQuick = daemon.StartQuick
	}
	if deps.openTUI == nil {
		deps.openTUI = runTUI
	}
	if deps.out == nil {
		deps.out = io.Discard
	}
	if deps.errOut == nil {
		deps.errOut = io.Discard
	}

	if len(args) != 1 {
		fmt.Fprintln(deps.errOut, copy.T(copy.QuickUsage))
		return 2
	}
	d, err := duration.Parse(args[0])
	if err != nil {
		fmt.Fprintln(deps.errOut, copy.T(copy.QuickInvalidDuration))
		return 2
	}

	label := duration.Short(d)
	mode, err := deps.startQuick(pipe, int(d/time.Second), label)
	if err != nil {
		fmt.Fprintln(deps.errOut, quickErrorMessage(err))
		return 1
	}
	fmt.Fprintln(deps.out, fmt.Sprintf(copy.T(copy.QuickStarted), label))
	if mode == config.QuickCountdownBackground {
		return 0
	}
	return deps.openTUI(pipe)
}

func quickErrorMessage(err error) string {
	var qe *daemon.QuickStartError
	if errors.As(err, &qe) {
		switch qe.Code {
		case protocol.CodeTimerActive:
			return copy.T(copy.QuickTimerActive)
		case protocol.CodeBusy:
			return copy.T(copy.QuickBusy)
		case protocol.CodeInvalidCommand, protocol.CodeUnsupportedProtocol:
			return copy.T(copy.QuickUnsupported)
		case protocol.CodeInvalidDuration:
			return copy.T(copy.QuickInvalidDuration)
		}
	}
	return fmt.Sprintf(copy.T(copy.QuickFailed), err)
}

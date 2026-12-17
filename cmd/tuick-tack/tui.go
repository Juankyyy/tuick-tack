package main

import (
	"fmt"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"

	"tuick-tack/internal/daemon"
	"tuick-tack/internal/tui"
	"tuick-tack/internal/tui/copy"
)

type tuiRunDeps struct {
	acquire func(pipe string) (func(), bool, error)
	focus   func() bool
	run     func(pipe string) int
	out     io.Writer
	errOut  io.Writer
}

// runTUI runs the TUI in this process, or focuses an existing one.
func runTUI(pipe string) int {
	return manageTUI(pipe, tuiRunDeps{
		acquire: daemon.AcquireTUIInstance,
		focus:   daemon.FocusTUI,
		run:     runTUILoop,
		out:     os.Stdout,
		errOut:  os.Stderr,
	})
}

func manageTUI(pipe string, deps tuiRunDeps) int {
	if deps.out == nil {
		deps.out = io.Discard
	}
	if deps.errOut == nil {
		deps.errOut = io.Discard
	}
	release, already, err := deps.acquire(pipe)
	if err != nil {
		fmt.Fprintln(deps.errOut, "instance:", err)
	} else if already {
		if !deps.focus() {
			fmt.Fprintln(deps.out, copy.T(copy.AlreadyOpen))
		}
		return 0
	} else {
		defer release()
	}
	return deps.run(pipe)
}

func runTUILoop(pipe string) int {
	model := tui.New(pipe)
	program := tea.NewProgram(model)
	final, err := program.Run()
	model.Close()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tuick-tack:", err)
		return 1
	}
	if fm, ok := final.(*tui.Model); ok {
		switch {
		case fm.Updating():
			fmt.Println(copy.T(copy.ExitUpdating))
		case fm.QuitAll():
			fmt.Println(copy.T(copy.ExitQuitAll))
		case fm.DaemonClosing():
			fmt.Println(copy.T(copy.ExitDaemonClosing))
		case fm.HasActiveTimer():
			fmt.Println(copy.T(copy.ExitActive))
		}
	}
	return 0
}

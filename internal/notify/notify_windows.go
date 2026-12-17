// Package notify shows native notifications for manual release checks
// and, on Windows, optional countdown completion toasts.
package notify

import (
	"fmt"
	"sync"

	"github.com/mtunjic/winrt-toast"

	"tuick-tack/internal/buildinfo"
	"tuick-tack/internal/tui/copy"
)

// AppID is the per-user identity Windows shows above the toast. Registering it
// writes HKCU\Software\Classes\AppUserModelId\<AppID> with a display name; it is
// not app state and needs no administrator rights.
const AppID = "Juankyyy.TuickTack"

var (
	registerMu sync.Mutex
	registered bool
)

// Show displays one toast. launch, when set, is opened when the body is
// clicked. The title and message are already localized by the caller.
func Show(title, message, launch string) error {
	return push(notification(title, message, launch))
}

// ShowCompletion displays a silent toast. Countdown audio is controlled
// independently by the daemon's Sound setting.
func ShowCompletion(label string) error {
	n := notification(copy.T(copy.NotifyCompletionTitle), copy.T(copy.NotifyCompletionBody, label), "")
	n.Audio = toast.AudioSilent
	return push(n)
}

func push(n toast.Notification) error {
	if err := register(); err != nil {
		return err
	}
	if err := toast.Push(n); err != nil {
		return fmt.Errorf("notify: %w", err)
	}
	return nil
}

func notification(title, message, launch string) toast.Notification {
	return toast.Notification{
		AppID:               AppID,
		Title:               title,
		Message:             message,
		ActivationArguments: launch,
		Duration:            toast.DurationShort,
	}
}

// register is lazy so a build that never shows a notification does not touch
// the registry. A failure is retried on the next toast.
func register() error {
	registerMu.Lock()
	defer registerMu.Unlock()
	if registered {
		return nil
	}
	if err := toast.RegisterAppID(AppID, buildinfo.Name); err != nil {
		return fmt.Errorf("notify: register app id: %w", err)
	}
	registered = true
	return nil
}

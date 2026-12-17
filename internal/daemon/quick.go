package daemon

import (
	"errors"
	"time"

	"tuick-tack/internal/config"
	"tuick-tack/internal/ipc"
	"tuick-tack/internal/protocol"
)

// quickReplyTimeout bounds the wait for the daemon's answer to start_quick.
// Starting the daemon itself already has its own retry window in Ensure.
const quickReplyTimeout = 5 * time.Second

// QuickStartError is a rejected start_quick command. Code is the protocol
// error code so callers can explain why the countdown did not start.
type QuickStartError struct {
	Code    string
	Message string
}

func (e *QuickStartError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

type quickEnv struct {
	ensure func(pipe string) (*ipc.Client, error)
}

// StartQuick starts a duration from the terminal without replacing an active
// countdown. It starts the daemon when none is running and returns the
// configured presentation mode once the daemon confirms the start.
func StartQuick(pipe string, seconds int, label string) (string, error) {
	return startQuick(quickEnv{ensure: func(pipe string) (*ipc.Client, error) {
		client, _, err := Ensure(pipe)
		return client, err
	}}, pipe, seconds, label)
}

func startQuick(env quickEnv, pipe string, seconds int, label string) (string, error) {
	if env.ensure == nil {
		return "", errors.New("quick countdown: no daemon connector")
	}
	client, err := env.ensure(pipe)
	if err != nil {
		return "", err
	}
	if client == nil {
		return "", errors.New("quick countdown: no daemon connection")
	}
	defer client.Close()

	if err := client.Send(protocol.ClientMessage{
		Type: protocol.TypeStartQuick, Seconds: seconds, Label: label,
	}); err != nil {
		return "", err
	}
	_ = client.SetReadDeadline(time.Now().Add(quickReplyTimeout))
	for {
		msg, err := client.ReadMessage()
		if err != nil {
			return "", err
		}
		switch m := msg.(type) {
		case protocol.StartQuickResultMessage:
			mode := m.QuickCountdown
			if !config.ValidQuickCountdown(mode) {
				mode = config.DefaultQuickCountdown
			}
			return mode, nil
		case protocol.ErrorMessage:
			return "", &QuickStartError{Code: m.Code, Message: m.Message}
		}
	}
}

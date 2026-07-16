// Package recorder builds command events from shell hook payloads.
// It has no disk I/O — it only constructs typed event values.
package recorder

import (
	"fmt"
	"time"

	"github.com/abdulhakkeempa/recap/pkg/event"
)

// HookPayload contains the values captured by the shell preexec/precmd hooks.
type HookPayload struct {
	Cmd       string
	ExitCode  int
	CWD       string
	StartedMs int64 // Unix timestamp in milliseconds when the command began
}

// BuildEvent constructs a Command event from a shell hook payload.
// It calculates duration from the start timestamp to now.
func BuildEvent(p HookPayload) (event.Command, error) {
	if p.Cmd == "" {
		return event.Command{}, fmt.Errorf("recorder: command string is empty")
	}

	now := time.Now().UTC()
	var durationMs int64
	if p.StartedMs > 0 {
		durationMs = now.UnixMilli() - p.StartedMs
		if durationMs < 0 {
			durationMs = 0
		}
	}

	return event.Command{
		Type:       event.TypeCommand,
		Timestamp:  now,
		Cmd:        p.Cmd,
		ExitCode:   p.ExitCode,
		DurationMs: durationMs,
		CWD:        p.CWD,
	}, nil
}

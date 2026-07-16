// Package session defines session metadata and its lifecycle.
// This package contains no I/O — it is pure data and logic.
package session

import (
	"time"

	"github.com/google/uuid"
)

// Meta holds the identity and timing information for a Recap session.
// It is persisted as session.json alongside the events.jsonl file.
type Meta struct {
	ID        string     `json:"id"`
	Project   string     `json:"project"`
	Shell     string     `json:"shell"`
	CWD       string     `json:"cwd"`
	StartedAt time.Time  `json:"started_at"`
	StoppedAt *time.Time `json:"stopped_at,omitempty"`
}

// New constructs a Meta for a new session, generating a UUID and
// recording the current time as the start time.
func New(project, shell, cwd string) Meta {
	return Meta{
		ID:        uuid.New().String(),
		Project:   project,
		Shell:     shell,
		CWD:       cwd,
		StartedAt: time.Now().UTC(),
	}
}

// Finalize closes the session by recording its stop time.
// It returns a new Meta value — the original is left unchanged.
func (m Meta) Finalize(stoppedAt time.Time) Meta {
	t := stoppedAt.UTC()
	m.StoppedAt = &t
	return m
}

// IsActive reports whether the session has not yet been stopped.
func (m Meta) IsActive() bool {
	return m.StoppedAt == nil
}

// Duration returns the elapsed time of the session.
// If the session is still active, it returns the time since start.
func (m Meta) Duration() time.Duration {
	if m.StoppedAt != nil {
		return m.StoppedAt.Sub(m.StartedAt)
	}
	return time.Since(m.StartedAt)
}

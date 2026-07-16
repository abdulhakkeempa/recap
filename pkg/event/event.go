// Package event defines all event types used in a Recap session.
// This package has zero external dependencies and is the shared
// vocabulary imported by every other package.
package event

import "time"

// Type identifies the kind of event stored in a JSONL record.
type Type string

const (
	TypeSessionStart Type = "session_start"
	TypeSessionEnd   Type = "session_end"
	TypeCommand      Type = "command"
	TypeNote         Type = "note"
)

// Event is implemented by all concrete event types.
// It provides the common fields needed for ordering and display.
type Event interface {
	EventType() Type
	EventTime() time.Time
}

// SessionStart is written once when a session begins.
type SessionStart struct {
	Type      Type      `json:"type"`
	Timestamp time.Time `json:"ts"`
	Project   string    `json:"project"`
	Shell     string    `json:"shell"`
	CWD       string    `json:"cwd"`
}

func (e SessionStart) EventType() Type      { return TypeSessionStart }
func (e SessionStart) EventTime() time.Time { return e.Timestamp }

// SessionEnd is written once when a session is stopped.
type SessionEnd struct {
	Type      Type      `json:"type"`
	Timestamp time.Time `json:"ts"`
}

func (e SessionEnd) EventType() Type      { return TypeSessionEnd }
func (e SessionEnd) EventTime() time.Time { return e.Timestamp }

// Command captures a single shell command and its outcome.
type Command struct {
	Type       Type      `json:"type"`
	Timestamp  time.Time `json:"ts"`
	Cmd        string    `json:"cmd"`
	Stdout     string    `json:"stdout"`
	Stderr     string    `json:"stderr"`
	ExitCode   int       `json:"exit_code"`
	DurationMs int64     `json:"duration_ms"`
	CWD        string    `json:"cwd"`
}

func (e Command) EventType() Type      { return TypeCommand }
func (e Command) EventTime() time.Time { return e.Timestamp }

// NotePosition describes where a note renders relative to adjacent commands.
type NotePosition string

const (
	PositionBefore NotePosition = "before"
	PositionAfter  NotePosition = "after"
)

// Note is a manual annotation attached to a session.
type Note struct {
	Type      Type         `json:"type"`
	Timestamp time.Time    `json:"ts"`
	Body      string       `json:"body"`
	Position  NotePosition `json:"position"`
}

func (e Note) EventType() Type      { return TypeNote }
func (e Note) EventTime() time.Time { return e.Timestamp }

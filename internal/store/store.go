// Package store owns all disk I/O for Recap.
// It manages the ~/.recap/ directory layout, the global active session
// lock, JSONL event streams, session metadata, and export output.
package store

import (
	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

// Store is the interface satisfied by FileStore.
// It is defined here so callers can depend on the abstraction
// and tests can substitute a fake implementation.
type Store interface {
	// AppendEvent writes one event as a JSON line to the project's events.jsonl.
	AppendEvent(project string, e event.Event) error

	// ReadEvents reads and deserializes all events from the project's events.jsonl.
	ReadEvents(project string) ([]event.Event, error)

	// WriteSessionMeta persists a session.Meta as session.json.
	WriteSessionMeta(meta session.Meta) error

	// ReadSessionMeta reads session.json for the given project.
	ReadSessionMeta(project string) (session.Meta, error)

	// ListSessions returns metadata for all known sessions, sorted by start time descending.
	ListSessions() ([]session.Meta, error)

	// AcquireLock writes active.lock with the project name.
	// Returns an error if a lock already exists.
	AcquireLock(project string) error

	// ReleaseLock removes active.lock.
	ReleaseLock() error

	// ActiveProject returns the project name from active.lock,
	// or an empty string if no session is active.
	ActiveProject() (string, error)

	// WriteExport writes rendered export bytes to ~/.recap/exports/ and returns the full path.
	WriteExport(project, format string, data []byte) (string, error)
}

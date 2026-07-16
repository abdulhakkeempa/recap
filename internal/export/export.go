// Package export renders a session's events into a human-readable document.
// Each format is a separate file implementing the Exporter interface.
package export

import (
	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

// Exporter renders a list of events and session metadata into bytes.
type Exporter interface {
	Export(events []event.Event, meta session.Meta) ([]byte, error)
	// Format returns the lowercase format identifier ("markdown", "html", "txt").
	Format() string
}

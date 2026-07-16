// Package notes builds note events for attachment to a session.
// It contains no I/O — only construction and validation logic.
package notes

import (
	"fmt"
	"time"

	"github.com/abdulhakkeempa/recap/pkg/event"
)

// BuildNoteEvent constructs a Note event with the given body and position.
// position must be "before" or "after"; any other value returns an error.
func BuildNoteEvent(body, position string) (event.Note, error) {
	if body == "" {
		return event.Note{}, fmt.Errorf("notes: message cannot be empty")
	}

	var pos event.NotePosition
	switch position {
	case string(event.PositionBefore):
		pos = event.PositionBefore
	case string(event.PositionAfter):
		pos = event.PositionAfter
	default:
		return event.Note{}, fmt.Errorf("notes: invalid position %q — use \"before\" or \"after\"", position)
	}

	return event.Note{
		Type:      event.TypeNote,
		Timestamp: time.Now().UTC(),
		Body:      body,
		Position:  pos,
	}, nil
}

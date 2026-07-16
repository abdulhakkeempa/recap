package notes_test

import (
	"testing"

	"github.com/abdulhakkeempa/recap/internal/notes"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

func TestBuildNoteEvent_After(t *testing.T) {
	n, err := notes.BuildNoteEvent("deployed successfully", "after")
	if err != nil {
		t.Fatalf("BuildNoteEvent: %v", err)
	}
	if n.Body != "deployed successfully" {
		t.Errorf("body: got %q", n.Body)
	}
	if n.Position != event.PositionAfter {
		t.Errorf("position: got %q, want %q", n.Position, event.PositionAfter)
	}
	if n.EventType() != event.TypeNote {
		t.Errorf("event type: got %q", n.EventType())
	}
}

func TestBuildNoteEvent_Before(t *testing.T) {
	n, err := notes.BuildNoteEvent("about to scale down", "before")
	if err != nil {
		t.Fatalf("BuildNoteEvent: %v", err)
	}
	if n.Position != event.PositionBefore {
		t.Errorf("position: got %q, want %q", n.Position, event.PositionBefore)
	}
}

func TestBuildNoteEvent_EmptyBody(t *testing.T) {
	_, err := notes.BuildNoteEvent("", "after")
	if err == nil {
		t.Fatal("expected error for empty body, got nil")
	}
}

func TestBuildNoteEvent_InvalidPosition(t *testing.T) {
	_, err := notes.BuildNoteEvent("something", "middle")
	if err == nil {
		t.Fatal("expected error for invalid position, got nil")
	}
}

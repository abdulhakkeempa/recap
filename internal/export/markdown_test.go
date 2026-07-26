package export_test

import (
	"strings"
	"testing"
	"time"

	"github.com/abdulhakkeempa/recap/internal/export"
	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

func TestMarkdownExporter_NoStoppedAt(t *testing.T) {
	// Active (not yet stopped) session should not panic or include Stopped line.
	meta := session.New("live-proj", "zsh", "/tmp")
	events := []event.Event{
		event.SessionStart{Type: event.TypeSessionStart, Timestamp: meta.StartedAt, Project: "live-proj", Shell: "zsh", CWD: "/tmp"},
	}

	ex := export.MarkdownExporter{}
	data, err := ex.Export(events, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if strings.Contains(out, "**Stopped:**") {
		t.Error("active session should not contain Stopped line")
	}
	if !strings.Contains(out, "live-proj") {
		t.Error("missing project name")
	}
}

func TestMarkdownExporter_ExitCodeInOutput(t *testing.T) {
	meta := buildTestMeta()
	events := []event.Event{
		event.Command{
			Type:       event.TypeCommand,
			Timestamp:  fixedStart,
			Cmd:        "make build",
			ExitCode:   2,
			DurationMs: 1200,
			CWD:        "/src",
		},
	}

	ex := export.MarkdownExporter{}
	data, err := ex.Export(events, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if !strings.Contains(out, "exit `2`") {
		t.Errorf("missing exit code in output; got:\n%s", out)
	}
}

func TestMarkdownExporter_EmptyEvents(t *testing.T) {
	meta := buildTestMeta()
	ex := export.MarkdownExporter{}
	data, err := ex.Export([]event.Event{}, meta)
	if err != nil {
		t.Fatalf("Export with empty events: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty output even with no events")
	}
}

func TestMarkdownExporter_DurationInHeader(t *testing.T) {
	meta := buildTestMeta() // 10 minute session
	ex := export.MarkdownExporter{}
	data, err := ex.Export([]event.Event{}, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if !strings.Contains(string(data), "10m") {
		t.Error("expected duration in header")
	}
}

func TestMarkdownExporter_BacktickEscaping(t *testing.T) {
	meta := buildTestMeta()
	events := []event.Event{
		event.Command{
			Type:      event.TypeCommand,
			Timestamp: fixedStart,
			Cmd:       "echo `hello`",
			ExitCode:  0,
			CWD:       "/tmp",
		},
	}

	ex := export.MarkdownExporter{}
	data, err := ex.Export(events, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	// Backticks in cmd are escaped to single quotes to avoid broken markdown fences.
	if strings.Contains(string(data), "### `echo `hello``") {
		t.Error("raw backticks in heading would break markdown")
	}
}

func TestMarkdownExporter_NoteAfterPosition(t *testing.T) {
	meta := buildTestMeta()
	events := []event.Event{
		event.Note{
			Type:      event.TypeNote,
			Timestamp: fixedStart.Add(time.Minute),
			Body:      "post-deploy note",
			Position:  event.PositionAfter,
		},
	}
	ex := export.MarkdownExporter{}
	data, err := ex.Export(events, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if !strings.Contains(string(data), "post-deploy note") {
		t.Error("missing after-note body")
	}
}

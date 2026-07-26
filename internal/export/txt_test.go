package export_test

import (
	"strings"
	"testing"

	"github.com/abdulhakkeempa/recap/internal/export"
	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

func TestTXTExporter_ContainsHeader(t *testing.T) {
	ex := export.TXTExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if !strings.Contains(out, "PROJECT") {
		t.Error("txt: missing PROJECT header")
	}
	if !strings.Contains(out, "STARTED") {
		t.Error("txt: missing STARTED header")
	}
	if !strings.Contains(out, "SHELL") {
		t.Error("txt: missing SHELL header")
	}
	if !strings.Contains(out, "CWD") {
		t.Error("txt: missing CWD header")
	}
}

func TestTXTExporter_ContainsStderr(t *testing.T) {
	ex := export.TXTExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if !strings.Contains(string(data), "STDERR:") {
		t.Error("txt: missing STDERR label")
	}
	if !strings.Contains(string(data), "error: timed out") {
		t.Error("txt: missing stderr content")
	}
}

func TestTXTExporter_NoteAfter(t *testing.T) {
	meta := buildTestMeta()
	events := []event.Event{
		event.Note{
			Type:     event.TypeNote,
			Body:     "all good",
			Position: event.PositionAfter,
		},
	}
	ex := export.TXTExporter{}
	data, err := ex.Export(events, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if !strings.Contains(string(data), "NOTE [AFTER]") {
		t.Error("txt: missing NOTE [AFTER] label")
	}
}

func TestTXTExporter_NoStoppedAt(t *testing.T) {
	meta := session.New("live", "zsh", "/tmp")
	ex := export.TXTExporter{}
	data, err := ex.Export([]event.Event{}, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if strings.Contains(out, "STOPPED") {
		t.Error("txt: active session should not contain STOPPED line")
	}
}

func TestTXTExporter_DurationShown(t *testing.T) {
	meta := buildTestMeta()
	ex := export.TXTExporter{}
	data, err := ex.Export([]event.Event{}, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if !strings.Contains(string(data), "DURATION") {
		t.Error("txt: missing DURATION line for stopped session")
	}
}

func TestTXTExporter_EmptyStdout(t *testing.T) {
	meta := buildTestMeta()
	events := []event.Event{
		event.Command{
			Type:      event.TypeCommand,
			Cmd:       "true",
			ExitCode:  0,
			Stdout:    "",
			DurationMs: 1,
			CWD:       "/tmp",
		},
	}
	ex := export.TXTExporter{}
	data, err := ex.Export(events, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	// No blank stdout block should appear.
	out := string(data)
	if strings.Contains(out, "\n\n\n") {
		t.Error("txt: unexpected extra blank lines from empty stdout")
	}
}

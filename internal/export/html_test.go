package export_test

import (
	"strings"
	"testing"
	"time"

	"github.com/abdulhakkeempa/recap/internal/export"
	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

func TestHTMLExporter_ContainsNote(t *testing.T) {
	ex := export.HTMLExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if !strings.Contains(string(data), "About to apply manifests") {
		t.Error("html: missing note body")
	}
}

func TestHTMLExporter_ContainsCommand(t *testing.T) {
	ex := export.HTMLExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if !strings.Contains(out, "kubectl apply -f deploy.yaml") {
		t.Error("html: missing command text")
	}
	if !strings.Contains(out, "deployment.apps/api configured") {
		t.Error("html: missing stdout")
	}
	if !strings.Contains(out, "error: timed out") {
		t.Error("html: missing stderr")
	}
}

func TestHTMLExporter_HTMLEscaping(t *testing.T) {
	// Commands with HTML special chars must be escaped.
	meta := buildTestMeta()
	events := []event.Event{
		event.Command{
			Type:      event.TypeCommand,
			Timestamp: fixedStart,
			Cmd:       `echo "<script>alert(1)</script>"`,
			ExitCode:  0,
			CWD:       "/tmp",
		},
	}

	ex := export.HTMLExporter{}
	data, err := ex.Export(events, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if strings.Contains(out, "<script>") {
		t.Error("html: raw <script> tag not escaped — XSS risk")
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Error("html: expected escaped &lt;script&gt; in output")
	}
}

func TestHTMLExporter_NoStoppedAt(t *testing.T) {
	meta := session.New("active-proj", "bash", "/tmp")
	events := []event.Event{
		event.SessionStart{Type: event.TypeSessionStart, Timestamp: meta.StartedAt, Project: "active-proj", Shell: "bash", CWD: "/tmp"},
	}

	ex := export.HTMLExporter{}
	data, err := ex.Export(events, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if strings.Contains(out, "Stopped:") {
		t.Error("html: active session should not contain Stopped field")
	}
	if !strings.Contains(out, "active-proj") {
		t.Error("html: missing project name")
	}
}

func TestHTMLExporter_DurationShown(t *testing.T) {
	meta := buildTestMeta() // 10-minute session
	ex := export.HTMLExporter{}
	data, err := ex.Export([]event.Event{}, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if !strings.Contains(string(data), "10m") {
		t.Error("html: expected duration in output")
	}
}

func TestHTMLExporter_NoteEscaping(t *testing.T) {
	meta := buildTestMeta()
	events := []event.Event{
		event.Note{
			Type:      event.TypeNote,
			Timestamp: fixedStart.Add(time.Minute),
			Body:      `use --force <dangerous>`,
			Position:  event.PositionAfter,
		},
	}
	ex := export.HTMLExporter{}
	data, err := ex.Export(events, meta)
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if strings.Contains(out, "<dangerous>") {
		t.Error("html: note body not HTML-escaped")
	}
}

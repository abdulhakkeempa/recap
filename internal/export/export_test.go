package export_test

import (
	"strings"
	"testing"
	"time"

	"github.com/abdulhakkeempa/recap/internal/export"
	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

var (
	fixedStart = time.Date(2025, 1, 15, 9, 0, 0, 0, time.UTC)
	fixedStop  = time.Date(2025, 1, 15, 9, 10, 0, 0, time.UTC)
)

func buildTestMeta() session.Meta {
	meta := session.New("prod-deploy", "zsh", "/app")
	meta.StartedAt = fixedStart
	return meta.Finalize(fixedStop)
}

func buildTestEvents() []event.Event {
	return []event.Event{
		event.SessionStart{
			Type: event.TypeSessionStart, Timestamp: fixedStart,
			Project: "prod-deploy", Shell: "zsh", CWD: "/app",
		},
		event.Note{
			Type: event.TypeNote, Timestamp: fixedStart.Add(1 * time.Minute),
			Body: "About to apply manifests", Position: event.PositionBefore,
		},
		event.Command{
			Type: event.TypeCommand, Timestamp: fixedStart.Add(2 * time.Minute),
			Cmd: "kubectl apply -f deploy.yaml", Stdout: "deployment.apps/api configured",
			Stderr: "", ExitCode: 0, DurationMs: 312, CWD: "/app",
		},
		event.Command{
			Type: event.TypeCommand, Timestamp: fixedStart.Add(3 * time.Minute),
			Cmd: "kubectl rollout status deployment/api", Stdout: "", Stderr: "error: timed out",
			ExitCode: 1, DurationMs: 5000, CWD: "/app",
		},
		event.SessionEnd{
			Type: event.TypeSessionEnd, Timestamp: fixedStop,
		},
	}
}

// --- Markdown ---

func TestMarkdownExporter_Format(t *testing.T) {
	ex := export.MarkdownExporter{}
	if ex.Format() != "markdown" {
		t.Errorf("Format: got %q, want %q", ex.Format(), "markdown")
	}
}

func TestMarkdownExporter_ContainsProjectName(t *testing.T) {
	ex := export.MarkdownExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if !strings.Contains(string(data), "prod-deploy") {
		t.Error("markdown: missing project name")
	}
}

func TestMarkdownExporter_ContainsCommand(t *testing.T) {
	ex := export.MarkdownExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if !strings.Contains(out, "kubectl apply -f deploy.yaml") {
		t.Error("markdown: missing command")
	}
	if !strings.Contains(out, "deployment.apps/api configured") {
		t.Error("markdown: missing stdout")
	}
}

func TestMarkdownExporter_ContainsNote(t *testing.T) {
	ex := export.MarkdownExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if !strings.Contains(string(data), "About to apply manifests") {
		t.Error("markdown: missing note body")
	}
}

func TestMarkdownExporter_ContainsStderr(t *testing.T) {
	ex := export.MarkdownExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if !strings.Contains(string(data), "error: timed out") {
		t.Error("markdown: missing stderr")
	}
}

// --- HTML ---

func TestHTMLExporter_Format(t *testing.T) {
	ex := export.HTMLExporter{}
	if ex.Format() != "html" {
		t.Errorf("Format: got %q, want %q", ex.Format(), "html")
	}
}

func TestHTMLExporter_ValidDocument(t *testing.T) {
	ex := export.HTMLExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if !strings.HasPrefix(out, "<!DOCTYPE html>") {
		t.Error("html: does not start with DOCTYPE")
	}
	if !strings.HasSuffix(strings.TrimSpace(out), "</html>") {
		t.Error("html: does not end with </html>")
	}
	if !strings.Contains(out, "prod-deploy") {
		t.Error("html: missing project name")
	}
}

func TestHTMLExporter_ExitCodeClass(t *testing.T) {
	ex := export.HTMLExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if !strings.Contains(out, "exit-ok") {
		t.Error("html: missing exit-ok class")
	}
	if !strings.Contains(out, "exit-err") {
		t.Error("html: missing exit-err class")
	}
}

// --- TXT ---

func TestTXTExporter_Format(t *testing.T) {
	ex := export.TXTExporter{}
	if ex.Format() != "txt" {
		t.Errorf("Format: got %q, want %q", ex.Format(), "txt")
	}
}

func TestTXTExporter_ContainsCommand(t *testing.T) {
	ex := export.TXTExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	out := string(data)
	if !strings.Contains(out, "$ kubectl apply -f deploy.yaml") {
		t.Error("txt: missing command with $ prefix")
	}
	if !strings.Contains(out, "exit=0") {
		t.Error("txt: missing exit code")
	}
}

func TestTXTExporter_ContainsNote(t *testing.T) {
	ex := export.TXTExporter{}
	data, err := ex.Export(buildTestEvents(), buildTestMeta())
	if err != nil {
		t.Fatalf("Export: %v", err)
	}
	if !strings.Contains(string(data), "NOTE [BEFORE]") {
		t.Error("txt: missing NOTE label")
	}
}

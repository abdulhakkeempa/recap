package event_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/abdulhakkeempa/recap/pkg/event"
)

var fixedTime = time.Date(2025, 1, 15, 9, 0, 0, 0, time.UTC)

func TestMarshalUnmarshal_SessionStart(t *testing.T) {
	e := event.SessionStart{
		Type:      event.TypeSessionStart,
		Timestamp: fixedTime,
		Project:   "prod-deploy",
		Shell:     "zsh",
		CWD:       "/app",
	}

	data, err := event.Marshal(e)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	got, err := event.Unmarshal(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	s, ok := got.(event.SessionStart)
	if !ok {
		t.Fatalf("expected SessionStart, got %T", got)
	}
	if s.Project != "prod-deploy" {
		t.Errorf("project: got %q, want %q", s.Project, "prod-deploy")
	}
	if s.EventType() != event.TypeSessionStart {
		t.Errorf("event type: got %q, want %q", s.EventType(), event.TypeSessionStart)
	}
}

func TestMarshalUnmarshal_SessionEnd(t *testing.T) {
	e := event.SessionEnd{
		Type:      event.TypeSessionEnd,
		Timestamp: fixedTime,
	}

	data, err := event.Marshal(e)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	got, err := event.Unmarshal(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if _, ok := got.(event.SessionEnd); !ok {
		t.Fatalf("expected SessionEnd, got %T", got)
	}
}

func TestMarshalUnmarshal_Command(t *testing.T) {
	e := event.Command{
		Type:       event.TypeCommand,
		Timestamp:  fixedTime,
		Cmd:        "kubectl apply -f deploy.yaml",
		Stdout:     "deployment.apps/api configured",
		Stderr:     "",
		ExitCode:   0,
		DurationMs: 312,
		CWD:        "/app",
	}

	data, err := event.Marshal(e)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	got, err := event.Unmarshal(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	c, ok := got.(event.Command)
	if !ok {
		t.Fatalf("expected Command, got %T", got)
	}
	if c.Cmd != "kubectl apply -f deploy.yaml" {
		t.Errorf("cmd: got %q", c.Cmd)
	}
	if c.ExitCode != 0 {
		t.Errorf("exit_code: got %d", c.ExitCode)
	}
	if c.DurationMs != 312 {
		t.Errorf("duration_ms: got %d", c.DurationMs)
	}
}

func TestMarshalUnmarshal_Note(t *testing.T) {
	e := event.Note{
		Type:      event.TypeNote,
		Timestamp: fixedTime,
		Body:      "Had to scale replicas to 0 first",
		Position:  event.PositionBefore,
	}

	data, err := event.Marshal(e)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	got, err := event.Unmarshal(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	n, ok := got.(event.Note)
	if !ok {
		t.Fatalf("expected Note, got %T", got)
	}
	if n.Body != "Had to scale replicas to 0 first" {
		t.Errorf("body: got %q", n.Body)
	}
	if n.Position != event.PositionBefore {
		t.Errorf("position: got %q, want %q", n.Position, event.PositionBefore)
	}
}

func TestUnmarshal_UnknownType(t *testing.T) {
	data := []byte(`{"type":"unknown_future_event","ts":"2025-01-15T09:00:00Z"}`)
	_, err := event.Unmarshal(data)
	if err == nil {
		t.Fatal("expected error for unknown type, got nil")
	}
}

func TestMarshal_TypeFieldPresent(t *testing.T) {
	e := event.Command{
		Type:      event.TypeCommand,
		Timestamp: fixedTime,
		Cmd:       "ls -la",
		CWD:       "/tmp",
	}

	data, err := event.Marshal(e)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	if m["type"] != "command" {
		t.Errorf("type field: got %v, want %q", m["type"], "command")
	}
	if m["cwd"] != "/tmp" {
		t.Errorf("cwd field: got %v", m["cwd"])
	}
}

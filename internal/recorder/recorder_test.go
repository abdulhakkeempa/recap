package recorder_test

import (
	"testing"
	"time"

	"github.com/abdulhakkeempa/recap/internal/recorder"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

func TestBuildEvent_Basic(t *testing.T) {
	startMs := time.Now().Add(-500 * time.Millisecond).UnixMilli()

	e, err := recorder.BuildEvent(recorder.HookPayload{
		Cmd:       "kubectl apply -f deploy.yaml",
		ExitCode:  0,
		CWD:       "/app",
		StartedMs: startMs,
	})

	if err != nil {
		t.Fatalf("BuildEvent: %v", err)
	}
	if e.EventType() != event.TypeCommand {
		t.Errorf("event type: got %q", e.EventType())
	}
	if e.Cmd != "kubectl apply -f deploy.yaml" {
		t.Errorf("cmd: got %q", e.Cmd)
	}
	if e.ExitCode != 0 {
		t.Errorf("exit_code: got %d", e.ExitCode)
	}
	if e.CWD != "/app" {
		t.Errorf("cwd: got %q", e.CWD)
	}
	if e.DurationMs < 400 || e.DurationMs > 2000 {
		t.Errorf("duration_ms %d seems wrong (expected ~500ms)", e.DurationMs)
	}
}

func TestBuildEvent_NonZeroExitCode(t *testing.T) {
	e, err := recorder.BuildEvent(recorder.HookPayload{
		Cmd:      "false",
		ExitCode: 1,
		CWD:      "/tmp",
	})
	if err != nil {
		t.Fatalf("BuildEvent: %v", err)
	}
	if e.ExitCode != 1 {
		t.Errorf("exit_code: got %d, want 1", e.ExitCode)
	}
}

func TestBuildEvent_NoStartMs(t *testing.T) {
	// When StartedMs is 0, duration should be 0 (not negative).
	e, err := recorder.BuildEvent(recorder.HookPayload{
		Cmd:      "ls",
		ExitCode: 0,
		CWD:      "/",
	})
	if err != nil {
		t.Fatalf("BuildEvent: %v", err)
	}
	if e.DurationMs != 0 {
		t.Errorf("expected 0 duration when StartedMs is 0, got %d", e.DurationMs)
	}
}

func TestBuildEvent_EmptyCmd(t *testing.T) {
	_, err := recorder.BuildEvent(recorder.HookPayload{
		Cmd:      "",
		ExitCode: 0,
		CWD:      "/",
	})
	if err == nil {
		t.Fatal("expected error for empty command, got nil")
	}
}

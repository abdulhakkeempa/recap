package session_test

import (
	"testing"
	"time"

	"github.com/abdulhakkeempa/recap/internal/session"
)

func TestNew(t *testing.T) {
	before := time.Now().UTC()
	m := session.New("my-project", "zsh", "/home/user")
	after := time.Now().UTC()

	if m.ID == "" {
		t.Error("expected non-empty ID")
	}
	if m.Project != "my-project" {
		t.Errorf("project: got %q, want %q", m.Project, "my-project")
	}
	if m.Shell != "zsh" {
		t.Errorf("shell: got %q, want %q", m.Shell, "zsh")
	}
	if m.CWD != "/home/user" {
		t.Errorf("cwd: got %q, want %q", m.CWD, "/home/user")
	}
	if m.StartedAt.Before(before) || m.StartedAt.After(after) {
		t.Errorf("started_at %v not in expected range [%v, %v]", m.StartedAt, before, after)
	}
	if m.StoppedAt != nil {
		t.Error("new session should have nil stopped_at")
	}
}

func TestNew_UniqueIDs(t *testing.T) {
	a := session.New("proj", "bash", "/tmp")
	b := session.New("proj", "bash", "/tmp")
	if a.ID == b.ID {
		t.Error("expected unique IDs for separate sessions")
	}
}

func TestIsActive(t *testing.T) {
	m := session.New("proj", "zsh", "/tmp")
	if !m.IsActive() {
		t.Error("new session should be active")
	}

	stopped := m.Finalize(time.Now())
	if stopped.IsActive() {
		t.Error("finalized session should not be active")
	}
}

func TestFinalize(t *testing.T) {
	m := session.New("proj", "zsh", "/tmp")
	stopTime := time.Now().UTC().Add(5 * time.Minute)

	finalized := m.Finalize(stopTime)

	if finalized.StoppedAt == nil {
		t.Fatal("expected non-nil stopped_at after Finalize")
	}
	if !finalized.StoppedAt.Equal(stopTime) {
		t.Errorf("stopped_at: got %v, want %v", finalized.StoppedAt, stopTime)
	}
	// original must be unchanged
	if m.StoppedAt != nil {
		t.Error("Finalize must not mutate the original Meta")
	}
}

func TestDuration_Active(t *testing.T) {
	m := session.New("proj", "zsh", "/tmp")
	time.Sleep(2 * time.Millisecond)
	d := m.Duration()
	if d <= 0 {
		t.Error("active session duration should be > 0")
	}
}

func TestDuration_Stopped(t *testing.T) {
	m := session.New("proj", "zsh", "/tmp")
	stopTime := m.StartedAt.Add(10 * time.Minute)
	finalized := m.Finalize(stopTime)

	d := finalized.Duration()
	if d != 10*time.Minute {
		t.Errorf("duration: got %v, want 10m", d)
	}
}

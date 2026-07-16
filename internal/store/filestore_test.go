package store_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/internal/store"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

// newTestStore creates a FileStore rooted in a temp directory.
func newTestStore(t *testing.T) *store.FileStore {
	t.Helper()
	dir := t.TempDir()
	fs, err := store.New(dir)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	return fs
}

func TestAppendAndReadEvents(t *testing.T) {
	fs := newTestStore(t)

	e1 := event.SessionStart{
		Type:      event.TypeSessionStart,
		Timestamp: time.Now().UTC(),
		Project:   "test-proj",
		Shell:     "zsh",
		CWD:       "/tmp",
	}
	e2 := event.Command{
		Type:       event.TypeCommand,
		Timestamp:  time.Now().UTC(),
		Cmd:        "echo hello",
		Stdout:     "hello",
		ExitCode:   0,
		DurationMs: 5,
		CWD:        "/tmp",
	}

	if err := fs.AppendEvent("test-proj", e1); err != nil {
		t.Fatalf("AppendEvent session_start: %v", err)
	}
	if err := fs.AppendEvent("test-proj", e2); err != nil {
		t.Fatalf("AppendEvent command: %v", err)
	}

	events, err := fs.ReadEvents("test-proj")
	if err != nil {
		t.Fatalf("ReadEvents: %v", err)
	}

	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
	if events[0].EventType() != event.TypeSessionStart {
		t.Errorf("first event type: got %q", events[0].EventType())
	}
	if events[1].EventType() != event.TypeCommand {
		t.Errorf("second event type: got %q", events[1].EventType())
	}
}

func TestReadEvents_EmptyFile(t *testing.T) {
	fs := newTestStore(t)
	events, err := fs.ReadEvents("nonexistent-proj")
	if err != nil {
		t.Fatalf("ReadEvents on missing project: %v", err)
	}
	if len(events) != 0 {
		t.Errorf("expected 0 events, got %d", len(events))
	}
}

func TestWriteAndReadSessionMeta(t *testing.T) {
	fs := newTestStore(t)
	meta := session.New("my-proj", "bash", "/home/user")

	if err := fs.WriteSessionMeta(meta); err != nil {
		t.Fatalf("WriteSessionMeta: %v", err)
	}

	got, err := fs.ReadSessionMeta("my-proj")
	if err != nil {
		t.Fatalf("ReadSessionMeta: %v", err)
	}

	if got.ID != meta.ID {
		t.Errorf("id: got %q, want %q", got.ID, meta.ID)
	}
	if got.Project != "my-proj" {
		t.Errorf("project: got %q", got.Project)
	}
}

func TestListSessions_SortedDescending(t *testing.T) {
	fs := newTestStore(t)

	older := session.New("older-proj", "zsh", "/tmp")
	time.Sleep(2 * time.Millisecond)
	newer := session.New("newer-proj", "zsh", "/tmp")

	if err := fs.WriteSessionMeta(older); err != nil {
		t.Fatalf("WriteSessionMeta older: %v", err)
	}
	if err := fs.WriteSessionMeta(newer); err != nil {
		t.Fatalf("WriteSessionMeta newer: %v", err)
	}

	metas, err := fs.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}

	if len(metas) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(metas))
	}
	if metas[0].Project != "newer-proj" {
		t.Errorf("first should be newer, got %q", metas[0].Project)
	}
}

func TestListSessions_Empty(t *testing.T) {
	fs := newTestStore(t)
	metas, err := fs.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(metas) != 0 {
		t.Errorf("expected 0 sessions, got %d", len(metas))
	}
}

func TestLock_AcquireAndRelease(t *testing.T) {
	fs := newTestStore(t)

	if err := fs.AcquireLock("my-proj"); err != nil {
		t.Fatalf("AcquireLock: %v", err)
	}

	project, err := fs.ActiveProject()
	if err != nil {
		t.Fatalf("ActiveProject: %v", err)
	}
	if project != "my-proj" {
		t.Errorf("active project: got %q, want %q", project, "my-proj")
	}

	if err := fs.ReleaseLock(); err != nil {
		t.Fatalf("ReleaseLock: %v", err)
	}

	project, err = fs.ActiveProject()
	if err != nil {
		t.Fatalf("ActiveProject after release: %v", err)
	}
	if project != "" {
		t.Errorf("expected empty active project after release, got %q", project)
	}
}

func TestLock_DoubleLockErrors(t *testing.T) {
	fs := newTestStore(t)

	if err := fs.AcquireLock("proj-a"); err != nil {
		t.Fatalf("first AcquireLock: %v", err)
	}

	err := fs.AcquireLock("proj-b")
	if err == nil {
		t.Fatal("expected error on double lock, got nil")
	}
}

func TestLock_ReleaseNonExistent(t *testing.T) {
	fs := newTestStore(t)
	// Releasing when no lock exists should not error.
	if err := fs.ReleaseLock(); err != nil {
		t.Errorf("ReleaseLock with no lock: %v", err)
	}
}

func TestActiveProject_NoLock(t *testing.T) {
	fs := newTestStore(t)
	project, err := fs.ActiveProject()
	if err != nil {
		t.Fatalf("ActiveProject with no lock: %v", err)
	}
	if project != "" {
		t.Errorf("expected empty string, got %q", project)
	}
}

func TestWriteExport(t *testing.T) {
	fs := newTestStore(t)
	data := []byte("# My Export\n\nSome content.")

	path, err := fs.WriteExport("my-proj", "markdown", data)
	if err != nil {
		t.Fatalf("WriteExport: %v", err)
	}

	if filepath.Ext(path) != ".md" {
		t.Errorf("expected .md extension, got %q", filepath.Ext(path))
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading export file: %v", err)
	}
	if string(got) != string(data) {
		t.Errorf("export content mismatch")
	}
}

func TestWriteExport_Formats(t *testing.T) {
	fs := newTestStore(t)

	cases := []struct {
		format string
		ext    string
	}{
		{"markdown", ".md"},
		{"html", ".html"},
		{"txt", ".txt"},
		{"unknown", ".md"}, // fallback
	}

	for _, tc := range cases {
		path, err := fs.WriteExport("proj", tc.format, []byte("x"))
		if err != nil {
			t.Fatalf("WriteExport %q: %v", tc.format, err)
		}
		if filepath.Ext(path) != tc.ext {
			t.Errorf("format %q: expected ext %q, got %q", tc.format, tc.ext, filepath.Ext(path))
		}
	}
}

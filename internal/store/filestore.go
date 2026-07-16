package store

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

// FileStore implements Store using the local filesystem.
// Root is the base directory (defaults to ~/.recap).
type FileStore struct {
	root string
}

// New returns a FileStore rooted at dir, creating the directory tree if needed.
func New(dir string) (*FileStore, error) {
	for _, sub := range []string{
		dir,
		filepath.Join(dir, "sessions"),
		filepath.Join(dir, "exports"),
	} {
		if err := os.MkdirAll(sub, 0o700); err != nil {
			return nil, fmt.Errorf("store: creating directory %s: %w", sub, err)
		}
	}
	return &FileStore{root: dir}, nil
}

// DefaultDir returns the platform default storage root (~/.recap).
func DefaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("store: resolving home directory: %w", err)
	}
	return filepath.Join(home, ".recap"), nil
}

// sessionDir returns the directory for a specific project's data.
func (fs *FileStore) sessionDir(project string) string {
	return filepath.Join(fs.root, "sessions", project)
}

// eventsPath returns the JSONL file path for a project.
func (fs *FileStore) eventsPath(project string) string {
	return filepath.Join(fs.sessionDir(project), "events.jsonl")
}

// metaPath returns the session.json path for a project.
func (fs *FileStore) metaPath(project string) string {
	return filepath.Join(fs.sessionDir(project), "session.json")
}

// lockPath returns the path to the global active session lock file.
func (fs *FileStore) lockPath() string {
	return filepath.Join(fs.root, "active.lock")
}

// AppendEvent writes one event as a JSON line to the project's events.jsonl.
func (fs *FileStore) AppendEvent(project string, e event.Event) error {
	if err := os.MkdirAll(fs.sessionDir(project), 0o700); err != nil {
		return fmt.Errorf("store: creating session dir: %w", err)
	}

	data, err := event.Marshal(e)
	if err != nil {
		return fmt.Errorf("store: marshalling event: %w", err)
	}

	f, err := os.OpenFile(fs.eventsPath(project), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("store: opening events file: %w", err)
	}
	defer f.Close()

	if _, err := fmt.Fprintf(f, "%s\n", data); err != nil {
		return fmt.Errorf("store: writing event: %w", err)
	}
	return nil
}

// ReadEvents reads and deserializes all events from the project's events.jsonl.
func (fs *FileStore) ReadEvents(project string) ([]event.Event, error) {
	f, err := os.Open(fs.eventsPath(project))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("store: opening events file: %w", err)
	}
	defer f.Close()

	var events []event.Event
	scanner := bufio.NewScanner(f)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		e, err := event.Unmarshal([]byte(text))
		if err != nil {
			return nil, fmt.Errorf("store: parsing line %d: %w", line, err)
		}
		events = append(events, e)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("store: reading events file: %w", err)
	}
	return events, nil
}

// WriteSessionMeta persists session.Meta as JSON to session.json.
func (fs *FileStore) WriteSessionMeta(meta session.Meta) error {
	if err := os.MkdirAll(fs.sessionDir(meta.Project), 0o700); err != nil {
		return fmt.Errorf("store: creating session dir: %w", err)
	}

	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return fmt.Errorf("store: marshalling session meta: %w", err)
	}

	if err := os.WriteFile(fs.metaPath(meta.Project), data, 0o600); err != nil {
		return fmt.Errorf("store: writing session meta: %w", err)
	}
	return nil
}

// ReadSessionMeta reads and deserializes session.json for the given project.
func (fs *FileStore) ReadSessionMeta(project string) (session.Meta, error) {
	data, err := os.ReadFile(fs.metaPath(project))
	if err != nil {
		return session.Meta{}, fmt.Errorf("store: reading session meta: %w", err)
	}

	var meta session.Meta
	if err := json.Unmarshal(data, &meta); err != nil {
		return session.Meta{}, fmt.Errorf("store: parsing session meta: %w", err)
	}
	return meta, nil
}

// ListSessions returns metadata for all known sessions, sorted by start time descending.
func (fs *FileStore) ListSessions() ([]session.Meta, error) {
	sessionsDir := filepath.Join(fs.root, "sessions")
	entries, err := os.ReadDir(sessionsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("store: reading sessions directory: %w", err)
	}

	var metas []session.Meta
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		meta, err := fs.ReadSessionMeta(entry.Name())
		if err != nil {
			// Skip sessions with missing or corrupt metadata.
			continue
		}
		metas = append(metas, meta)
	}

	sort.Slice(metas, func(i, j int) bool {
		return metas[i].StartedAt.After(metas[j].StartedAt)
	})
	return metas, nil
}

// AcquireLock creates active.lock containing the project name.
// Returns an error if a lock already exists.
func (fs *FileStore) AcquireLock(project string) error {
	path := fs.lockPath()

	// O_EXCL ensures atomic creation — fails if the file already exists.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if os.IsExist(err) {
			existing, _ := os.ReadFile(path)
			return fmt.Errorf("store: session already active for project %q", strings.TrimSpace(string(existing)))
		}
		return fmt.Errorf("store: acquiring lock: %w", err)
	}
	defer f.Close()

	if _, err := fmt.Fprint(f, project); err != nil {
		return fmt.Errorf("store: writing lock: %w", err)
	}
	return nil
}

// ReleaseLock removes active.lock.
func (fs *FileStore) ReleaseLock() error {
	if err := os.Remove(fs.lockPath()); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("store: releasing lock: %w", err)
	}
	return nil
}

// ActiveProject returns the project name from active.lock,
// or an empty string if no session is currently active.
func (fs *FileStore) ActiveProject() (string, error) {
	data, err := os.ReadFile(fs.lockPath())
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("store: reading lock: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

// WriteExport writes export bytes to ~/.recap/exports/ and returns the full path.
// The filename pattern is <project>-<YYYY-MM-DD>.<ext>.
func (fs *FileStore) WriteExport(project, format string, data []byte) (string, error) {
	ext := formatExtension(format)
	date := time.Now().UTC().Format("2006-01-02")
	filename := fmt.Sprintf("%s-%s.%s", project, date, ext)
	path := filepath.Join(fs.root, "exports", filename)

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", fmt.Errorf("store: writing export: %w", err)
	}
	return path, nil
}

// formatExtension maps a format name to its file extension.
func formatExtension(format string) string {
	switch format {
	case "html":
		return "html"
	case "txt":
		return "txt"
	default:
		return "md"
	}
}

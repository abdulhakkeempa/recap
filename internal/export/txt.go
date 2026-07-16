package export

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

// TXTExporter renders a session as plain text.
type TXTExporter struct{}

func (TXTExporter) Format() string { return "txt" }

func (TXTExporter) Export(events []event.Event, meta session.Meta) ([]byte, error) {
	var b bytes.Buffer
	sep := strings.Repeat("─", 60)

	fmt.Fprintf(&b, "%s\n", sep)
	fmt.Fprintf(&b, "PROJECT : %s\n", meta.Project)
	fmt.Fprintf(&b, "STARTED : %s\n", meta.StartedAt.Format("2006-01-02 15:04:05 UTC"))
	if meta.StoppedAt != nil {
		fmt.Fprintf(&b, "STOPPED : %s\n", meta.StoppedAt.Format("2006-01-02 15:04:05 UTC"))
		fmt.Fprintf(&b, "DURATION: %s\n", formatDuration(meta.Duration()))
	}
	fmt.Fprintf(&b, "SHELL   : %s\n", meta.Shell)
	fmt.Fprintf(&b, "CWD     : %s\n", meta.CWD)
	fmt.Fprintf(&b, "%s\n\n", sep)

	for _, e := range events {
		switch v := e.(type) {
		case event.SessionStart, event.SessionEnd:
			continue

		case event.Note:
			fmt.Fprintf(&b, "NOTE [%s]: %s\n\n", strings.ToUpper(string(v.Position)), v.Body)

		case event.Command:
			fmt.Fprintf(&b, "$ %s\n", v.Cmd)
			fmt.Fprintf(&b, "  time=%s exit=%d duration=%dms cwd=%s\n",
				v.Timestamp.Format("15:04:05"), v.ExitCode, v.DurationMs, v.CWD)
			if strings.TrimSpace(v.Stdout) != "" {
				fmt.Fprintf(&b, "%s\n", strings.TrimRight(v.Stdout, "\n"))
			}
			if strings.TrimSpace(v.Stderr) != "" {
				fmt.Fprintf(&b, "STDERR: %s\n", strings.TrimRight(v.Stderr, "\n"))
			}
			fmt.Fprintln(&b)
		}
	}

	return b.Bytes(), nil
}

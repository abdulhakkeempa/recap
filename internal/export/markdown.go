package export

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

// MarkdownExporter renders a session as a Markdown document.
type MarkdownExporter struct{}

func (MarkdownExporter) Format() string { return "markdown" }

func (MarkdownExporter) Export(events []event.Event, meta session.Meta) ([]byte, error) {
	var b bytes.Buffer

	// Header
	fmt.Fprintf(&b, "# %s\n\n", meta.Project)
	fmt.Fprintf(&b, "**Started:** %s  \n", meta.StartedAt.Format("2006-01-02 15:04:05 UTC"))
	if meta.StoppedAt != nil {
		fmt.Fprintf(&b, "**Stopped:** %s  \n", meta.StoppedAt.Format("2006-01-02 15:04:05 UTC"))
		fmt.Fprintf(&b, "**Duration:** %s  \n", formatDuration(meta.Duration()))
	}
	fmt.Fprintf(&b, "**Shell:** %s  \n", meta.Shell)
	fmt.Fprintf(&b, "**Working directory:** %s  \n", meta.CWD)
	fmt.Fprintf(&b, "\n---\n\n")

	// Events
	for _, e := range events {
		switch v := e.(type) {
		case event.SessionStart, event.SessionEnd:
			// omitted — already in the header
			continue

		case event.Note:
			if v.Position == event.PositionBefore {
				fmt.Fprintf(&b, "> 📝 %s\n\n", v.Body)
			} else {
				fmt.Fprintf(&b, "> 📝 %s\n\n", v.Body)
			}

		case event.Command:
			// Timestamp + cwd context
			fmt.Fprintf(&b, "### `%s`\n\n", escapeBackticks(v.Cmd))
			fmt.Fprintf(&b, "_`%s` — exit `%d` — %dms_\n\n",
				v.Timestamp.Format("15:04:05"), v.ExitCode, v.DurationMs)

			if strings.TrimSpace(v.Stdout) != "" {
				fmt.Fprintf(&b, "```\n%s\n```\n\n", strings.TrimRight(v.Stdout, "\n"))
			}
			if strings.TrimSpace(v.Stderr) != "" {
				fmt.Fprintf(&b, "**stderr:**\n```\n%s\n```\n\n", strings.TrimRight(v.Stderr, "\n"))
			}
		}
	}

	return b.Bytes(), nil
}

func escapeBackticks(s string) string {
	return strings.ReplaceAll(s, "`", "'")
}

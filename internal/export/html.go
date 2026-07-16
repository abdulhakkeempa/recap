package export

import (
	"bytes"
	"fmt"
	"html"
	"strings"

	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/pkg/event"
)

// HTMLExporter renders a session as a self-contained HTML document.
// No external CSS or JS dependencies.
type HTMLExporter struct{}

func (HTMLExporter) Format() string { return "html" }

func (HTMLExporter) Export(events []event.Event, meta session.Meta) ([]byte, error) {
	var b bytes.Buffer

	fmt.Fprintf(&b, htmlHeader, html.EscapeString(meta.Project))

	fmt.Fprintf(&b, "<h1>%s</h1>\n", html.EscapeString(meta.Project))
	fmt.Fprintf(&b, "<div class=\"meta\">\n")
	fmt.Fprintf(&b, "  <span><b>Started:</b> %s</span>\n", meta.StartedAt.Format("2006-01-02 15:04:05 UTC"))
	if meta.StoppedAt != nil {
		fmt.Fprintf(&b, "  <span><b>Stopped:</b> %s</span>\n", meta.StoppedAt.Format("2006-01-02 15:04:05 UTC"))
		fmt.Fprintf(&b, "  <span><b>Duration:</b> %s</span>\n", formatDuration(meta.Duration()))
	}
	fmt.Fprintf(&b, "  <span><b>Shell:</b> %s</span>\n", html.EscapeString(meta.Shell))
	fmt.Fprintf(&b, "  <span><b>CWD:</b> %s</span>\n", html.EscapeString(meta.CWD))
	fmt.Fprintf(&b, "</div>\n<hr>\n")

	for _, e := range events {
		switch v := e.(type) {
		case event.SessionStart, event.SessionEnd:
			continue

		case event.Note:
			fmt.Fprintf(&b, "<blockquote class=\"note\">📝 %s</blockquote>\n", html.EscapeString(v.Body))

		case event.Command:
			exitClass := "exit-ok"
			if v.ExitCode != 0 {
				exitClass = "exit-err"
			}
			fmt.Fprintf(&b, "<div class=\"command\">\n")
			fmt.Fprintf(&b, "  <div class=\"cmd-header\">\n")
			fmt.Fprintf(&b, "    <code class=\"cmd\">%s</code>\n", html.EscapeString(v.Cmd))
			fmt.Fprintf(&b, "    <span class=\"cmd-meta\">%s &mdash; <span class=\"%s\">exit %d</span> &mdash; %dms</span>\n",
				v.Timestamp.Format("15:04:05"), exitClass, v.ExitCode, v.DurationMs)
			fmt.Fprintf(&b, "  </div>\n")
			if strings.TrimSpace(v.Stdout) != "" {
				fmt.Fprintf(&b, "  <pre class=\"output\">%s</pre>\n", html.EscapeString(strings.TrimRight(v.Stdout, "\n")))
			}
			if strings.TrimSpace(v.Stderr) != "" {
				fmt.Fprintf(&b, "  <pre class=\"stderr\">%s</pre>\n", html.EscapeString(strings.TrimRight(v.Stderr, "\n")))
			}
			fmt.Fprintf(&b, "</div>\n")
		}
	}

	fmt.Fprint(&b, htmlFooter)
	return b.Bytes(), nil
}

const htmlHeader = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>%s</title>
<style>
  body { font-family: -apple-system, "Segoe UI", system-ui, sans-serif; max-width: 860px; margin: 40px auto; padding: 0 20px; color: #1f2328; line-height: 1.6; }
  h1 { font-size: 1.6rem; margin-bottom: 4px; }
  .meta { color: #57606a; font-size: 0.85rem; display: flex; gap: 16px; flex-wrap: wrap; margin-bottom: 16px; }
  hr { border: none; border-top: 1px solid #e5e7eb; margin: 20px 0; }
  .command { background: #f7f8fa; border: 1px solid #e5e7eb; border-radius: 6px; padding: 14px 16px; margin-bottom: 16px; }
  .cmd-header { display: flex; align-items: baseline; gap: 12px; flex-wrap: wrap; margin-bottom: 8px; }
  code.cmd { font-size: 0.9rem; font-weight: 600; background: none; }
  .cmd-meta { font-size: 0.78rem; color: #57606a; }
  .exit-ok { color: #22c55e; font-weight: 600; }
  .exit-err { color: #ef4444; font-weight: 600; }
  pre.output { margin: 0; font-size: 0.82rem; white-space: pre-wrap; word-break: break-word; color: #1f2328; }
  pre.stderr { margin: 0; font-size: 0.82rem; white-space: pre-wrap; word-break: break-word; color: #ef4444; }
  blockquote.note { border-left: 3px solid #3b82d4; margin: 0 0 16px; padding: 8px 16px; color: #57606a; font-style: italic; background: #f7f8fa; }
</style>
</head>
<body>
`

const htmlFooter = `</body>
</html>
`

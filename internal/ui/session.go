package ui

import (
	"fmt"
	"os"
	"time"

	"github.com/abdulhakkeempa/recap/internal/session"
)

// PrintStarted renders the confirmation output after recap start succeeds.
func PrintStarted(meta session.Meta) {
	fmt.Println()
	fmt.Println(Success.Render("✓ Session started"))
	fmt.Println(Separator.String())
	fmt.Println(row("project", Accent.Render(meta.Project)))
	fmt.Println(row("shell", meta.Shell))
	fmt.Println(row("cwd", meta.CWD))
	fmt.Println(row("id", Muted.Render(meta.ID)))
	fmt.Println(Separator.String())
	fmt.Println(Muted.Render("  Run commands normally. Recap is recording."))
	fmt.Println()
}

// PrintStopped renders the summary output after recap stop succeeds.
func PrintStopped(meta session.Meta, eventCount int) {
	fmt.Println()
	fmt.Println(Success.Render("✓ Session stopped"))
	fmt.Println(Separator.String())
	fmt.Println(row("project", Accent.Render(meta.Project)))
	fmt.Println(row("duration", formatDuration(meta.Duration())))
	fmt.Println(row("commands", fmt.Sprintf("%d recorded", eventCount)))
	fmt.Println(Separator.String())
	fmt.Println(Muted.Render("  Run `recap export` to generate documentation."))
	fmt.Println()
}

// PrintError writes a styled error line to stderr.
func PrintError(msg string) {
	fmt.Fprintln(os.Stderr, ErrorStyle.Render("✗ "+msg))
}

// row renders a label/value pair with consistent alignment.
func row(label, value string) string {
	return Label.Render(label) + Value.Render(value)
}

// formatDuration produces a human-readable duration string.
func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60

	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

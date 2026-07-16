// Package ui provides Lip Gloss styles and print helpers for the Recap CLI.
// It depends only on lipgloss — never on internal business logic packages.
package ui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// renderer is a lipgloss Renderer that forces true-colour output.
// This guarantees hex values are sent verbatim on capable terminals and
// degrade predictably (nearest ANSI-256 colour) on legacy ones, regardless
// of the $COLORTERM / $TERM environment variable reported by the terminal.
var renderer = lipgloss.NewRenderer(os.Stdout, termenv.WithProfile(termenv.TrueColor))

// Palette — adaptive pairs so colours look correct on both dark and light
// terminal themes. First value = dark background, second = light background.
var (
	colorAccent = lipgloss.AdaptiveColor{Dark: "#3b82d4", Light: "#1d5fa8"}  // blue
	colorSuccess = lipgloss.AdaptiveColor{Dark: "#22c55e", Light: "#15803d"} // green
	colorError   = lipgloss.AdaptiveColor{Dark: "#ef4444", Light: "#b91c1c"} // red
	colorMuted   = lipgloss.AdaptiveColor{Dark: "#8b949e", Light: "#57606a"} // grey
	colorBold    = lipgloss.AdaptiveColor{Dark: "#e6edf3", Light: "#1f2328"} // near-white / near-black
)

// Styles used across commands.
var (
	// Label is a right-aligned dim key, e.g. "project".
	Label = renderer.NewStyle().
		Foreground(colorMuted).
		Width(10).
		Align(lipgloss.Right)

	// Value is the plain content next to a label.
	Value = renderer.NewStyle().
		Foreground(colorBold).
		PaddingLeft(2)

	// Accent highlights the important value (project name, path).
	Accent = renderer.NewStyle().
		Foreground(colorAccent).
		Bold(true)

	// Success is a green checkmark prefix line.
	Success = renderer.NewStyle().
		Foreground(colorSuccess).
		Bold(true)

	// ErrorStyle is a red error prefix.
	ErrorStyle = renderer.NewStyle().
		Foreground(colorError).
		Bold(true)

	// Muted renders secondary information.
	Muted = renderer.NewStyle().
		Foreground(colorMuted)

	// Separator is a subtle horizontal rule.
	Separator = renderer.NewStyle().
		Foreground(colorMuted).
		SetString("─────────────────────────────")
)

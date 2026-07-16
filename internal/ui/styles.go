// Package ui provides Lip Gloss styles and print helpers for the Recap CLI.
// It depends only on lipgloss — never on internal business logic packages.
package ui

import "github.com/charmbracelet/lipgloss"

// Palette — two accent colours, one error, one muted.
var (
	colorAccent  = lipgloss.Color("#3b82d4") // blue
	colorSuccess = lipgloss.Color("#22c55e") // green
	colorError   = lipgloss.Color("#ef4444") // red
	colorMuted   = lipgloss.Color("#57606a") // grey
	colorBold    = lipgloss.Color("#1f2328") // near-black
)

// Styles used across commands.
var (
	// Label is a right-aligned dim key, e.g. "project".
	Label = lipgloss.NewStyle().
		Foreground(colorMuted).
		Width(10).
		Align(lipgloss.Right)

	// Value is the plain content next to a label.
	Value = lipgloss.NewStyle().
		Foreground(colorBold).
		PaddingLeft(2)

	// Accent highlights the important value (project name, path).
	Accent = lipgloss.NewStyle().
		Foreground(colorAccent).
		Bold(true)

	// Success is a green checkmark prefix line.
	Success = lipgloss.NewStyle().
		Foreground(colorSuccess).
		Bold(true)

	// ErrorStyle is a red error prefix.
	ErrorStyle = lipgloss.NewStyle().
		Foreground(colorError).
		Bold(true)

	// Muted renders secondary information.
	Muted = lipgloss.NewStyle().
		Foreground(colorMuted)

	// Separator is a subtle horizontal rule.
	Separator = lipgloss.NewStyle().
		Foreground(colorMuted).
		SetString("─────────────────────────────")
)

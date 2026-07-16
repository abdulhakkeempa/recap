package ui

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

// FormatOption is a single entry shown in the format picker.
type FormatOption struct {
	Label       string // display label, e.g. "markdown (.md)"
	Value       string // internal key, e.g. "markdown"
	Description string // short hint shown when selected
}

// DefaultFormatOptions is the ordered list presented to the user.
var DefaultFormatOptions = []FormatOption{
	{Label: "markdown (.md)", Value: "markdown", Description: "GitHub-flavoured Markdown"},
	{Label: "html", Value: "html", Description: "Standalone HTML page"},
	{Label: "txt", Value: "txt", Description: "Plain text"},
}

// pickerModel is the bubbletea model for the format picker.
type pickerModel struct {
	options  []FormatOption
	cursor   int
	chosen   string
	quitting bool
}

var (
	pickerCursor   = renderer.NewStyle().Foreground(colorAccent).Bold(true)
	pickerSelected = renderer.NewStyle().Foreground(colorBold).Bold(true)
	pickerNormal   = renderer.NewStyle().Foreground(colorMuted)
	pickerHint     = renderer.NewStyle().Foreground(colorMuted).Italic(true)
	pickerTitle    = renderer.NewStyle().Foreground(colorBold).Bold(true).MarginBottom(1)
)

func (m pickerModel) Init() tea.Cmd { return nil }

func (m pickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.options)-1 {
				m.cursor++
			}
		case "enter", " ":
			m.chosen = m.options[m.cursor].Value
			m.quitting = true
			return m, tea.Quit
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m pickerModel) View() string {
	if m.quitting {
		return ""
	}

	out := pickerTitle.Render("Choose an export format:") + "\n\n"
	for i, opt := range m.options {
		if i == m.cursor {
			out += pickerCursor.Render("›") + " " + pickerSelected.Render(opt.Label)
			out += "  " + pickerHint.Render(opt.Description)
		} else {
			out += "  " + pickerNormal.Render(opt.Label)
		}
		out += "\n"
	}
	out += "\n" + pickerHint.Render("↑/↓ to move · enter to select · q to cancel")
	return out
}

// PickFormat launches an interactive format picker and returns the chosen
// format value (e.g. "markdown"), or an empty string if the user cancelled.
func PickFormat() (string, error) {
	m := pickerModel{options: DefaultFormatOptions}
	p := tea.NewProgram(m, tea.WithOutput(os.Stdout))
	result, err := p.Run()
	if err != nil {
		return "", fmt.Errorf("format picker: %w", err)
	}
	return result.(pickerModel).chosen, nil
}

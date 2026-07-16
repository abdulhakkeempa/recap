package ui

import (
	"fmt"

	"github.com/abdulhakkeempa/recap/pkg/event"
)

// PrintNoteAdded renders confirmation after a note is saved.
func PrintNoteAdded(n event.Note) {
	fmt.Println()
	fmt.Println(Success.Render("✓ Note saved"))
	fmt.Println(Separator.String())
	fmt.Println(row("position", string(n.Position)))
	fmt.Println(row("message", n.Body))
	fmt.Println(Separator.String())
	fmt.Println()
}

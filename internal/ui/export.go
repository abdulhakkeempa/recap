package ui

import "fmt"

// PrintExported renders the success output after recap export completes.
func PrintExported(project, format, path string) {
	fmt.Println()
	fmt.Println(Success.Render("✓ Export complete"))
	fmt.Println(Separator.String())
	fmt.Println(row("project", Accent.Render(project)))
	fmt.Println(row("format", format))
	fmt.Println(row("path", path))
	fmt.Println(Separator.String())
	fmt.Println()
}

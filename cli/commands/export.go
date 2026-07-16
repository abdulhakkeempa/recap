package commands

import (
	"fmt"
	"os"

	"github.com/abdulhakkeempa/recap/internal/export"
	"github.com/abdulhakkeempa/recap/internal/store"
	"github.com/abdulhakkeempa/recap/internal/ui"
	"github.com/spf13/cobra"
)

func newExportCmd(s store.Store) *cobra.Command {
	// Registry of available exporters keyed by format name.
	exporters := map[string]export.Exporter{
		"markdown": export.MarkdownExporter{},
		"html":     export.HTMLExporter{},
		"txt":      export.TXTExporter{},
	}

	cmd := &cobra.Command{
		Use:   "export [project]",
		Short: "Export a session to a document",
		Long:  "Export a recorded session to Markdown, HTML, or plain text.\nDefaults to the active session if no project is specified.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			format, _ := cmd.Flags().GetString("format")

			// If --format was not explicitly set, show the interactive picker.
			if !cmd.Flags().Changed("format") {
				picked, err := ui.PickFormat()
				if err != nil {
					return err
				}
				if picked == "" {
					// User cancelled (q / ctrl+c).
					return nil
				}
				format = picked
			}

			exporter, ok := exporters[format]
			if !ok {
				ui.PrintError(fmt.Sprintf("unknown format %q — supported: markdown, html, txt", format))
				os.Exit(1)
			}

			// Resolve project: explicit arg or active session.
			var project string
			if len(args) == 1 {
				project = args[0]
			} else {
				active, err := s.ActiveProject()
				if err != nil {
					return err
				}
				if active == "" {
					ui.PrintError("no active session — specify a project name or run `recap start <project>` first")
					os.Exit(1)
				}
				project = active
			}

			meta, err := s.ReadSessionMeta(project)
			if err != nil {
				return fmt.Errorf("reading session metadata: %w", err)
			}

			events, err := s.ReadEvents(project)
			if err != nil {
				return fmt.Errorf("reading events: %w", err)
			}

			data, err := exporter.Export(events, meta)
			if err != nil {
				return fmt.Errorf("rendering export: %w", err)
			}

			path, err := s.WriteExport(project, format, data)
			if err != nil {
				return fmt.Errorf("writing export: %w", err)
			}

			ui.PrintExported(project, format, path)
			return nil
		},
	}

	cmd.Flags().String("format", "markdown", "Export format: markdown, html, txt")
	return cmd
}

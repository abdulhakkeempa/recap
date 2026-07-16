package commands

import (
	"fmt"
	"os"

	"github.com/abdulhakkeempa/recap/internal/notes"
	"github.com/abdulhakkeempa/recap/internal/store"
	"github.com/abdulhakkeempa/recap/internal/ui"
	"github.com/spf13/cobra"
)

func newNoteCmd(s store.Store) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "note <message>",
		Short: "Attach a note to the active session",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			project, err := s.ActiveProject()
			if err != nil {
				return err
			}
			if project == "" {
				ui.PrintError("no active session — run `recap start <project>` first")
				os.Exit(1)
			}

			before, _ := cmd.Flags().GetBool("before")
			position := "after"
			if before {
				position = "before"
			}

			note, err := notes.BuildNoteEvent(args[0], position)
			if err != nil {
				return fmt.Errorf("building note: %w", err)
			}

			if err := s.AppendEvent(project, note); err != nil {
				return fmt.Errorf("saving note: %w", err)
			}

			ui.PrintNoteAdded(note)
			return nil
		},
	}

	cmd.Flags().Bool("before", false, "Place note before the next command")

	return cmd
}

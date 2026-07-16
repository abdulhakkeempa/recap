package commands

import (
	"fmt"
	"os"
	"time"

	"github.com/abdulhakkeempa/recap/internal/store"
	"github.com/abdulhakkeempa/recap/internal/ui"
	"github.com/abdulhakkeempa/recap/pkg/event"
	"github.com/spf13/cobra"
)

func newStopCmd(s store.Store) *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the active recording session",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			project, err := s.ActiveProject()
			if err != nil {
				return err
			}
			if project == "" {
				ui.PrintError("no active session — run `recap start <project>` first")
				os.Exit(1)
			}

			now := time.Now().UTC()

			if err := s.AppendEvent(project, event.SessionEnd{
				Type:      event.TypeSessionEnd,
				Timestamp: now,
			}); err != nil {
				return fmt.Errorf("writing session_end event: %w", err)
			}

			meta, err := s.ReadSessionMeta(project)
			if err != nil {
				return fmt.Errorf("reading session metadata: %w", err)
			}

			finalized := meta.Finalize(now)
			if err := s.WriteSessionMeta(finalized); err != nil {
				return fmt.Errorf("finalising session metadata: %w", err)
			}

			if err := s.ReleaseLock(); err != nil {
				return err
			}

			events, err := s.ReadEvents(project)
			if err != nil {
				return fmt.Errorf("reading events: %w", err)
			}

			ui.PrintStopped(finalized, countCommands(events))
			return nil
		},
	}
}

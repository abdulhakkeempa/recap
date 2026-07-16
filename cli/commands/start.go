package commands

import (
	"fmt"
	"os"

	"github.com/abdulhakkeempa/recap/internal/session"
	"github.com/abdulhakkeempa/recap/internal/store"
	"github.com/abdulhakkeempa/recap/internal/ui"
	"github.com/abdulhakkeempa/recap/pkg/event"
	"github.com/spf13/cobra"
)

func newStartCmd(s store.Store) *cobra.Command {
	return &cobra.Command{
		Use:   "start <project>",
		Short: "Start a new recording session",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			project := args[0]

			// Reject if a session is already active.
			active, err := s.ActiveProject()
			if err != nil {
				return err
			}
			if active != "" {
				ui.PrintError(fmt.Sprintf("session %q is already active — run `recap stop` first", active))
				os.Exit(1)
			}

			// Detect current shell and working directory.
			shell := detectShell()
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("getting working directory: %w", err)
			}

			meta := session.New(project, shell, cwd)

			if err := s.AcquireLock(project); err != nil {
				return err
			}
			if err := s.WriteSessionMeta(meta); err != nil {
				_ = s.ReleaseLock()
				return err
			}
			if err := s.AppendEvent(project, event.SessionStart{
				Type:      event.TypeSessionStart,
				Timestamp: meta.StartedAt,
				Project:   project,
				Shell:     shell,
				CWD:       cwd,
			}); err != nil {
				_ = s.ReleaseLock()
				return err
			}

			ui.PrintStarted(meta)
			return nil
		},
	}
}

// detectShell returns the name of the current shell from $SHELL,
// falling back to "unknown" if the env var is not set.
func detectShell() string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		return "unknown"
	}
	// Return just the binary name, e.g. "zsh" not "/bin/zsh".
	for i := len(shell) - 1; i >= 0; i-- {
		if shell[i] == '/' {
			return shell[i+1:]
		}
	}
	return shell
}

// countCommands returns the number of command events in a slice.
func countCommands(events []event.Event) int {
	n := 0
	for _, e := range events {
		if e.EventType() == event.TypeCommand {
			n++
		}
	}
	return n
}


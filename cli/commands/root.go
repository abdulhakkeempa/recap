// Package commands defines all Cobra commands for the Recap CLI.
// Each command is a thin wiring layer — no business logic lives here.
// Business logic lives in the internal/* packages.
package commands

import (
	"github.com/abdulhakkeempa/recap/internal/store"
	"github.com/spf13/cobra"
)

// Execute builds the root command tree and runs it.
// The store is constructed in main.go and injected here.
func Execute(s store.Store) error {
	root := newRootCmd(s)
	return root.Execute()
}

func newRootCmd(s store.Store) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recap",
		Short: "Record terminal sessions, capture knowledge.",
		Long: `Recap records your terminal sessions and converts them into
structured documentation. Think of it as Git for engineering sessions.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.AddCommand(
		newStartCmd(s),
		newStopCmd(s),
		newNoteCmd(s),
		newExportCmd(s),
		newInitCmd(),
		newRecordCmd(s),
	)

	return cmd
}

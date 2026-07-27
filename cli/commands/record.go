package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/abdulhakkeempa/recap/internal/recorder"
	"github.com/abdulhakkeempa/recap/internal/store"
	"github.com/spf13/cobra"
)

func newRecordCmd(s store.Store) *cobra.Command {
	cmd := &cobra.Command{
		Use:    "record",
		Short:  "Record a shell command event (called by shell hooks)",
		Hidden: true, // not shown in help — for internal hook use only
		RunE: func(cmd *cobra.Command, args []string) error {
			project, err := s.ActiveProject()
			if err != nil {
				return err
			}
			// Silently no-op when no session is active.
			if project == "" {
				return nil
			}

			cmdStr, _ := cmd.Flags().GetString("cmd")
			exitCode, _ := cmd.Flags().GetInt("exit-code")
			cwd, _ := cmd.Flags().GetString("cwd")
			startMs, _ := cmd.Flags().GetInt64("start-ms")

			if cmdStr == "" {
				return nil // nothing to record
			}

			// Skip the recap record call itself to avoid self-recording.
			// Match both bare "recap ..." and full-path "/usr/local/bin/recap ..."
			// invocations so the guard works regardless of how the binary is called.
			fields := strings.Fields(cmdStr)
			if len(fields) > 0 && (fields[0] == "recap" || strings.HasSuffix(fields[0], "/recap")) {
				return nil
			}

			e, err := recorder.BuildEvent(recorder.HookPayload{
				Cmd:       cmdStr,
				ExitCode:  exitCode,
				CWD:       cwd,
				StartedMs: startMs,
			})
			if err != nil {
				// Non-fatal: log to stderr but don't surface to the shell prompt.
				fmt.Fprintf(os.Stderr, "recap: %v\n", err)
				return nil
			}

			if err := s.AppendEvent(project, e); err != nil {
				fmt.Fprintf(os.Stderr, "recap: %v\n", err)
			}
			return nil
		},
	}

	cmd.Flags().String("cmd", "", "Command string")
	cmd.Flags().Int("exit-code", 0, "Exit code of the command")
	cmd.Flags().String("cwd", "", "Working directory when the command ran")
	cmd.Flags().Int64("start-ms", 0, "Unix millisecond timestamp when the command started")

	return cmd
}

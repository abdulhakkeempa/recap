package commands

import (
	"embed"
	"fmt"
	"os"

	"github.com/abdulhakkeempa/recap/internal/ui"
	"github.com/spf13/cobra"
)

//go:embed shells
var shellScripts embed.FS

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init <shell>",
		Short: "Print shell integration hooks to eval in your shell config",
		Long: `Print shell hooks for your shell. Add to your shell config:

  # zsh (~/.zshrc)
  eval "$(recap init zsh)"

  # bash (~/.bashrc)
  source <(recap init bash)`,
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"zsh", "bash"},
		RunE: func(cmd *cobra.Command, args []string) error {
			shell := args[0]
			switch shell {
			case "zsh", "bash":
				// valid
			default:
				ui.PrintError(fmt.Sprintf("unsupported shell %q — supported: zsh, bash", shell))
				os.Exit(1)
			}

			data, err := shellScripts.ReadFile("shells/" + shell + ".sh")
			if err != nil {
				return fmt.Errorf("reading init script: %w", err)
			}

			fmt.Print(string(data))
			return nil
		},
	}
}


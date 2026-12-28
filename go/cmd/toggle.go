package cmd

import (
	"github.com/mieubrisse/cmdk/internal/toggles"
	"github.com/spf13/cobra"
)

var toggleCmd = &cobra.Command{
	Use:    "toggle <toggles-dir> <toggle>",
	Short:  "Flip a toggle of a running cmdk (called by fzf)",
	Hidden: true,
	Args:   cobra.ExactArgs(2),
	RunE: func(command *cobra.Command, args []string) error {
		return toggles.Open(args[0]).Flip(toggles.Toggle(args[1]))
	},
}

func init() {
	rootCmd.AddCommand(toggleCmd)
}

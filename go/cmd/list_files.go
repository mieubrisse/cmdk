package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/mieubrisse/cmdk/internal/listing"
	"github.com/mieubrisse/cmdk/internal/toggles"
	"github.com/mieubrisse/stacktrace"
	"github.com/spf13/cobra"
)

var listFilesCmd = &cobra.Command{
	Use:   "list-files",
	Short: "List files for fzf selection",
	Long:  "Lists files from the current directory, HOME, and root.\nUseful as FZF_CTRL_T_COMMAND for fzf shell integration.",
	RunE:  runListFiles,
}

var (
	listFlagPWDOnly    bool
	listFlagSubdirs    bool
	listFlagTogglesDir string
)

// Set only when `cmdk run` lists files for its own fzf
const togglesDirFlagName = "toggles-dir"

func init() {
	listFilesCmd.Flags().BoolVarP(&listFlagPWDOnly, "pwd-only", "o", false, "List current directory only")
	listFilesCmd.Flags().BoolVarP(&listFlagSubdirs, "subdirs", "s", false, "List subdirectories recursively")
	listFilesCmd.Flags().StringVar(&listFlagTogglesDir, togglesDirFlagName, "", "Apply the toggles of a running cmdk, and print their state as the first line")
	if err := listFilesCmd.Flags().MarkHidden(togglesDirFlagName); err != nil {
		panic(err)
	}
	rootCmd.AddCommand(listFilesCmd)
}

func runListFiles(command *cobra.Command, args []string) error {
	mode := listing.ModeSystem
	if listFlagPWDOnly {
		mode = listing.ModePWD
	} else if listFlagSubdirs {
		mode = listing.ModeSubdirs
	}

	if listFlagTogglesDir == "" {
		shouldShowGitignored := false
		return listing.ListFiles(os.Stdout, mode, shouldShowGitignored)
	}
	return listToggledFiles(os.Stdout, mode, toggles.Open(listFlagTogglesDir))
}

// listToggledFiles writes a header line with the state of the toggles, then the files they let through.
func listToggledFiles(w io.Writer, mode listing.Mode, state *toggles.State) error {
	isShowingGitignored, err := state.IsOn(toggles.ShowGitignored)
	if err != nil {
		return stacktrace.Propagate(err, "failed to check whether to show gitignored files")
	}
	isGitChangedOnly, err := state.IsOn(toggles.GitChangedOnly)
	if err != nil {
		return stacktrace.Propagate(err, "failed to check whether to show only git-changed files")
	}

	// The header is kept short because the preview leaves the list only half of the terminal's width
	gitignoredHeader := formatCheckbox("^T", isShowingGitignored, "ignored")
	gitChangedHeader := formatCheckbox("^G", isGitChangedOnly, "changed")

	if isGitChangedOnly {
		changedPaths, err := listing.FindGitChangedFiles(mode)
		if err == nil {
			if len(changedPaths) == 0 {
				gitChangedHeader += ": none"
			}
			fmt.Fprintln(w, gitignoredHeader+"  "+gitChangedHeader)
			for _, path := range changedPaths {
				fmt.Fprintln(w, path)
			}
			return nil
		}
		// Usually this isn't a git repo. An empty list would look broken, so say why and list everything.
		gitChangedHeader = fmt.Sprintf("^G %v", err)
	}

	fmt.Fprintln(w, gitignoredHeader+"  "+gitChangedHeader)
	return listing.ListFiles(w, mode, isShowingGitignored)
}

func formatCheckbox(key string, isOn bool, label string) string {
	mark := " "
	if isOn {
		mark = "x"
	}
	return fmt.Sprintf("%s [%s] %s", key, mark, label)
}

package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mieubrisse/cmdk/internal/categorize"
	"github.com/mieubrisse/cmdk/internal/platform"
	"github.com/mieubrisse/cmdk/internal/toggles"
	"github.com/mieubrisse/stacktrace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cmdk",
	Short: "Terminal file navigator — ⌘-K for your shell",
	Long:  "cmdk brings the ⌘-K 'access anything' experience to the terminal.\nUsage: eval \"$(cmdk init)\" in your shell rc file.",
}

var (
	flagPWDOnly bool
	flagSubdirs bool
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Launch the file navigator (called by shell function)",
	RunE:  runCmdk,
}

func init() {
	runCmd.Flags().BoolVarP(&flagPWDOnly, "pwd-only", "o", false, "List current directory contents only (depth 1)")
	runCmd.Flags().BoolVarP(&flagSubdirs, "subdirs", "s", false, "List current directory and recurse into subdirectories")
	rootCmd.AddCommand(runCmd)
}

func Execute() error {
	return rootCmd.Execute()
}

func runCmdk(command *cobra.Command, args []string) error {
	// Verify required dependencies are available before doing anything
	if err := checkRequiredDeps(); err != nil {
		return err
	}

	// Find our own binary path so fzf can call back into cmdk for preview/list-files
	exeFilepath, err := os.Executable()
	if err != nil {
		return stacktrace.Propagate(err, "failed to find cmdk executable path")
	}
	exeFilepath, err = filepath.EvalSymlinks(exeFilepath)
	if err != nil {
		return stacktrace.Propagate(err, "failed to resolve symlinks for executable path")
	}

	// Build flag string for the list-files subcommand
	flagStr := ""
	if flagPWDOnly {
		flagStr = " -o"
	} else if flagSubdirs {
		flagStr = " -s"
	}

	quotedExe := shellQuote(exeFilepath)

	toggleState, err := toggles.New()
	if err != nil {
		return stacktrace.Propagate(err, "failed to set up the toggles")
	}
	defer func() {
		if err := toggleState.Remove(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
		}
	}()
	quotedTogglesDir := shellQuote(toggleState.Dirpath())
	listFilesCommand := fmt.Sprintf("%s list-files%s --%s %s", quotedExe, flagStr, togglesDirFlagName, quotedTogglesDir)
	buildToggleBinding := func(key string, toggle toggles.Toggle) string {
		// The flip is a separate, blocking action: a second keypress kills a reload that is still running, and would
		// lose a flip made there.
		return fmt.Sprintf("--bind=%s:execute-silent(%s toggle %s %s)+reload(%s)", key, quotedExe, quotedTogglesDir, toggle, listFilesCommand)
	}

	// Launch fzf with our list-files command as the default source
	fzfCmd := exec.Command("fzf",
		"-m",
		"--ansi",
		"--bind=change:top",
		buildToggleBinding("ctrl-t", toggles.ShowGitignored),
		buildToggleBinding("ctrl-g", toggles.GitChangedOnly),
		"--header-lines=1", // list-files prints the state of the toggles as its first line
		"--scheme=path",
		fmt.Sprintf("--preview=%s preview -- {}", quotedExe),
	)

	fzfCmd.Env = append(os.Environ(),
		fmt.Sprintf("FZF_DEFAULT_COMMAND=%s", listFilesCommand),
	)
	fzfCmd.Stdin = os.Stdin
	fzfCmd.Stderr = os.Stderr

	fzfOutput, err := fzfCmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			// Exit code 1 = no match, 130 = user cancelled (Ctrl-C / ESC)
			if exitErr.ExitCode() == 1 || exitErr.ExitCode() == 130 {
				return nil
			}
		}
		return stacktrace.Propagate(err, "fzf exited unexpectedly")
	}

	selections := parseSelections(string(fzfOutput))
	if len(selections) == 0 {
		return nil
	}

	categorized, err := categorize.CategorizeFiles(selections)
	if err != nil {
		return stacktrace.Propagate(err, "failed to categorize selections")
	}

	// Partition selections by category
	var dirPaths []string
	var textFilePaths []string

	for _, cf := range categorized {
		switch cf.Category {
		case categorize.CategoryDirectory:
			dirPaths = append(dirPaths, cf.Path)
		case categorize.CategoryTextFile:
			textFilePaths = append(textFilePaths, cf.Path)
		case categorize.CategoryOpenTarget:
			if err := platform.OpenFile(cf.Path); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to open %s: %v\n", cf.Path, err)
			}
		}
	}

	if len(dirPaths) > 1 {
		return stacktrace.NewError(
			"cannot cd to more than one directory at a time (selected: %s); use TAB to multi-select only files",
			strings.Join(dirPaths, ", "),
		)
	}

	// Write text file paths to a temp file for the shell wrapper to consume
	textFilesFilepath := ""
	if len(textFilePaths) > 0 {
		tmpFile, err := os.CreateTemp("", "cmdk-*.txt")
		if err != nil {
			return stacktrace.Propagate(err, "failed to create temp file")
		}
		for _, tf := range textFilePaths {
			if _, err := fmt.Fprintln(tmpFile, tf); err != nil {
				tmpFile.Close()
				os.Remove(tmpFile.Name())
				return stacktrace.Propagate(err, "failed to write to temp file")
			}
		}
		if err := tmpFile.Close(); err != nil {
			os.Remove(tmpFile.Name())
			return stacktrace.Propagate(err, "failed to close temp file")
		}
		textFilesFilepath = tmpFile.Name()
	}

	dirToCD := ""
	if len(dirPaths) == 1 {
		dirToCD = dirPaths[0]
	}

	// Output pipe-delimited result consumed by the shell function
	fmt.Printf("%s|%s", textFilesFilepath, dirToCD)

	return nil
}

var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiRegex.ReplaceAllString(s, "")
}

func parseSelections(output string) []string {
	lines := strings.Split(output, "\n")
	var selections []string
	for _, line := range lines {
		// Spaces stay, since a file name can start or end with them
		cleaned := stripANSI(line)
		if cleaned != "" {
			selections = append(selections, cleaned)
		}
	}
	return selections
}

func checkRequiredDeps() error {
	var missing []string
	if _, err := exec.LookPath("fzf"); err != nil {
		missing = append(missing, "fzf")
	}
	if _, err := exec.LookPath("fd"); err != nil {
		missing = append(missing, "fd")
	}
	if len(missing) > 0 {
		return stacktrace.NewError(
			"required dependencies not found: %s\nInstall them with: brew install %s",
			strings.Join(missing, ", "),
			strings.Join(missing, " "),
		)
	}
	return nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

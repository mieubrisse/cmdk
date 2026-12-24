package listing

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Every `git status --porcelain -z` entry is two status letters and a space, then the path.
const gitStatusPrefixLength = 3

// FindGitChangedFiles returns the files git sees as modified, staged or untracked, as paths relative to the current
// directory. Deleted files are left out, since there is nothing to open. ModeSystem covers the whole repo; the other
// modes stay within the current directory.
//
// The error is a single line without a stacktrace, because it is shown to the user inside fzf.
func FindGitChangedFiles(mode Mode) ([]string, error) {
	// --no-renames makes a rename an ordinary delete and add, so that every entry holds exactly one path
	statusArgs := []string{"status", "--porcelain=v1", "-z", "--untracked-files=all", "--no-renames"}
	if mode != ModeSystem {
		statusArgs = append(statusArgs, "--", ".")
	}
	statusOutput, err := runGit(statusArgs...)
	if err != nil {
		return nil, err
	}

	// git prints paths from the top of the repo, wherever it is run from. The prefix is where we are in the repo.
	prefixOutput, err := runGit("rev-parse", "--show-prefix")
	if err != nil {
		return nil, err
	}
	pwdInRepo := "/" + strings.TrimSuffix(prefixOutput, "\n")

	var changedPaths []string
	seenPaths := map[string]bool{}
	for _, entry := range strings.Split(statusOutput, "\x00") {
		if len(entry) <= gitStatusPrefixLength {
			continue
		}
		path, err := filepath.Rel(pwdInRepo, "/"+entry[gitStatusPrefixLength:])
		if err != nil {
			return nil, err
		}
		if seenPaths[path] {
			continue
		}
		seenPaths[path] = true

		if mode == ModePWD && filepath.Base(path) != path {
			continue
		}
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		// Only a submodule or a nested repo is listed as a directory
		if info.IsDir() {
			path += "/"
		}
		changedPaths = append(changedPaths, path)
	}
	return changedPaths, nil
}

func runGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	// Don't take the index lock, which could make a git command in another window fail
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	output, err := cmd.Output()
	if err == nil {
		return string(output), nil
	}

	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("git is not installed")
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		firstLine, _, _ := strings.Cut(string(exitErr.Stderr), "\n")
		if reason := strings.TrimPrefix(firstLine, "fatal: "); reason != "" {
			return "", errors.New(reason)
		}
	}
	return "", err
}

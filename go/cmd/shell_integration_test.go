package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	// Prints the test's selections, as the real one does when the user presses enter
	fakeFzfScript = "#!/bin/sh\ncat \"$TEST_SELECTIONS_FILEPATH\"\n"
	fakeFdScript  = "#!/bin/sh\n"
	// Prints the content of what it is asked to open, so that a path that leads nowhere fails the test
	fakeEditorScript = "#!/bin/sh\nfor path in \"$@\"; do echo \"opened $(cat \"$path\")\"; done\n"

	pickInShellScript = "cmdk; echo \"in $(basename \"$(pwd)\")\""
)

// These run the real shell wrapper and the real binary; only fzf, fd and the editor are fakes.
func TestPickedFilesOpen(t *testing.T) {
	binDirpath := t.TempDir()
	buildOutput, err := exec.Command("go", "build", "-o", filepath.Join(binDirpath, "cmdk"), "..").CombinedOutput()
	require.NoError(t, err, "%s", buildOutput)
	for name, script := range map[string]string{"fzf": fakeFzfScript, "fd": fakeFdScript, "fake-editor": fakeEditorScript} {
		require.NoError(t, os.WriteFile(filepath.Join(binDirpath, name), []byte(script), 0o755))
	}

	testCases := []struct {
		name       string
		selections string
		expected   string
	}{
		{"text file", "plain.txt\n", "opened plain\nin start\n"},
		{"directory", "subdir/\n", "in subdir\n"},
		{"directory and text file", "subdir/\nplain.txt\n", "opened plain\nin subdir\n"},
		{"spaces around the name", " spaces.txt \n", "opened spaces\nin start\n"},
		{"leading dash", "-dash.txt\n", "opened dash\nin start\n"},
		{"directory with a leading dash", "-dir/\n", "in -dir\n"},
		{"directory with a pipe", "pi|pe/\n", "in pi|pe\n"},
		{"one byte", "one-byte\n", "opened 7\nin start\n"},
		{"everything at once", "plain.txt\n spaces.txt \nsubdir/\n-dash.txt\n", "opened plain\nopened spaces\nopened dash\nin subdir\n"},
	}

	for _, shellName := range []string{"bash", "zsh", "fish"} {
		t.Run(shellName, func(t *testing.T) {
			shellPath, err := exec.LookPath(shellName)
			if err != nil {
				t.Skipf("%s is not installed", shellName)
			}
			initCommand := "eval \"$(command cmdk init)\"; "
			if shellName == "fish" {
				initCommand = "command cmdk init | source; "
			}

			for _, testCase := range testCases {
				t.Run(testCase.name, func(t *testing.T) {
					t.Parallel()
					startDirpath := filepath.Join(t.TempDir(), "start")
					for _, dirName := range []string{"subdir", "-dir", "pi|pe"} {
						require.NoError(t, os.MkdirAll(filepath.Join(startDirpath, dirName), 0o755))
					}
					for name, content := range map[string]string{
						"plain.txt":    "plain\n",
						" spaces.txt ": "spaces\n",
						"-dash.txt":    "dash\n",
						"one-byte":     "7",
					} {
						require.NoError(t, os.WriteFile(filepath.Join(startDirpath, name), []byte(content), 0o644))
					}
					selectionsFilepath := filepath.Join(t.TempDir(), "selections")
					require.NoError(t, os.WriteFile(selectionsFilepath, []byte(testCase.selections), 0o644))

					shellCmd := exec.Command(shellPath, "-c", initCommand+pickInShellScript)
					shellCmd.Dir = startDirpath
					shellCmd.Env = append(os.Environ(),
						"PATH="+binDirpath+":"+os.Getenv("PATH"),
						"HOME="+t.TempDir(),
						"SHELL="+shellPath,
						"EDITOR=fake-editor",
						"TEST_SELECTIONS_FILEPATH="+selectionsFilepath,
					)
					output, err := shellCmd.CombinedOutput()
					require.NoError(t, err, "%s", output)
					require.Equal(t, testCase.expected, string(output))
				})
			}
		})
	}
}

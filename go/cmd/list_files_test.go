package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mieubrisse/cmdk/internal/listing"
	"github.com/mieubrisse/cmdk/internal/toggles"
	"github.com/stretchr/testify/require"
)

func TestCtrlTShowsAndHidesGitignoredFiles(t *testing.T) {
	enterTestDir(t)
	runTestGit(t, "init", "-q")
	writeFile(t, ".gitignore", "local.cfg\nnode_modules/\n")
	writeFile(t, "local.cfg", "x")
	writeFile(t, "node_modules/lib/index.js", "x")
	state := newToggleState(t)

	header, files := listFiles(t, state)
	require.Equal(t, "^T [ ] ignored  ^G [ ] changed", header)
	require.NotContains(t, files, "local.cfg")
	require.NotContains(t, files, "node_modules/lib/index.js")

	require.NoError(t, state.Flip(toggles.ShowGitignored))
	header, files = listFiles(t, state)
	require.Equal(t, "^T [x] ignored  ^G [ ] changed", header)
	require.Contains(t, files, "local.cfg")
	require.Contains(t, files, "node_modules/lib/index.js")
	require.NotContains(t, files, ".git/HEAD")

	require.NoError(t, state.Flip(toggles.ShowGitignored))
	_, files = listFiles(t, state)
	require.NotContains(t, files, "local.cfg")
}

func TestCtrlGListsOnlyChangedFiles(t *testing.T) {
	enterTestDir(t)
	runTestGit(t, "init", "-q")
	state := newToggleState(t)
	require.NoError(t, state.Flip(toggles.GitChangedOnly))

	header, files := listFiles(t, state)
	require.Equal(t, "^T [ ] ignored  ^G [x] changed: none", header)
	require.Empty(t, files)

	writeFile(t, "new.txt", "x")
	header, files = listFiles(t, state)
	require.Equal(t, "^T [ ] ignored  ^G [x] changed", header)
	require.Equal(t, []string{"new.txt"}, files)
}

func TestCtrlGOutsideARepoListsEverythingAndSaysWhy(t *testing.T) {
	enterTestDir(t)
	writeFile(t, "file.txt", "x")
	state := newToggleState(t)
	require.NoError(t, state.Flip(toggles.GitChangedOnly))

	header, files := listFiles(t, state)
	require.Contains(t, header, "not a git repository")
	require.Contains(t, files, "file.txt")
}

func enterTestDir(t *testing.T) {
	t.Helper()
	// Keep the developer's own git config, and a repo around the temp directory, out of the test
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("GIT_CEILING_DIRECTORIES", os.TempDir())
	t.Setenv("LC_ALL", "C")
	t.Chdir(t.TempDir())
}

func newToggleState(t *testing.T) *toggles.State {
	t.Helper()
	state, err := toggles.New()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, state.Remove()) })
	return state
}

func listFiles(t *testing.T, state *toggles.State) (string, []string) {
	t.Helper()
	var output strings.Builder
	require.NoError(t, listToggledFiles(&output, listing.ModeSubdirs, state))
	lines := strings.Split(strings.TrimSpace(stripANSI(output.String())), "\n")
	return lines[0], lines[1:]
}

func runTestGit(t *testing.T, args ...string) {
	t.Helper()
	output, err := exec.Command("git", args...).CombinedOutput()
	require.NoError(t, err, "git %v: %s", args, output)
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

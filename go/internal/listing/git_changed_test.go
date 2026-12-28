package listing

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChangedFilesAreModifiedStagedAndUntracked(t *testing.T) {
	enterTestRepo(t)
	writeFile(t, "top.txt", "modified")
	writeFile(t, "staged.txt", "new")
	runTestGit(t, "add", "staged.txt")
	writeFile(t, "new-dir/untracked.txt", "new")
	writeFile(t, "ignored.log", "new")

	requireChangedFiles(t, ModeSystem, "top.txt", "staged.txt", "new-dir/untracked.txt")
}

func TestFileBothStagedAndUnstagedIsListedOnce(t *testing.T) {
	enterTestRepo(t)
	writeFile(t, "top.txt", "staged")
	runTestGit(t, "add", "top.txt")
	writeFile(t, "top.txt", "changed again")
	// Deleted in the index but still on disk: git reports it twice, as deleted and as untracked
	runTestGit(t, "rm", "-q", "--cached", "sub/inner.txt")

	requireChangedFiles(t, ModeSystem, "top.txt", "sub/inner.txt")
}

func TestChangedPathsAreRelativeToASubfolder(t *testing.T) {
	enterTestRepo(t)
	writeFile(t, "top.txt", "modified")
	writeFile(t, "sub/inner.txt", "modified")
	writeFile(t, "sub/deeper/naïve name.txt", "new")
	writeFile(t, "other/file.txt", "new")
	t.Chdir("sub")

	requireChangedFiles(t, ModeSystem, "../top.txt", "inner.txt", "deeper/naïve name.txt", "../other/file.txt")
	requireChangedFiles(t, ModeSubdirs, "inner.txt", "deeper/naïve name.txt")
	requireChangedFiles(t, ModePWD, "inner.txt")
}

func TestDeletedFilesAreNotListed(t *testing.T) {
	enterTestRepo(t)
	require.NoError(t, os.Remove("top.txt"))
	runTestGit(t, "rm", "-q", "sub/inner.txt")
	runTestGit(t, "mv", "renamed-from.txt", "renamed-to.txt")

	requireChangedFiles(t, ModeSystem, "renamed-to.txt")
}

func TestSubfolderReachedThroughASymlink(t *testing.T) {
	enterTestRepo(t)
	writeFile(t, "top.txt", "modified")
	pwd, err := os.Getwd()
	require.NoError(t, err)
	linkPath := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(filepath.Join(pwd, "sub"), linkPath))
	t.Chdir(linkPath)

	requireChangedFiles(t, ModeSystem, "../top.txt")
}

func TestOutsideARepoTheErrorIsOneReadableLine(t *testing.T) {
	isolateGit(t)
	t.Chdir(t.TempDir())

	_, err := FindGitChangedFiles(ModeSystem)
	require.ErrorContains(t, err, "not a git repository")
	require.NotContains(t, err.Error(), "\n")
}

// enterTestRepo creates a repo with a few committed files and makes it the current directory.
func enterTestRepo(t *testing.T) {
	t.Helper()
	isolateGit(t)
	t.Chdir(t.TempDir())
	runTestGit(t, "init", "-q")
	writeFile(t, ".gitignore", "*.log\n")
	writeFile(t, "top.txt", "original top")
	writeFile(t, "sub/inner.txt", "original inner")
	writeFile(t, "renamed-from.txt", "original renamed")
	runTestGit(t, "add", ".")
	runTestGit(t, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-q", "-m", "initial")
}

// isolateGit keeps the developer's own git config, and a repo around the temp directory, out of the test.
func isolateGit(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("GIT_CEILING_DIRECTORIES", os.TempDir())
	t.Setenv("LC_ALL", "C")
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

func requireChangedFiles(t *testing.T, mode Mode, expected ...string) {
	t.Helper()
	paths, err := FindGitChangedFiles(mode)
	require.NoError(t, err)
	require.ElementsMatch(t, expected, paths)
	for _, path := range paths {
		require.FileExists(t, path)
	}
}

package selection

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResolve(t *testing.T) {
	pwd := t.TempDir()
	t.Chdir(pwd)
	t.Setenv("HOME", "/home/someone")

	for listedPath, expected := range map[string]string{
		"HOME":         "/home/someone",
		"/tmp/":        "/tmp/",
		"-dash.txt":    pwd + "/-dash.txt",
		" spaces.txt ": pwd + "/ spaces.txt ",
		"subdir/":      pwd + "/subdir/",
		"..":           pwd + "/..",
	} {
		resolved, err := Resolve(listedPath)
		require.NoError(t, err)
		require.Equal(t, expected, resolved)
	}
}

func TestResolveInRootDirectory(t *testing.T) {
	t.Chdir("/")
	resolved, err := Resolve("etc/")
	require.NoError(t, err)
	require.Equal(t, "/etc/", resolved)
}

func TestResolveParentOfSymlinkedDirectory(t *testing.T) {
	dirpath := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dirpath, "repo", "subdir"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dirpath, "repo", "notes.txt"), []byte("some words\n"), 0o644))
	linkPath := filepath.Join(dirpath, "link")
	require.NoError(t, os.Symlink(filepath.Join("repo", "subdir"), linkPath))
	t.Chdir(linkPath)

	resolved, err := Resolve("../notes.txt")
	require.NoError(t, err)
	require.FileExists(t, resolved)
}

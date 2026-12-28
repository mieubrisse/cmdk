package categorize

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCategorizeFiles(t *testing.T) {
	testCases := []struct {
		filename string
		content  string
		expected Category
	}{
		{"notes.txt", "some words\n", CategoryTextFile},
		{"data.json", `{"a": 1}`, CategoryTextFile},
		{"lines.jsonl", "{\"a\": 1}\n{\"b\": 2}\n", CategoryTextFile},
		{"script.js", "const a = require('x');\nmodule.exports = a;\n", CategoryTextFile},
		{"module.ts", "export const x: number = 1;\n", CategoryTextFile},
		{"empty.py", "", CategoryTextFile},
		{"one-byte", "7", CategoryTextFile},
		{"document.pdf", "%PDF-1.4\n%\xe2\xe3\xcf\xd3\n", CategoryOpenTarget},
		{"image.svg", `<svg xmlns="http://www.w3.org/2000/svg"/>`, CategoryOpenTarget},
		{"slides.key", "PK\x03\x04", CategoryOpenTarget},
		{"program", "\x7fELF\x02\x01\x01\x00\x00\x00", CategoryIgnored},
	}

	for _, testCase := range testCases {
		t.Run(testCase.filename, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), testCase.filename)
			require.NoError(t, os.WriteFile(path, []byte(testCase.content), 0o644))
			requireCategory(t, path, testCase.expected)
		})
	}

	requireCategory(t, t.TempDir(), CategoryDirectory)
}

func TestSymlinksAreCategorizedByTheirTarget(t *testing.T) {
	dirpath := t.TempDir()
	textFilePath := filepath.Join(dirpath, "notes.txt")
	require.NoError(t, os.WriteFile(textFilePath, []byte("some words\n"), 0o644))

	linkToFilePath := filepath.Join(dirpath, "link-to-file")
	require.NoError(t, os.Symlink("notes.txt", linkToFilePath))
	requireCategory(t, linkToFilePath, CategoryTextFile)

	linkToDirPath := filepath.Join(dirpath, "link-to-dir")
	require.NoError(t, os.Symlink(dirpath, linkToDirPath))
	requireCategory(t, linkToDirPath, CategoryDirectory)
}

func requireCategory(t *testing.T, path string, expected Category) {
	t.Helper()
	categorized, err := CategorizeFiles([]string{path})
	require.NoError(t, err)
	require.Equal(t, []CategorizedFile{{Path: path, Category: expected}}, categorized)
}

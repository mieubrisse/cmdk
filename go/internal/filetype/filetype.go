// Package filetype asks the `file` command what kind of file a path is.
package filetype

import (
	"os"
	"os/exec"
	"strings"

	"github.com/mieubrisse/stacktrace"
)

const (
	emptyFileMimeType = "inode/x-empty"
	binaryCharset     = "binary"
)

type FileType struct {
	MimeType string

	// IsText is true for anything a text editor can open. The MIME type alone doesn't say: JavaScript, TypeScript and
	// JSON are "application/...", as are many binary formats.
	IsText bool
}

// Detect follows symlinks, so a link to a text file is a text file.
func Detect(path string) (FileType, error) {
	cmd := exec.Command("file", "-b", "-L", "--mime", path)
	output, err := cmd.Output()
	if err != nil {
		return FileType{}, stacktrace.Propagate(err, "'file' command failed for '%s'", path)
	}

	detected := parseFileOutput(string(output))
	// `file` calls every one-byte file binary, but one is far likelier to be a digit someone saved than a program
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Size() == 1 {
		detected.IsText = true
	}
	return detected, nil
}

// parseFileOutput reads output like "application/javascript; charset=us-ascii". Only the first line counts: a macOS
// universal binary can get a line for each architecture too.
func parseFileOutput(output string) FileType {
	firstLine, _, _ := strings.Cut(output, "\n")
	mimeType, charset, hasCharset := strings.Cut(strings.TrimSpace(firstLine), "; charset=")
	isText := strings.HasPrefix(mimeType, "text/") ||
		mimeType == emptyFileMimeType ||
		(hasCharset && charset != binaryCharset)
	return FileType{MimeType: mimeType, IsText: isText}
}

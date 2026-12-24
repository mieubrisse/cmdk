// Package filetype asks the `file` command what kind of file a path is.
package filetype

import (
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

func Detect(path string) (FileType, error) {
	cmd := exec.Command("file", "-b", "--mime", path)
	output, err := cmd.Output()
	if err != nil {
		return FileType{}, stacktrace.Propagate(err, "'file' command failed for '%s'", path)
	}

	// The output looks like "application/javascript; charset=us-ascii"
	mimeType, charset, hasCharset := strings.Cut(strings.TrimSpace(string(output)), "; charset=")
	isText := strings.HasPrefix(mimeType, "text/") ||
		mimeType == emptyFileMimeType ||
		(hasCharset && charset != binaryCharset)
	return FileType{MimeType: mimeType, IsText: isText}, nil
}

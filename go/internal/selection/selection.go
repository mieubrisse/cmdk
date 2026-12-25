// Package selection turns a line picked in fzf into the path it stands for.
package selection

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/mieubrisse/stacktrace"
)

// The list has this literal entry, which stands for the home directory
const homeEntry = "HOME"

// Resolve returns an absolute path. A relative one stops working once the shell has changed directory, and one that
// starts with a "-" is taken for a flag by the commands it is passed to.
func Resolve(listedPath string) (string, error) {
	if listedPath == homeEntry {
		return os.Getenv("HOME"), nil
	}
	if filepath.IsAbs(listedPath) {
		return listedPath, nil
	}

	pwd, err := os.Getwd()
	if err != nil {
		return "", stacktrace.Propagate(err, "failed to get working directory")
	}
	// Not filepath.Join: it drops each ".." along with the name before it, which gives the wrong file when that name is a
	// symlink
	return strings.TrimSuffix(pwd, "/") + "/" + listedPath, nil
}

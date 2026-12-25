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
	if strings.HasPrefix(listedPath, "../") {
		// `cd` in zsh and fish drops each ".." along with the name before it, which leads elsewhere when that name is a
		// symlink. A plain ".." stays as it is: like `cd ..`, it goes to the directory the symlink is in.
		pwd, err = filepath.EvalSymlinks(pwd)
		if err != nil {
			return "", stacktrace.Propagate(err, "failed to resolve symlinks in the working directory")
		}
	}
	// Not filepath.Join, which drops the slash that ends a directory: bash's `read` needs it to keep a "|" at the end of
	// the name
	return strings.TrimSuffix(pwd, "/") + "/" + listedPath, nil
}

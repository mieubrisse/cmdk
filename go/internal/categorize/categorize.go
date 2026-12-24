package categorize

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/mieubrisse/cmdk/internal/filetype"
	"github.com/mieubrisse/stacktrace"
)

// Category describes what action to take for a selected file.
type Category int

const (
	CategoryDirectory  Category = iota // cd into this directory
	CategoryTextFile                   // open in $EDITOR
	CategoryOpenTarget                 // open with system open command
	CategoryIgnored                    // do nothing
)

// CategorizedFile pairs a resolved path with its determined category.
type CategorizedFile struct {
	Path     string
	Category Category
}

// CategorizeFiles determines what action to take for each selected path.
// This replicates the categorization logic in cmdk-core.sh (lines 33-67).
func CategorizeFiles(paths []string) ([]CategorizedFile, error) {
	homeDirpath := os.Getenv("HOME")
	results := make([]CategorizedFile, 0, len(paths))

	for _, path := range paths {
		categorized, err := categorizeOne(path, homeDirpath)
		if err != nil {
			return nil, stacktrace.Propagate(err, "failed to categorize '%s'", path)
		}
		results = append(results, categorized)
	}

	return results, nil
}

func categorizeOne(path string, homeDirpath string) (CategorizedFile, error) {
	// Special case: "HOME" literal resolves to the home directory.
	// The shell version does: dirs+=("${HOME}")
	if path == "HOME" {
		return CategorizedFile{Path: homeDirpath, Category: CategoryDirectory}, nil
	}

	// .key files are Keynote presentations whose MIME type is application/zip,
	// so we must check the extension before falling through to MIME detection.
	if strings.ToLower(filepath.Ext(path)) == ".key" {
		return CategorizedFile{Path: path, Category: CategoryOpenTarget}, nil
	}

	detected, err := filetype.Detect(path)
	if err != nil {
		return CategorizedFile{}, stacktrace.Propagate(err, "failed to detect the file type of '%s'", path)
	}

	category := categorizeFileType(detected)
	return CategorizedFile{Path: path, Category: category}, nil
}

func categorizeFileType(detected filetype.FileType) Category {
	switch {
	case detected.MimeType == "inode/directory":
		return CategoryDirectory
	case detected.MimeType == "application/pdf":
		return CategoryOpenTarget
	case detected.MimeType == "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return CategoryOpenTarget
	case strings.HasPrefix(detected.MimeType, "image/"):
		return CategoryOpenTarget
	case detected.IsText:
		return CategoryTextFile
	default:
		return CategoryIgnored
	}
}

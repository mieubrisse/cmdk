// Package toggles remembers which of cmdk's in-fzf toggles are on.
//
// The fzf key bindings and the list command they reload are separate processes, so the state has to live outside
// both. Each `cmdk run` gets a directory of its own, which keeps two cmdk windows from affecting each other.
package toggles

import (
	"os"
	"path/filepath"

	"github.com/mieubrisse/stacktrace"
)

// Toggle is something the user can switch on and off while fzf is open.
type Toggle string

const (
	ShowGitignored Toggle = "show-gitignored"
	GitChangedOnly Toggle = "git-changed-only"
)

const (
	stateDirnamePattern = "cmdk-toggles-*"
	markerFilePerms     = 0o600
)

// State is the on/off state of every toggle in one cmdk window. A toggle is on when its marker file exists.
type State struct {
	dirpath string
}

// New creates the state for a new cmdk window, with every toggle off. The caller must Remove it.
func New() (*State, error) {
	dirpath, err := os.MkdirTemp("", stateDirnamePattern)
	if err != nil {
		return nil, stacktrace.Propagate(err, "failed to create a directory for the toggle state")
	}
	return &State{dirpath: dirpath}, nil
}

// Open returns the state that New created at the given directory, usually in another process.
func Open(dirpath string) *State {
	return &State{dirpath: dirpath}
}

// Dirpath is what another process passes to Open.
func (state *State) Dirpath() string {
	return state.dirpath
}

func (state *State) IsOn(toggle Toggle) (bool, error) {
	markerFilepath, err := state.getMarkerFilepath(toggle)
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(markerFilepath); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, stacktrace.Propagate(err, "failed to read toggle state '%s'", markerFilepath)
	}
	return true, nil
}

func (state *State) Flip(toggle Toggle) error {
	isOn, err := state.IsOn(toggle)
	if err != nil {
		return err
	}
	markerFilepath, err := state.getMarkerFilepath(toggle)
	if err != nil {
		return err
	}
	if isOn {
		if err := os.Remove(markerFilepath); err != nil {
			return stacktrace.Propagate(err, "failed to turn off toggle '%s'", toggle)
		}
		return nil
	}
	if err := os.WriteFile(markerFilepath, nil, markerFilePerms); err != nil {
		return stacktrace.Propagate(err, "failed to turn on toggle '%s'", toggle)
	}
	return nil
}

func (state *State) Remove() error {
	if err := os.RemoveAll(state.dirpath); err != nil {
		return stacktrace.Propagate(err, "failed to remove toggle state '%s'", state.dirpath)
	}
	return nil
}

func (state *State) getMarkerFilepath(toggle Toggle) (string, error) {
	switch toggle {
	case ShowGitignored, GitChangedOnly:
		return filepath.Join(state.dirpath, string(toggle)), nil
	default:
		return "", stacktrace.NewError("unknown toggle '%s'", toggle)
	}
}

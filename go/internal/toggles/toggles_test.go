package toggles

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFlipTurnsATogglesOnAndOff(t *testing.T) {
	state := newState(t)
	requireOn(t, state, ShowGitignored, false)

	require.NoError(t, state.Flip(ShowGitignored))
	requireOn(t, state, ShowGitignored, true)
	requireOn(t, state, GitChangedOnly, false)

	require.NoError(t, state.Flip(ShowGitignored))
	requireOn(t, state, ShowGitignored, false)
}

func TestTwoWindowsDoNotShareToggles(t *testing.T) {
	first := newState(t)
	second := newState(t)

	require.NoError(t, first.Flip(GitChangedOnly))

	requireOn(t, first, GitChangedOnly, true)
	requireOn(t, second, GitChangedOnly, false)
}

func TestOpenSeesWhatAnotherProcessFlipped(t *testing.T) {
	state := newState(t)
	require.NoError(t, Open(state.Dirpath()).Flip(GitChangedOnly))
	requireOn(t, state, GitChangedOnly, true)
}

func TestUnknownToggleIsRefused(t *testing.T) {
	require.Error(t, newState(t).Flip("../elsewhere"))
}

func newState(t *testing.T) *State {
	t.Helper()
	state, err := New()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, state.Remove()) })
	return state
}

func requireOn(t *testing.T, state *State, toggle Toggle, expected bool) {
	t.Helper()
	isOn, err := state.IsOn(toggle)
	require.NoError(t, err)
	require.Equal(t, expected, isOn)
}

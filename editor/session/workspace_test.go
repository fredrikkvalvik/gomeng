package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckGame(t *testing.T) {
	assert.NoError(t, checkGame("../../examples/mover"))
	assert.ErrorContains(t, checkGame("../../examples/mover/scripts"), "not a Gomeng game")
	assert.ErrorContains(t, checkGame(t.TempDir()), "not a Gomeng game")
	assert.Error(t, checkGame("../../examples/missing"))
	assert.ErrorContains(t, checkGame("workspace_test.go"), "not a folder")
}

func TestABadFolderChangesNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gomeng")
	w := NewWorkspace(dir, Output{Log: NewLog(func([]LogLine) {}), Changed: func(View) { assert.Fail(t, "nothing is open") }})
	_, err := w.Open(t.TempDir())
	assert.Error(t, err)
	assert.Empty(t, w.Recent())
	assert.NoDirExists(t, dir)
	w.Close()
}

func TestRecentProjects(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gomeng")
	file := filepath.Join(dir, "recent")
	w := NewWorkspace(dir, Output{})
	for _, dir := range []string{"a", "b", "a", "c"} {
		w.remember(dir)
	}
	assert.Equal(t, []string{"c", "a", "b"}, w.Recent())
	assert.Equal(t, []string{"c", "a", "b"}, NewWorkspace(dir, Output{}).Recent())
	for i := range recentLimit {
		w.remember(string(rune('k' + i)))
	}
	assert.Len(t, w.Recent(), recentLimit)

	require.NoError(t, os.WriteFile(file, []byte("broken"), 0o644))
	assert.Empty(t, NewWorkspace(dir, Output{}).Recent())
}

func TestSnappingIsKeptForEachGame(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gomeng")
	w := NewWorkspace(dir, Output{})
	assert.Zero(t, w.Snapping("a"))
	chosen := Snapping{On: true, Step: 8, Step3D: 2}
	w.KeepSnapping("a", chosen)
	w.KeepSnapping("b", Snapping{Step: 1, Step3D: 1})
	later := NewWorkspace(dir, Output{})
	assert.Equal(t, chosen, later.Snapping("a"))
	assert.Zero(t, later.Snapping("c"))
}

func TestHintsShownAreKept(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gomeng")
	w := NewWorkspace(dir, Output{})
	assert.Zero(t, w.HintsShown())
	w.KeepHintsShown(1)
	assert.Equal(t, 1, NewWorkspace(dir, Output{}).HintsShown())
}

func TestNewGamesIn(t *testing.T) {
	home, place, dir := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // the same on Windows
	w := NewWorkspace(dir, Output{})
	assert.Equal(t, home, w.NewGamesIn())
	_, err := w.Create(place, "…")
	assert.ErrorContains(t, err, "needs a letter")
	assert.Equal(t, home, w.NewGamesIn(), "nothing went there")
	w.rememberPlace(place)
	assert.Equal(t, place, NewWorkspace(dir, Output{}).NewGamesIn())
	w.rememberPlace(filepath.Join(place, "gone"))
	assert.Equal(t, home, w.NewGamesIn())
}

package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fredrikkvalvik/gomeng/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func foldersIn(dir string) Folders {
	return Folders{Settings: filepath.Join(dir, "settings"), State: filepath.Join(dir, "state")}
}

func TestABadFolderChangesNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gomeng")
	w := NewWorkspace(foldersIn(dir), FromSource, Output{Log: NewLog(func([]LogLine) {}), Changed: func(View) { assert.Fail(t, "nothing is open") }})
	_, err := w.Open(t.TempDir())
	assert.Error(t, err)
	assert.Empty(t, w.Recent())
	assert.NoDirExists(t, dir)
	w.Close()
}

func TestRecentProjects(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gomeng")
	file := filepath.Join(dir, "state", "recent")
	w := NewWorkspace(foldersIn(dir), FromSource, Output{})
	for _, dir := range []string{"a", "b", "a", "c"} {
		w.remember(dir)
	}
	assert.Equal(t, []string{"c", "a", "b"}, w.Recent())
	assert.Equal(t, []string{"c", "a", "b"}, NewWorkspace(foldersIn(dir), FromSource, Output{}).Recent())
	for i := range recentLimit {
		w.remember(string(rune('k' + i)))
	}
	assert.Len(t, w.Recent(), recentLimit)

	require.NoError(t, os.WriteFile(file, []byte("broken"), 0o644))
	assert.Empty(t, NewWorkspace(foldersIn(dir), FromSource, Output{}).Recent())
}

func TestTheLastGame(t *testing.T) {
	mover, err := filepath.Abs("../../examples/mover")
	require.NoError(t, err)
	memory := foldersIn(t.TempDir())
	assert.Empty(t, memory.LastGame())
	w := NewWorkspace(memory, FromSource, Output{})
	w.remember(mover)
	w.remember(filepath.Join(memory.State, "gone"))
	assert.Equal(t, mover, memory.LastGame())
}

func TestNewGamesIn(t *testing.T) {
	home, place, dir := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // the same on Windows
	w := NewWorkspace(foldersIn(dir), FromSource, Output{})
	assert.Equal(t, home, w.NewGamesIn())
	_, _, err := w.Create(project.New, place, "…")
	assert.ErrorContains(t, err, "needs a letter")
	assert.Equal(t, home, w.NewGamesIn(), "nothing went there")
	w.rememberPlace(place)
	assert.Equal(t, place, NewWorkspace(foldersIn(dir), FromSource, Output{}).NewGamesIn())
	w.rememberPlace(filepath.Join(place, "gone"))
	assert.Equal(t, home, w.NewGamesIn())
}

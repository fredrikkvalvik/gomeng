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
	recent := filepath.Join(t.TempDir(), "recent")
	w := NewWorkspace(recent, Output{Log: NewLog(func([]LogLine) {}), Changed: func(View) { assert.Fail(t, "nothing is open") }})
	_, err := w.Open(t.TempDir())
	assert.Error(t, err)
	assert.Empty(t, w.Recent())
	assert.NoFileExists(t, recent)
	w.Close()
}

func TestRecentProjects(t *testing.T) {
	file := filepath.Join(t.TempDir(), "gomeng", "recent")
	w := NewWorkspace(file, Output{})
	for _, dir := range []string{"a", "b", "a", "c"} {
		w.remember(dir)
	}
	assert.Equal(t, []string{"c", "a", "b"}, w.Recent())
	assert.Equal(t, []string{"c", "a", "b"}, NewWorkspace(file, Output{}).Recent())
	for i := range recentLimit {
		w.remember(string(rune('k' + i)))
	}
	assert.Len(t, w.Recent(), recentLimit)

	require.NoError(t, os.WriteFile(file, []byte("broken"), 0o644))
	assert.Empty(t, NewWorkspace(file, Output{}).Recent())
}

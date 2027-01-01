package session

import (
	"bytes"
	"encoding/gob"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/project"
)

func foldersIn(dir paths.OnDisk) settings.Folders {
	return settings.Folders{Settings: dir.Join("settings"), State: dir.Join("state")}
}

func TestABadFolderChangesNothing(t *testing.T) {
	dir := paths.OnDisk(t.TempDir()).Join("gomeng")
	w := NewWorkspace(foldersIn(dir), FromSource, nil, Output{Log: NewLog(func([]LogLine) {}), Changed: func(View) { assert.Fail(t, "nothing is open") }})
	_, err := w.Open(paths.OnDisk(t.TempDir()))
	assert.Error(t, err)
	assert.Empty(t, w.Recent())
	assert.NoDirExists(t, string(dir))
	w.Close()
}

func TestRecentProjects(t *testing.T) {
	dir := paths.OnDisk(t.TempDir()).Join("gomeng")
	file := dir.Join("state/recent")
	w := NewWorkspace(foldersIn(dir), FromSource, nil, Output{})
	for _, dir := range []paths.OnDisk{"a", "b", "a", "c"} {
		w.remember(dir)
	}
	assert.Equal(t, []paths.OnDisk{"c", "a", "b"}, w.Recent())
	assert.Equal(t, []paths.OnDisk{"c", "a", "b"}, NewWorkspace(foldersIn(dir), FromSource, nil, Output{}).Recent())
	var plain bytes.Buffer
	require.NoError(t, gob.NewEncoder(&plain).Encode([]string{"c", "a", "b"}))
	assert.Equal(t, plain.String(), readFile(t, file), "other versions of the editor can read it")
	for i := range recentLimit {
		w.remember(paths.OnDisk(rune('k' + i)))
	}
	assert.Len(t, w.Recent(), recentLimit)

	writeFile(t, file, "broken")
	assert.Empty(t, NewWorkspace(foldersIn(dir), FromSource, nil, Output{}).Recent())
}

func TestTheLastGame(t *testing.T) {
	examples, err := filepath.Abs("../../examples")
	require.NoError(t, err)
	mover := paths.OnDisk(examples).Join("mover")
	memory := foldersIn(paths.OnDisk(t.TempDir()))
	assert.Empty(t, LastGame(memory))
	w := NewWorkspace(memory, FromSource, nil, Output{})
	w.remember(mover)
	w.remember(memory.State.Join("gone"))
	assert.Equal(t, mover, LastGame(memory))
}

func TestNewGamesIn(t *testing.T) {
	home, place, dir := paths.OnDisk(t.TempDir()), paths.OnDisk(t.TempDir()), paths.OnDisk(t.TempDir())
	t.Setenv("HOME", string(home))
	t.Setenv("USERPROFILE", string(home)) // the same on Windows
	w := NewWorkspace(foldersIn(dir), FromSource, nil, Output{})
	assert.Equal(t, home, w.NewGamesIn())
	_, _, err := w.Create(project.New, place, "…")
	assert.ErrorContains(t, err, "needs a letter")
	assert.Equal(t, home, w.NewGamesIn(), "nothing went there")
	w.rememberPlace(place)
	assert.Equal(t, place, NewWorkspace(foldersIn(dir), FromSource, nil, Output{}).NewGamesIn())
	w.rememberPlace(place.Join("gone"))
	assert.Equal(t, home, w.NewGamesIn())
}

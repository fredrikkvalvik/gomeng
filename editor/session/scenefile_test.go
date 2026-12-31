package session

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func (s *studio) readFile() string {
	s.t.Helper()
	data, err := os.ReadFile(s.path)
	require.NoError(s.t, err)
	return string(data)
}

// changeFile replaces text in the scene file, as another program would.
func (s *studio) changeFile(old, new string) {
	s.t.Helper()
	before := s.readFile()
	require.Contains(s.t, before, old)
	require.NoError(s.t, os.WriteFile(s.path, []byte(strings.Replace(before, old, new, 1)), 0o644))
}

func (s *studio) rename(name string) {
	s.t.Helper()
	require.NoError(s.t, s.Edit(scene.Rename{Entity: scene.EntityID(s.id), Name: scene.EntityName(name)}))
}

func TestSave(t *testing.T) {
	s, _ := running(t)
	before := s.readFile()
	view := s.viewer.view()
	assert.Equal(t, "main.toml", view.SceneFile)
	assert.False(t, view.Unsaved)
	require.NoError(t, s.Save(false))
	assert.Equal(t, before, s.readFile(), "saving an unchanged scene changes nothing")

	s.rename("Tower")
	assert.True(t, s.viewer.view().Unsaved)
	assert.Equal(t, before, s.readFile())
	require.NoError(t, s.Save(false))
	assert.False(t, s.viewer.view().Unsaved)
	assert.Equal(t, strings.Replace(before, "Square", "Tower", 1), s.readFile())

	s.Undo()
	assert.True(t, s.viewer.view().Unsaved, "the file has the newer name")
}

func TestSaveThatFails(t *testing.T) {
	s, _ := running(t)
	s.rename("Tower")
	require.NoError(t, os.Remove(s.path))
	require.NoError(t, os.Mkdir(s.path, 0o755))
	assert.Error(t, s.Save(false))
	assert.True(t, s.viewer.view().Unsaved)
}

func TestAChangedFileIsLoaded(t *testing.T) {
	s, p := running(t)
	s.rename("Tower")
	s.change(p)
	s.Undo()
	s.change(p)
	s.changeFile(`"Square"`, `"Castle"`)
	view := s.waitFor(t, "loaded", func(v View) bool { return v.Entities[0].Name == "Castle" })
	assert.False(t, view.Unsaved)
	assert.False(t, view.CanRedo, "the history was about another scene")
	assert.Equal(t, "Castle", (<-p.received).(protocol.Load).State.Current.Document.Entities[0].Name)

	s.changeFile("format = 1", "format = broken")
	view = s.waitFor(t, "problem", func(v View) bool { return strings.Contains(v.Problem, "main.toml") })
	assert.Equal(t, "Castle", view.Entities[0].Name)
	s.changeFile("format = broken", "format = 1")
	s.waitFor(t, "no problem", func(v View) bool { return v.Problem == "" })
}

func TestAChangedFileDoesNotReplaceUnsavedEdits(t *testing.T) {
	s, _ := running(t)
	s.rename("Tower")
	s.changeFile(`"Square"`, `"Castle"`)
	assert.ErrorIs(t, s.Save(false), ErrChangedOnDisk, "saving must notice at once")
	view := s.waitFor(t, "problem", func(v View) bool { return strings.Contains(v.Problem, "unsaved") })
	assert.Equal(t, "Tower", view.Entities[0].Name)
	assert.Contains(t, s.readFile(), "Castle")

	require.NoError(t, s.Save(true))
	assert.Contains(t, s.readFile(), "Tower")
	assert.Empty(t, s.viewer.view().Problem)

	s.rename("Keep")
	s.changeFile(`"Tower"`, `"Castle"`)
	require.NoError(t, s.Revert())
	view = s.viewer.view()
	assert.Equal(t, "Castle", view.Entities[0].Name)
	assert.False(t, view.Unsaved || view.CanUndo)
}

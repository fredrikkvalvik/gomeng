package session

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func TestNewAndOtherScenes(t *testing.T) {
	s, p := running(t)
	assert.Equal(t, []string{"main.toml"}, s.viewer.view().Scenes)
	s.SetPlaying(true)
	<-p.received

	require.NoError(t, s.NewScene("menu", false))
	assert.Equal(t, protocol.Play{}, <-p.received)
	assert.Empty(t, (<-p.received).(protocol.Load).State.Current.Document.Entities)
	view := s.viewer.view()
	assert.Equal(t, "menu.toml", view.SceneFile)
	assert.Equal(t, []string{"main.toml", "menu.toml"}, view.Scenes)
	assert.False(t, view.Playing)
	assert.False(t, view.Unsaved)
	assert.False(t, view.CanUndo)
	assert.Empty(t, view.Entities)

	added, err := s.Add(New{})
	require.NoError(t, err)
	<-p.received
	require.NoError(t, s.Save(false))
	require.NoError(t, s.OpenScene("main.toml"))
	assert.Equal(t, protocol.Play{}, <-p.received)
	assert.Equal(t, s.id, (<-p.received).(protocol.Load).State.Current.Document.Entities[0].ID)
	require.NoError(t, s.OpenScene("menu.toml"))
	assert.Equal(t, added, s.viewer.view().Entities[0].ID)
}

func TestTemplates(t *testing.T) {
	s, p := running(t)
	assert.Empty(t, s.viewer.view().Templates)
	require.NoError(t, s.NewTemplate("enemy"))
	assert.Equal(t, protocol.Play{}, <-p.received)
	state := (<-p.received).(protocol.Load).State
	path := filepath.Join("templates", "enemy.toml")
	assert.Equal(t, path, state.Editing)
	assert.Equal(t, path, state.Current.File)
	view := s.viewer.view()
	assert.Equal(t, path, view.SceneFile)
	assert.Equal(t, []string{path}, view.Templates)
	assert.Equal(t, []string{"main.toml"}, view.Scenes)
	require.Len(t, view.Entities, 1)
	assert.Equal(t, "enemy", view.Entities[0].Name)

	// There is one entity that all others move with.
	added, err := s.Add(New{})
	require.NoError(t, err)
	assert.Contains(t, s.viewer.view().Entities, Entity{ID: added, Parent: view.Entities[0].ID, Name: "Entity"})

	assert.ErrorContains(t, s.NewTemplate("enemy"), "there is a template enemy already")
	require.NoError(t, s.OpenScene("main.toml"))
	require.NoError(t, s.OpenScene(path))
	assert.Equal(t, path, s.viewer.view().SceneFile)
}

func TestEntitiesThatOnlyTheGameHas(t *testing.T) {
	s, p := running(t)
	edited := len(s.viewer.view().Entities)
	send := func(m protocol.Message) { require.NoError(t, p.conn.Send(m)) }
	send(protocol.Others{Entities: []protocol.EntityName{{ID: "made", Name: "Enemy", Scene: "scenes/main.toml", Made: true}}})
	view := s.waitFor(t, "the enemy", func(v View) bool { return len(v.Entities) > edited })
	assert.Equal(t, Entity{ID: "made", Name: "Enemy", Running: true, Scene: "main.toml", Made: true}, view.Entities[edited])
	assert.False(t, view.Unsaved)

	s.Select("made")
	assert.Nil(t, s.viewer.view().Selected, "only the game knows it")
	send(protocol.EntityState{ID: "made"})
	s.waitFor(t, "its state", func(v View) bool { return v.Selected != nil && v.Selected.ID == "made" })
	assert.Error(t, s.Edit(scene.Rename{Entity: "made", Name: "Friend"}))

	send(protocol.Others{Scene: "scenes/battle.toml"})
	view = s.waitFor(t, "the other scene", func(v View) bool { return v.Elsewhere != "" })
	assert.Equal(t, "battle.toml", view.Elsewhere)
	assert.Len(t, view.Entities, edited)
	assert.Nil(t, view.Selected)
}

func TestBadSceneNames(t *testing.T) {
	s, _ := running(t)
	for _, name := range []string{"", "  ", "../up", `a\b`, ".hidden", "main", "main.toml"} {
		assert.Error(t, s.NewScene(name, false), name)
	}
	assert.Error(t, s.OpenScene("missing.toml"))
	assert.Equal(t, "main.toml", s.viewer.view().SceneFile)
}

func TestScenesOnDiskShowUp(t *testing.T) {
	s, _ := running(t)
	other := filepath.Join(filepath.Dir(s.path), "boss.toml")
	require.NoError(t, scene.New().Save(other))
	s.waitFor(t, "the new file", func(v View) bool { return len(v.Scenes) == 2 })
}

func TestANewVersionStaysInTheOpenScene(t *testing.T) {
	s, _ := running(t)
	require.NoError(t, s.NewScene("menu", false))
	s.launcher.edited <- struct{}{}
	s.next("", false)
	assert.Equal(t, "menu.toml", s.viewer.view().SceneFile, "the game still starts with main.toml")
}

func TestASceneTheGameCannotLoadCanBeRepaired(t *testing.T) {
	s, p := running(t)
	require.NoError(t, s.NewScene("menu", false))
	<-p.received
	<-p.received
	require.NoError(t, p.conn.Send(protocol.Ready{Problem: "no such image"}))
	s.waitFor(t, "the problem", func(v View) bool { return v.Problem != "" })

	_, err := s.Add(New{})
	require.NoError(t, err)
	load, ok := (<-p.received).(protocol.Load)
	require.True(t, ok, "the game does not have this scene, so the edit alone means nothing to it")
	assert.Len(t, load.State.Current.Document.Entities, 1)
	require.NoError(t, p.conn.Send(protocol.Ready{}))
	require.Eventually(t, func() bool {
		s.Session.mu.Lock()
		defer s.Session.mu.Unlock()
		return !s.behind
	}, time.Second, time.Millisecond)
	_, err = s.Add(New{})
	require.NoError(t, err)
	assert.IsType(t, protocol.Change{}, <-p.received)
}

func TestCopyAScene(t *testing.T) {
	s, _ := running(t)
	require.NoError(t, s.Edit(scene.Rename{Entity: s.id, Name: "Hero"}))
	from := filepath.Base(s.path)
	assert.Error(t, s.CopyScene(from, strings.TrimSuffix(from, ".toml")), "that name is taken")
	require.NoError(t, s.CopyScene(from, "other"))
	view := s.viewer.view()
	assert.Equal(t, "other.toml", view.SceneFile)
	assert.Equal(t, "Hero", view.Entities[0].Name, "unsaved edits are in it too")
	assert.Equal(t, []string{from}, view.UnsavedScenes)
	assert.NotContains(t, s.readFile(), "Hero")
}

func TestNewSceneIn3D(t *testing.T) {
	s, _ := running(t)
	require.NoError(t, s.NewScene("island", true))
	view := s.viewer.view()
	require.Len(t, view.Entities, 5)
	assert.True(t, view.Entities[0].Is3D)

	added, err := s.Add(New{Parent: view.Entities[0].ID})
	require.NoError(t, err)
	i := slices.IndexFunc(s.viewer.view().Entities, func(e Entity) bool { return e.ID == added })
	require.GreaterOrEqual(t, i, 0)
	assert.True(t, s.viewer.view().Entities[i].Is3D, "a child of something in 3D is in 3D too")
}

// Until the game has loaded a scene, it still tells about it as one that runs beside
// another. That happens when the global scene is opened.
func TestNoEntityIsListedTwice(t *testing.T) {
	s, p := running(t)
	before := s.viewer.view().Entities
	require.NoError(t, p.conn.Send(protocol.Others{Entities: []protocol.EntityName{
		{ID: before[0].ID, Name: "Same", Scene: "scenes/global.toml"},
		{ID: "other", Name: "Other", Scene: "scenes/global.toml"},
	}}))
	view := s.waitFor(t, "the other", func(v View) bool { return len(v.Entities) > len(before) })
	assert.Equal(t, before, view.Entities[:len(before)])
	assert.Len(t, view.Entities, len(before)+1)
}

func TestScenesStayOpenWithTheirEdits(t *testing.T) {
	s, p := running(t)
	s.rename("Tower")
	s.change(p)
	require.NoError(t, s.NewScene("menu", false))
	added, err := s.Add(New{})
	require.NoError(t, err)
	view := s.viewer.view()
	assert.Equal(t, []string{"main.toml", "menu.toml"}, view.UnsavedScenes)
	assert.Contains(t, s.readFile(), "Square")

	// One history: the last edit first, wherever it is.
	require.NoError(t, s.OpenScene("main.toml"))
	assert.Equal(t, "Tower", s.viewer.view().Entities[0].Name)
	s.Undo()
	view = s.viewer.view()
	assert.Equal(t, "menu.toml", view.SceneFile)
	assert.Empty(t, view.Entities)
	s.Undo()
	view = s.viewer.view()
	assert.Equal(t, "main.toml", view.SceneFile)
	assert.Equal(t, "Square", view.Entities[0].Name)
	assert.False(t, view.Unsaved)

	s.Redo()
	s.Redo()
	assert.Equal(t, added, s.viewer.view().Entities[0].ID)
	require.NoError(t, s.Save(false))
	assert.Contains(t, s.readFile(), "Tower")
	assert.Empty(t, s.viewer.view().UnsavedScenes)
}

func TestAFileOfAnotherOpenSceneChanges(t *testing.T) {
	s, _ := running(t)
	s.rename("Tower")
	require.NoError(t, s.NewScene("menu", false))
	s.changeFile(`"Square"`, `"Castle"`)
	view := s.waitFor(t, "problem", func(v View) bool { return strings.Contains(v.Problem, "main.toml") })
	assert.Equal(t, "menu.toml", view.SceneFile)
	assert.ErrorIs(t, s.Save(false), ErrChangedOnDisk)
	require.NoError(t, s.Revert())
	view = s.viewer.view()
	assert.Equal(t, "menu.toml", view.SceneFile)
	assert.False(t, view.Unsaved || view.CanUndo)
	assert.Empty(t, view.Problem)
}

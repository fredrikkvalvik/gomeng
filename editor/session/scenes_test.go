package session

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func TestNewAndOtherScenes(t *testing.T) {
	s, p := running(t)
	assert.Equal(t, []paths.InGame{mainScene}, s.viewer.view().Scenes)
	s.SetPlaying(true)
	<-p.received

	require.NoError(t, s.NewScene(sceneNamed("menu"), false))
	assert.Equal(t, protocol.Play{}, <-p.received)
	assert.Empty(t, (<-p.received).(protocol.Load).State.Current.Document.Entities)
	view := s.viewer.view()
	assert.Equal(t, menuScene, view.SceneFile)
	assert.Equal(t, []paths.InGame{mainScene, menuScene}, view.Scenes)
	assert.False(t, view.Playing)
	assert.False(t, view.Unsaved)
	assert.False(t, view.CanUndo)
	assert.Empty(t, view.Entities)

	added, err := s.Add(New{})
	require.NoError(t, err)
	<-p.received
	require.NoError(t, s.Save(false))
	require.NoError(t, s.OpenScene(mainScene))
	assert.Equal(t, protocol.Play{}, <-p.received)
	assert.EqualValues(t, s.id, (<-p.received).(protocol.Load).State.Current.Document.Entities[0].ID)
	require.NoError(t, s.OpenScene(menuScene))
	assert.EqualValues(t, added, s.viewer.view().Entities[0].ID)
}

func TestTemplates(t *testing.T) {
	s, p := running(t)
	assert.Empty(t, s.viewer.view().Templates)
	require.NoError(t, s.NewTemplate(templateNamed("enemy")))
	assert.Equal(t, protocol.Play{}, <-p.received)
	state := (<-p.received).(protocol.Load).State
	const enemy paths.InGame = "templates/enemy.toml"
	assert.Equal(t, enemy, state.Editing)
	assert.Equal(t, enemy, state.Current.File)
	view := s.viewer.view()
	assert.Equal(t, enemy, view.SceneFile)
	assert.Equal(t, []paths.InGame{enemy}, view.Templates)
	assert.Equal(t, []paths.InGame{mainScene}, view.Scenes)
	require.Len(t, view.Entities, 1)
	assert.Equal(t, "enemy", view.Entities[0].Name)

	// There is one entity that all others move with.
	added, err := s.Add(New{})
	require.NoError(t, err)
	assert.Contains(t, s.viewer.view().Entities, Entity{ID: added, Parent: view.Entities[0].ID, Name: "Entity"})

	assert.ErrorContains(t, s.NewTemplate(templateNamed("enemy")), "there is a template enemy already")
	require.NoError(t, s.OpenScene(mainScene))
	require.NoError(t, s.OpenScene(enemy))
	assert.Equal(t, enemy, s.viewer.view().SceneFile)
}

func TestEntitiesThatOnlyTheGameHas(t *testing.T) {
	s, p := running(t)
	edited := len(s.viewer.view().Entities)
	send := func(m protocol.Message) { require.NoError(t, p.conn.Send(m)) }
	send(protocol.Others{Entities: []protocol.EntityName{{ID: "made", Name: "Enemy", Scene: mainScene, Made: true}}})
	view := s.waitFor(t, "the enemy", func(v View) bool { return len(v.Entities) > edited })
	assert.Equal(t, Entity{ID: "made", Name: "Enemy", Running: true, Scene: mainScene, Made: true}, view.Entities[edited])
	assert.False(t, view.Unsaved)

	s.Select("made")
	assert.Nil(t, s.viewer.view().Selected, "only the game knows it")
	send(protocol.EntityState{ID: "made"})
	s.waitFor(t, "its state", func(v View) bool { return v.Selected != nil && v.Selected.ID == "made" })
	assert.Error(t, s.Edit(scene.Rename{Entity: "made", Name: "Friend"}))

	const battle paths.InGame = "scenes/battle.toml"
	send(protocol.Others{Scene: battle})
	view = s.waitFor(t, "the other scene", func(v View) bool { return v.Elsewhere.IsSet() })
	assert.Equal(t, battle, view.Elsewhere)
	assert.Len(t, view.Entities, edited)
	assert.Nil(t, view.Selected)
}

func TestBadSceneNames(t *testing.T) {
	s, _ := running(t)
	for _, name := range []string{"", "  ", "../up", `a\b`, ".hidden"} {
		_, err := NewSceneRef(name)
		assert.Error(t, err, name)
	}
	taken, err := NewSceneRef("main.toml")
	require.NoError(t, err)
	assert.Equal(t, sceneNamed("main"), taken)
	assert.Error(t, s.NewScene(taken, false))
	assert.Error(t, s.OpenScene("scenes/missing.toml"))
	assert.Equal(t, mainScene, s.viewer.view().SceneFile)
}

func TestScenesOnDiskShowUp(t *testing.T) {
	s, _ := running(t)
	require.NoError(t, scene.New().Save(s.dir.Join("scenes/boss.toml")))
	s.waitFor(t, "the new file", func(v View) bool { return len(v.Scenes) == 2 })
}

func TestScenesBeforeThereIsAGame(t *testing.T) {
	dir, _ := gameWith(t, scene.New())
	launcher := fakeGame{builds: make(chan error, 1), edited: make(chan struct{})}
	launcher.builds <- errors.New("undefined: speed")
	seen := &viewer{}
	s := Start(launcher, dir, seen.output())
	t.Cleanup(s.Close)
	view := seen.waitFor(t, "the failure", func(v View) bool { return v.Failed != "" })
	assert.Equal(t, []paths.InGame{mainScene}, view.Scenes)
	assert.Equal(t, mainScene, view.StartScene)

	require.NoError(t, scene.New().Save(menuScene.OnDisk(dir)))
	seen.waitFor(t, "the new file", func(v View) bool { return len(v.Scenes) == 2 })
	require.NoError(t, s.PutUnder(false, "menu", "main"))
	assert.Equal(t, map[string]string{"menu": "main"}, seen.view().Names.Scenes)
	require.NoError(t, s.OpenScene(menuScene))
	assert.Error(t, s.OpenScene("scenes/missing.toml"))
	assert.False(t, seen.view().SceneFile.IsSet(), "without a game, no scene is open")
}

func TestASceneChosenWhileTheGameLoadsAnother(t *testing.T) {
	started := make(chan struct{}) // the game can be faster than newStudio
	s := newStudio(t, func(s *studio) {
		require.NoError(t, scene.New().Save(menuScene.OnDisk(s.path.Folder().Folder())))
		s.meanwhile = func() {
			<-started
			assert.NoError(t, s.OpenScene(menuScene))
		}
	})
	close(started)
	p := s.next("", false)
	assert.Len(t, p.begin.State.Current.Document.Entities, 2, "it began with main")
	s.waitFor(t, "the chosen scene", func(v View) bool { return v.SceneFile == menuScene })
	assert.Equal(t, protocol.Play{}, <-p.received)
	assert.Empty(t, (<-p.received).(protocol.Load).State.Current.Document.Entities)
}

func TestANewVersionStaysInTheOpenScene(t *testing.T) {
	s, _ := running(t)
	require.NoError(t, s.NewScene(sceneNamed("menu"), false))
	s.launcher.edited <- struct{}{}
	s.next("", false)
	assert.Equal(t, menuScene, s.viewer.view().SceneFile, "the game still starts with main.toml")
}

func TestASceneTheGameCannotLoadCanBeRepaired(t *testing.T) {
	s, p := running(t)
	require.NoError(t, s.NewScene(sceneNamed("menu"), false))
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
	assert.Error(t, s.CopyScene(mainScene, sceneNamed("main")), "that name is taken")
	require.NoError(t, s.CopyScene(mainScene, sceneNamed("other")))
	view := s.viewer.view()
	assert.EqualValues(t, "scenes/other.toml", view.SceneFile)
	assert.Equal(t, "Hero", view.Entities[0].Name, "unsaved edits are in it too")
	assert.Equal(t, []paths.InGame{mainScene}, view.UnsavedScenes)
	assert.NotContains(t, s.readFile(), "Hero")
}

func TestNewSceneIn3D(t *testing.T) {
	s, _ := running(t)
	require.NoError(t, s.NewScene(sceneNamed("island"), true))
	view := s.viewer.view()
	require.Len(t, view.Entities, 5)
	assert.True(t, view.Entities[0].Is3D)

	added, err := s.Add(New{Parent: view.Entities[0].ID})
	require.NoError(t, err)
	assert.True(t, s.entity(added).Is3D, "a child of something in 3D is in 3D too")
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
	require.NoError(t, s.NewScene(sceneNamed("menu"), false))
	added, err := s.Add(New{})
	require.NoError(t, err)
	view := s.viewer.view()
	assert.Equal(t, []paths.InGame{mainScene, menuScene}, view.UnsavedScenes)
	assert.Contains(t, s.readFile(), "Square")

	// One history: the last edit first, wherever it is.
	require.NoError(t, s.OpenScene(mainScene))
	assert.Equal(t, "Tower", s.viewer.view().Entities[0].Name)
	s.Undo()
	view = s.viewer.view()
	assert.Equal(t, menuScene, view.SceneFile)
	assert.Empty(t, view.Entities)
	s.Undo()
	view = s.viewer.view()
	assert.Equal(t, mainScene, view.SceneFile)
	assert.Equal(t, "Square", view.Entities[0].Name)
	assert.False(t, view.Unsaved)

	s.Redo()
	s.Redo()
	assert.EqualValues(t, added, s.viewer.view().Entities[0].ID)
	require.NoError(t, s.Save(false))
	assert.Contains(t, s.readFile(), "Tower")
	assert.Empty(t, s.viewer.view().UnsavedScenes)
}

func TestAFileOfAnotherOpenSceneChanges(t *testing.T) {
	s, _ := running(t)
	s.rename("Tower")
	require.NoError(t, s.NewScene(sceneNamed("menu"), false))
	s.changeFile(`"Square"`, `"Castle"`)
	view := s.waitFor(t, "problem", func(v View) bool { return strings.Contains(v.Problem, "main.toml") })
	assert.Equal(t, menuScene, view.SceneFile)
	assert.ErrorIs(t, s.Save(false), ErrChangedOnDisk)
	require.NoError(t, s.Revert())
	view = s.viewer.view()
	assert.Equal(t, menuScene, view.SceneFile)
	assert.False(t, view.Unsaved || view.CanUndo)
	assert.Empty(t, view.Problem)
}

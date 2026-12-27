package session

import (
	"path/filepath"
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

	require.NoError(t, s.NewScene("menu"))
	assert.Equal(t, protocol.Play{}, <-p.received)
	assert.Empty(t, (<-p.received).(protocol.Load).State.Document.Entities)
	view := s.viewer.view()
	assert.Equal(t, "menu.toml", view.SceneFile)
	assert.Equal(t, []string{"main.toml", "menu.toml"}, view.Scenes)
	assert.False(t, view.Playing)
	assert.False(t, view.Unsaved)
	assert.False(t, view.CanUndo)
	assert.Empty(t, view.Entities)

	added, err := s.Add("")
	require.NoError(t, err)
	<-p.received
	require.NoError(t, s.Save(false))
	require.NoError(t, s.OpenScene("main.toml"))
	assert.Equal(t, protocol.Play{}, <-p.received)
	assert.Equal(t, s.id, (<-p.received).(protocol.Load).State.Document.Entities[0].ID)
	require.NoError(t, s.OpenScene("menu.toml"))
	assert.Equal(t, added, s.viewer.view().Entities[0].ID)
}

func TestBadSceneNames(t *testing.T) {
	s, _ := running(t)
	for _, name := range []string{"", "  ", "../up", `a\b`, ".hidden", "main", "main.toml"} {
		assert.Error(t, s.NewScene(name), name)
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
	require.NoError(t, s.NewScene("menu"))
	s.launcher.edited <- struct{}{}
	s.next("", false)
	assert.Equal(t, "menu.toml", s.viewer.view().SceneFile, "the game still starts with main.toml")
}

func TestASceneTheGameCannotLoadCanBeRepaired(t *testing.T) {
	s, p := running(t)
	require.NoError(t, s.NewScene("menu"))
	<-p.received
	<-p.received
	require.NoError(t, p.conn.Send(protocol.Ready{Problem: "no such image"}))
	s.waitFor(t, "the problem", func(v View) bool { return v.Problem != "" })

	_, err := s.Add("")
	require.NoError(t, err)
	load, ok := (<-p.received).(protocol.Load)
	require.True(t, ok, "the game does not have this scene, so the edit alone means nothing to it")
	assert.Len(t, load.State.Document.Entities, 1)
	require.NoError(t, p.conn.Send(protocol.Ready{}))
	require.Eventually(t, func() bool {
		s.Session.mu.Lock()
		defer s.Session.mu.Unlock()
		return !s.behind
	}, time.Second, time.Millisecond)
	_, err = s.Add("")
	require.NoError(t, err)
	assert.IsType(t, protocol.Change{}, <-p.received)
}

package ui

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// eventually waits for something that is done beside the UI thread.
func (s *screen) eventually(what string, done func() bool) {
	s.t.Helper()
	require.Eventually(s.t, done, 2*time.Second, time.Millisecond, what)
	s.frame()
}

func (s *screen) unsaved() {
	s.t.Helper()
	v := view(5)
	v.SceneFile, v.Scenes = "main.toml", []string{"main.toml", "menu.toml"}
	v.Unsaved, v.UnsavedScenes = true, []string{"main.toml"}
	s.show(v)
}

func TestTitle(t *testing.T) {
	assert.Equal(t, "mover – Gomeng", titleOf(session.View{Project: "mover"}))
	assert.Equal(t, "main (unsaved) – mover – Gomeng", titleOf(session.View{Project: "mover", SceneFile: "main.toml", Unsaved: true}))
}

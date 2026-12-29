package ui

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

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

func TestOpenProjectFromTheStartPage(t *testing.T) {
	m := newModel()
	s := &screen{t: t, ui: fluidui.NewUI(), m: m, r: &recorder{}}
	require.NoError(t, s.ui.AddTree(content(m)))
	s.frame()
	m.addEntity()
	assert.Contains(t, m.problem.Get(), "open a project first")

	folder := "/bad"
	m.pickFolder = func() (string, error) { return folder, nil }
	m.open = func(dir string) (controls, error) {
		if dir == "/bad" {
			return nil, errors.New("not a game")
		}
		return s.r, nil
	}
	m.recentProjects = func() []string { return []string{"/good"} }
	m.emptyLog = func() {}
	s.press("open-project")
	s.eventually("the problem", func() bool { return m.mistake.Get() == "not a game" })
	assert.True(t, m.noProject.Get())

	folder = "/good"
	s.press("open-project")
	s.eventually("the project", func() bool { return len(m.recent.Get()) == 1 })
	assert.False(t, m.noProject.Get())
	assert.Empty(t, m.problem.Get())
	m.addEntity()
	assert.Equal(t, []string{"add "}, s.r.calls)
}

func TestOpeningAsksAboutUnsavedEdits(t *testing.T) {
	s := newSceneScreen(t)
	opened := make(chan string, 1)
	s.m.open = func(dir string) (controls, error) { opened <- dir; return s.r, nil }
	s.m.recentProjects = func() []string { return nil }
	s.m.emptyLog = func() {}
	s.unsaved()

	s.m.openProject("/other")
	s.frame()
	s.press("leaving-cancel")
	assert.Empty(t, opened)
	s.m.openProject("/other")
	s.frame()
	s.press("leaving-discard")
	s.eventually("opened", func() bool { return len(opened) == 1 })
	assert.Empty(t, s.r.calls, "nothing was saved")
}

func TestSceneMenu(t *testing.T) {
	s := newSceneScreen(t)
	s.m.pickScene("main.toml")
	assert.Empty(t, s.r.calls, "it is open already")
	s.m.pickScene("menu.toml")
	assert.Equal(t, []string{"open menu.toml"}, s.r.calls)

	s.unsaved()
	assert.Equal(t, "main", s.widget("scenes").Text)
	assert.Len(t, s.widget("scenes").Options, 5)
	assert.Equal(t, "main •", s.widget("scenes").Options[0].Label)
	s.m.pickScene("menu.toml")
	assert.Equal(t, []string{"open menu.toml", "open menu.toml"}, s.r.calls, "edits stay, so there is nothing to ask")
}

func TestNewSceneDialog(t *testing.T) {
	s := newSceneScreen(t)
	s.m.pickScene(newSceneChoice)
	s.frame()
	s.r.sceneError = errors.New("there is one already")
	s.typeOver("new-scene-name", "boss")
	s.press("new-scene-create")
	assert.True(t, s.m.naming.Get(), "it stays open to try another name")
	assert.Equal(t, "there is one already", s.widget("new-scene-problem").Text)

	s.r.sceneError = nil
	s.typeOver("new-scene-name", "menu")
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	assert.False(t, s.m.naming.Get())
	assert.Equal(t, []string{"new boss", "new menu"}, s.r.calls)
}

func TestNewTemplateDialog(t *testing.T) {
	s := newSceneScreen(t)
	s.m.pickScene(newTemplateChoice)
	s.frame()
	s.typeOver("new-scene-name", "enemy")
	s.press("new-scene-create")
	assert.Equal(t, []string{"new template enemy"}, s.r.calls)
}

func TestTitle(t *testing.T) {
	assert.Equal(t, "mover – Gomeng", titleOf(session.View{Project: "mover"}))
	assert.Equal(t, "main (unsaved) – mover – Gomeng", titleOf(session.View{Project: "mover", SceneFile: "main.toml", Unsaved: true}))
}

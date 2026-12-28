package ui

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestNewProject(t *testing.T) {
	m := newModel()
	s := &screen{t: t, ui: fluidui.NewUI(), m: m, r: &recorder{}}
	require.NoError(t, s.ui.AddTree(content(m)))
	s.frame()
	m.newGamesIn = func() string { return "/games" }
	m.pickPlace = func() (string, error) { return "/other", nil }
	m.recentProjects = func() []string { return []string{"/other/my-game"} }
	m.emptyLog = func() {}
	opened := ""
	m.open = func(dir string) (controls, error) { opened = dir; return s.r, nil }
	wrong := errors.New("no internet")
	var asked []string
	m.makeGame = func(parent, name string) (string, error) {
		asked = append(asked, parent+" "+name)
		return "/other/my-game", wrong
	}

	s.press("start-new-project")
	s.typeOver("new-project-name", "My Game")
	assert.Equal(t, "Folder: /games/my-game", s.widget("new-project-place").Text)
	s.press("new-project-choose")
	s.eventually("the folder", func() bool { return m.creating.parent.Get() == "/other" })
	s.frame()
	s.press("new-project-create")
	s.eventually("the problem", func() bool { return !m.creating.busy.Get() })
	s.frame()
	assert.Equal(t, "no internet", s.widget("new-project-problem").Text)
	assert.True(t, m.creating.open.Get(), "it stays open to try again")

	wrong = nil
	s.press("new-project-create")
	s.eventually("the project", func() bool { return !m.creating.busy.Get() })
	assert.False(t, m.creating.open.Get())
	assert.Equal(t, "/other/my-game", opened)
	assert.False(t, m.noProject.Get())
	assert.Equal(t, []string{"/other My Game", "/other My Game"}, asked)
}

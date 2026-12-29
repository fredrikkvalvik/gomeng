package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestBestMatches(t *testing.T) {
	var all []found
	for _, name := range []string{"old boss", "boss", "boss room", "embossed", "BigBoss", "b-o-s-s", "cave"} {
		all = append(all, found{id: name, name: name, detail: "scene", at: session.Place{Scene: name}})
	}
	all = append(all, found{id: "rat", name: "rat", detail: "bosses"})
	names := func(search string, past ...session.Place) (names []string) {
		for _, one := range bestMatches(all, search, past) {
			names = append(names, one.name)
		}
		return names
	}
	assert.Equal(t, []string{"boss", "boss room", "old boss", "BigBoss", "embossed", "rat", "b-o-s-s"}, names("boss"))
	assert.Equal(t, []string{"boss", "boss room", "BigBoss", "old boss"}, names("BOSS", session.Place{Scene: "old boss"}, session.Place{Scene: "BigBoss", Entity: "a"})[:4], "the last one first")
	assert.Equal(t, []string{"rat"}, names("rat bosses"))
	assert.Equal(t, "cave", names("", session.Place{Scene: "cave"})[0])
	assert.Empty(t, names("boss xyz"))
}

// find opens the finder, types a search and presses Enter.
func (s *screen) find(search string) {
	s.t.Helper()
	s.m.finder.start()
	s.frame()
	s.frame()
	require.Equal(s.t, findingID+"::input", s.ui.Focused())
	for _, letter := range search {
		s.ui.TextInput(string(letter))
		s.frame()
	}
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	s.frame()
	assert.False(s.t, s.m.finder.open.Get())
}

func TestGoToAnything(t *testing.T) {
	s := projectScreen(t)
	s.find("boss")
	assert.Equal(t, []string{"open boss.toml"}, s.r.calls)
	s.find("")
	assert.Equal(t, "main.toml", s.m.sceneFile.Get(), "nothing typed goes to where the user was last")
	s.find("new scene")
	s.frame()
	assert.Equal(t, nameFieldID, s.ui.Focused(), "commands are there too")
}

func TestGoToAFile(t *testing.T) {
	s := projectScreen(t)
	s.m.files.Set([]session.File{{Path: "assets/rocks/grey.png", Kind: api.FileImage}})
	s.m.panels.toggle(bottomPanel)
	s.find("grey")
	assert.False(t, s.m.panels.layout.Get().Bottom.Hidden)
	assert.Equal(t, "assets/rocks", s.m.browser.folder.Get())
	require.Len(t, s.m.browser.shown.Get(), 1)
	assert.Equal(t, "assets/rocks/grey.png", s.m.browser.shown.Get()[0].path())
}

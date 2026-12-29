package ui

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

func (s *screen) typeName(name string) {
	s.t.Helper()
	s.frame()
	s.frame() // the field gets the focus once it shows
	require.Equal(s.t, nameFieldID, s.ui.Focused())
	s.typeOver(nameFieldID, name)
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
}

func TestMakingAScene(t *testing.T) {
	s := projectScreen(t)
	s.r.sceneError = errors.New("there is one already")
	s.m.list.act(choiceScene)
	assert.False(t, s.m.inside.Get(), "the row is in the project")
	s.typeName("boss")
	assert.Contains(t, s.m.problem.Get(), "there is one already")
	assert.True(t, s.shown(nameFieldID), "it stays, to try another name")
	s.r.sceneError = nil
	s.typeOver(nameFieldID, "castle")
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	assert.Equal(t, []string{"new boss", "new castle"}, s.r.calls)
	assert.Empty(t, s.m.problem.Get())
	assert.False(t, s.shown(nameFieldID))
	assert.False(t, s.r.in3D)
	s.m.list.act(choiceScene3D)
	s.typeName("island")
	assert.True(t, s.r.in3D)
}

func TestMakingUnderANode(t *testing.T) {
	s := projectScreen(t)
	s.press("outside")
	s.m.list.clicked = "scene:main.toml"
	s.m.list.act(choiceScene)
	s.typeName("cave")
	s.m.list.clicked = "scene:boss.toml"
	s.m.list.act(choiceCopy)
	s.typeName("boss 2")
	s.m.list.clicked = "scene:boss.toml"
	s.m.list.act(choiceGroup)
	s.typeName("Fights")
	assert.Equal(t, []string{"new cave", "put false cave under main", "copy boss.toml boss 2", "put false boss under Fights"}, s.r.calls)
}

func TestLeavingTheNewRow(t *testing.T) {
	s := projectScreen(t)
	s.m.list.act(choiceTemplate)
	s.frame()
	s.frame()
	s.ui.KeyDown(fluidui.KeyEscape, false)
	s.frame()
	assert.Empty(t, s.r.calls)
	assert.True(t, s.m.inside.Get(), "back to where the user was")

	s.m.list.act(choiceTemplate)
	s.frame()
	s.m.visit(session.Place{Scene: "boss.toml"})
	assert.Equal(t, []string{"open boss.toml"}, s.r.calls, "without a name, nothing is made")
	assert.Equal(t, making{}, s.m.list.making.Get())
}

func TestMakingATemplateOfAnEntity(t *testing.T) {
	s := projectScreen(t)
	s.m.selected.Set("a")
	s.m.act("make-template")
	s.frame()
	assert.Equal(t, "square", s.widget(nameFieldID).Text, "it begins with the entity's name")
	s.typeName("tower")
	assert.Equal(t, []string{"make template a tower"}, s.r.calls)
	assert.True(t, s.m.inside.Get(), "the scene stays")
}

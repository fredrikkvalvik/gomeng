package ui

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// projectScreen has a game in which opening a scene works.
func projectScreen(t *testing.T) *screen {
	t.Helper()
	s := newSceneScreen(t)
	s.r.onOpen = func(name string) { s.show(largerView(name)) }
	s.show(largerView("main.toml"))
	return s
}

func largerView(open string) session.View {
	v := towersView()
	v.SceneFile, v.Scenes = open, []string{"boss.toml", "global.toml", "main.toml"}
	v.Templates = []string{"templates/goblin.toml"}
	v.StartScene, v.GlobalScene = "main.toml", "global.toml"
	v.UnsavedScenes = []string{"boss.toml"}
	if open != "main.toml" {
		v.Entities = []session.Entity{{ID: "x", Name: "Other"}}
	}
	return v
}

func (s *screen) listed() (lines []string) {
	for _, n := range s.m.list.nodes {
		line := n.Text
		if n.Parent != "" {
			line = "  " + line
		}
		if n.Detail != "" {
			line += " " + n.Detail
		}
		lines = append(lines, line)
	}
	return lines
}

func TestTheProjectShowsEverything(t *testing.T) {
	s := projectScreen(t)
	assert.True(t, s.shown(treeID), "it begins inside the scene")
	s.press("outside")
	assert.False(t, s.shown(treeID))
	assert.Equal(t, []string{"Scenes", "  global", "  boss •", "  main", "Templates", "  goblin", "Data", "  cards 1", "  towers 2"}, s.listed())
	assert.Equal(t, "scene:main.toml", s.m.list.view.State().Selected, "that is still in the middle")
	assert.Equal(t, globalMark, s.m.list.marks["scene:global.toml"].mark)
	assert.Equal(t, startMark, s.m.list.marks["scene:main.toml"].mark)

	s.m.search.Set("GOB")
	s.frame()
	assert.Equal(t, []string{"Templates", "  goblin"}, s.listed())
	s.m.list.open("template:templates/goblin.toml")
	s.frame()
	assert.True(t, s.shown(treeID), "it shows what is inside")
	assert.Equal(t, "goblin", s.widget("inside").Text)
	assert.Empty(t, s.m.search.Get())
}

func TestEscapeLeadsOut(t *testing.T) {
	s := projectScreen(t)
	require.NoError(t, s.ui.Focus(sceneID))
	s.ui.KeyDown(fluidui.KeyEscape, false)
	s.frame()
	assert.True(t, s.shown(treeID), "only in the list")

	s.m.findEntity()
	s.ui.TextInput("a")
	s.frame()
	s.ui.KeyDown(fluidui.KeyEscape, false)
	s.frame()
	assert.True(t, s.shown(treeID), "the first one ends the search")
	require.NoError(t, s.ui.Focus(treeID))
	s.ui.KeyDown(fluidui.KeyEscape, false)
	s.frame()
	assert.False(t, s.shown(treeID))
	assert.Equal(t, projectListID, s.ui.Focused())
	assert.Empty(t, s.r.calls)

	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	assert.True(t, s.shown(treeID), "it goes back in")
	assert.Empty(t, s.r.calls, "the scene was open all the time")
	assert.Equal(t, treeID, s.ui.Focused())
}

func TestATableLeavesTheProjectInView(t *testing.T) {
	s := projectScreen(t)
	s.m.visit(session.Place{Table: "towers"})
	s.frame()
	assert.False(t, s.shown(treeID))
	assert.Equal(t, "data:towers", s.m.list.view.State().Selected)
	assert.Equal(t, "towers", s.widget("path/name").Text)
	s.press("back")
	assert.True(t, s.shown(treeID))
	assert.Equal(t, "main", s.widget("path/name").Text)
}

func TestBackAndForward(t *testing.T) {
	s := projectScreen(t)
	assert.True(t, s.widget("back").Disabled)
	s.m.selected.Set("a")
	s.m.visit(session.Place{Scene: "boss.toml"})
	assert.Empty(t, s.m.selected.Get())
	s.m.selected.Set("x")
	s.m.visit(session.Place{Table: "towers", Key: "wall"})
	s.frame()

	s.press("back")
	assert.Equal(t, session.Place{Scene: "boss.toml", Entity: "x"}, s.m.here())
	s.press("back")
	assert.Equal(t, session.Place{Scene: "main.toml", Entity: "a"}, s.m.here(), "each place keeps its selection")
	assert.True(t, s.widget("back").Disabled)
	s.shortcutWith(fluidui.KeyRight, fluidui.Modifiers{Alt: true})
	assert.Equal(t, session.Place{Scene: "boss.toml", Entity: "x"}, s.m.here())

	s.m.visit(session.Place{Scene: "main.toml"})
	assert.Equal(t, "a", s.m.selected.Get(), "also when it is opened again")
	s.frame()
	assert.True(t, s.widget("forward").Disabled, "going somewhere else ends what was ahead")

	v := largerView("main.toml")
	v.Scenes = []string{"global.toml", "main.toml"}
	s.show(v)
	s.press("back")
	assert.Equal(t, session.Place{Scene: "main.toml", Entity: "a"}, s.m.here(), "boss is gone, and this is where it began")
}

func TestCompareNames(t *testing.T) {
	names := []string{"level 10", "Boss", "level 2", "level 1b", "cave", "level 01", "level"}
	slices.SortFunc(names, compareNames)
	assert.Equal(t, []string{"Boss", "cave", "level", "level 01", "level 1b", "level 2", "level 10"}, names)
}

func TestScenesUnderNames(t *testing.T) {
	s := projectScreen(t)
	v := largerView("main.toml")
	v.Scenes = []string{"boss 10.toml", "boss 2.toml", "global.toml", "main.toml", "one.toml", "two.toml"}
	v.Templates = []string{"templates/goblin.toml", "templates/ogre.toml"}
	v.Names = session.Names{
		Scenes:    map[string]string{"boss 10": "main", "boss 2": "main", "one": "two", "two": "one", "gone": "main"},
		Templates: map[string]string{"goblin": "Small", "Small": "Enemies", "ogre": "Enemies"},
	}
	s.show(v)
	s.press("outside")
	parents := map[string]string{}
	for _, n := range s.m.list.nodes {
		parents[n.ID] = n.Parent
	}
	assert.Equal(t, "scene:main.toml", parents["scene:boss 2.toml"])
	assert.Equal(t, "scene:", parents["scene:one.toml"], "two that are under each other are under nothing")
	assert.Equal(t, "group:template:Small", parents["template:templates/goblin.toml"])
	assert.Equal(t, "group:template:Enemies", parents["group:template:Small"])
	assert.Equal(t, []string{"Enemies", "Small"}, s.m.project.Get().above("templates/goblin.toml"))
	assert.Empty(t, s.m.project.Get().above("one.toml"))

	s.m.search.Set("gob")
	s.frame()
	assert.Equal(t, []string{"Templates", "  Enemies", "  goblin", "  Small"}, s.listed())
}

func TestDraggingInTheProject(t *testing.T) {
	s := projectScreen(t)
	s.press("outside")
	s.frame() // it gets the pointer once it has been shown
	s.dragRow("scene:boss.toml", "scene:main.toml")
	assert.Equal(t, []string{"put false boss under main"}, s.r.calls, "and nothing is opened")
	s.dragRow("scene:boss.toml", "scene:")
	assert.Equal(t, "put false boss under ", s.r.calls[1])
	s.dragRow("scene:boss.toml", "template:templates/goblin.toml")
	s.dragRow("scene:boss.toml", "scene:global.toml")
	s.dragRow("scene:global.toml", "scene:main.toml")
	assert.Len(t, s.r.calls, 2)

	from := s.row("scene:boss.toml")
	s.ui.PointerDown(from[0], from[1])
	s.ui.PointerUp(from[0], from[1])
	s.frame()
	assert.Equal(t, "open boss.toml", s.r.calls[2])
}

func (s *screen) row(id string) [2]float64 {
	s.t.Helper()
	b, ok := s.m.list.view.RowBounds(id)
	require.True(s.t, ok, id)
	return [2]float64{b.X + 70, b.Y + b.H/2}
}

func (s *screen) dragRow(id, to string) {
	s.t.Helper()
	from, at := s.row(id), s.row(to)
	s.ui.PointerDown(from[0], from[1])
	s.ui.PointerMove(from[0]+8, from[1])
	s.ui.PointerMove(at[0], at[1])
	s.ui.PointerUp(at[0], at[1])
	s.frame()
}

func TestSiblingsWithTheSameName(t *testing.T) {
	var lines []string
	for _, n := range treeNodes([]session.Entity{
		{ID: "a", Name: "Wall", Main: "Sprite"}, {ID: "b", Name: "Wall", Main: "Door"},
		{ID: "c", Name: "Rock", Main: "Model"}, {ID: "d", Name: "Rock", Main: "Model"},
		{ID: "e", Parent: "a", Name: "Wall", Main: "Text"},
	}) {
		lines = append(lines, n.Text+" "+n.Detail)
	}
	assert.Equal(t, []string{"Wall Sprite", "Wall Door", "Rock ", "Rock ", "Wall "}, lines, "only if it helps")
}

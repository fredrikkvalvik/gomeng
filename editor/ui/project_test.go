package ui

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

func TestMarksInTheProject(t *testing.T) {
	s := projectScreen(t)
	s.press("outside")
	assert.Equal(t, []string{"Scenes", "  global", "  boss •", "  main", "Templates", "  goblin", "Data", "  cards 1", "  towers 2"}, s.listed())
	assert.Equal(t, globalMark, s.m.list.marks["scene:global.toml"].mark)
	assert.Equal(t, startMark, s.m.list.marks["scene:main.toml"].mark)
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

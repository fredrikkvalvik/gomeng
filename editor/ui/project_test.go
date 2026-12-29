package ui

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// These tests are about the lines of the lists, without a window.

func linesOf(p contents, search string) (lines []string) {
	for _, n := range projectNodes(p, search) {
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
	p := contents{
		scenes: []string{"boss.toml", "global.toml", "main.toml"}, templates: []string{"templates/goblin.toml"}, unsaved: []string{"boss.toml"},
		start: "main.toml", global: "global.toml", tables: []tableLine{{name: "cards", entries: 1}, {name: "towers", entries: 2}},
	}
	assert.Equal(t, []string{"Scenes", "  global", "  boss •", "  main", "Templates", "  goblin", "Data", "  cards 1", "  towers 2"}, linesOf(p, ""))
	m := newModel()
	m.project.Set(p)
	for at, want := range map[session.Place]mark{
		{Scene: "global.toml"}: globalMark, {Scene: "main.toml"}: startMark, {Scene: "boss.toml"}: sceneMark,
		{Scene: "templates/goblin.toml"}: templateMark, {Table: "cards"}: dataMark,
	} {
		assert.Equal(t, want, m.markOf(at), "%v", at)
	}
}

func TestScenesUnderNames(t *testing.T) {
	p := contents{
		scenes:    []string{"boss 10.toml", "boss 2.toml", "global.toml", "main.toml", "one.toml", "two.toml"},
		templates: []string{"templates/goblin.toml", "templates/ogre.toml"}, start: "main.toml", global: "global.toml",
		names: session.Names{
			Scenes:    map[string]string{"boss 10": "main", "boss 2": "main", "one": "two", "two": "one", "gone": "main"},
			Templates: map[string]string{"goblin": "Small", "Small": "Enemies", "ogre": "Enemies"},
		},
	}
	parents := map[string]string{}
	for _, n := range projectNodes(p, "") {
		parents[n.ID] = n.Parent
	}
	assert.Equal(t, "scene:main.toml", parents["scene:boss 2.toml"])
	assert.Equal(t, "scene:", parents["scene:one.toml"], "two that are under each other are under nothing")
	assert.Equal(t, "group:template:Small", parents["template:templates/goblin.toml"])
	assert.Equal(t, "group:template:Enemies", parents["group:template:Small"])
	assert.Equal(t, []string{"Enemies", "Small"}, p.above("templates/goblin.toml"))
	assert.Empty(t, p.above("one.toml"))
	assert.Equal(t, []string{"Templates", "  Enemies", "  goblin", "  Small"}, linesOf(p, "gob"))
}

func TestCompareNames(t *testing.T) {
	names := []string{"level 10", "Boss", "level 2", "level 1b", "cave", "level 01", "level"}
	slices.SortFunc(names, compareNames)
	assert.Equal(t, []string{"Boss", "cave", "level", "level 01", "level 1b", "level 2", "level 10"}, names)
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

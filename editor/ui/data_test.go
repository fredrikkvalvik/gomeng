package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func openTowers(e *editortest.Editor) {
	e.Click("Show the project")
	e.Click("towers")
}

func TestChangeACell(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openTowers(e)
		e.Fill(editortest.Cell("archer", "Cost"), "60")
		assert.Equal(t, 60, e.Game.Entry("towers", "archer", "Cost"))

		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/towers.toml"), "cost = 60")
	})
}

func TestACellThatDoesNotFit(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openTowers(e)
		e.Fill(editortest.Cell("archer", "Range"), "far")
		assert.True(t, e.Sees("Range must be a number"))
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/towers.toml"), "range = 2.5")

		e.Press("escape")
		assert.Equal(t, "2.5", e.Value(editortest.Cell("archer", "Range")))
	})
}

func TestChooseInACell(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openTowers(e)
		e.DoubleClick(editortest.Cell("archer", "Next"))
		e.Click("wall")
		assert.Equal(t, "wall", e.Game.Entry("towers", "archer", "Next"))
	})
}

func TestSortATable(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openTowers(e)
		e.Click(editortest.In("towers", "Range"))
		assert.Equal(t, []string{"wall", "archer", "cannon"}, e.Column("Key"), "cannon has no range, and 3 is what it starts with")
	})
}

func TestFollowAReference(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openTowers(e)
		e.Click("Go to Next")
		assert.Equal(t, "120", e.Value(editortest.In("Inspector", "Cost")))
		e.Click("Back")
		assert.Equal(t, "50", e.Value(editortest.In("Inspector", "Cost")))
	})
}

func TestRenameAnEntryThatIsUsed(t *testing.T) {
	code := "package scripts\n\nconst first = \"cannon\"\n"
	editortest.Run(t, yard.With("scripts/hero.go", code), func(t *testing.T, e *editortest.Editor) {
		openTowers(e)
		e.Fill(editortest.Cell("cannon", "Key"), "mortar")
		require.True(t, e.Sees("towers archer, Next"))
		assert.True(t, e.Sees("scripts/hero.go:3"))
		assert.Equal(t, []string{"archer", "cannon", "wall"}, e.Game.Entries("towers"))

		e.Click("Rename")
		assert.Equal(t, []string{"archer", "mortar", "wall"}, e.Game.Entries("towers"))
		assert.Equal(t, "mortar", e.Game.Entry("towers", "archer", "Next"))

		e.Fill(editortest.Cell("wall", "Key"), "fence")
		assert.Equal(t, []string{"archer", "mortar", "fence"}, e.Game.Entries("towers"), "nothing uses that one, so there is nothing to ask")
	})
}

func TestChangeABlock(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openTowers(e)
		e.Choose("Add Hit", "burn")
		e.Fill("Seconds", "5")
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/towers.toml"), `hit = { kind = "burn", seconds = 5.0 }`)

		e.Choose("Change Hit", "push")
		assert.True(t, e.Sees("Far"))
		assert.False(t, e.Sees("Seconds"))
		e.Click("Remove push")
		assert.False(t, e.Sees("Far"))
	})
}

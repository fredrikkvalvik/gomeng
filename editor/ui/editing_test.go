package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestAFieldInTheInspector(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Square")
		e.Fill("Speed", "3")
		assert.Equal(t, 3.0, e.Game.Field("Square", "Speed"))

		e.Press("cmd+z")
		assert.Equal(t, 2.0, e.Game.Field("Square", "Speed"))
		assert.Equal(t, "2", e.Value("Speed"))
	})
}

func TestADragInTheScene(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Drag(editortest.At(100, 100), editortest.At(140, 130))
		assert.InDelta(t, 140, e.Game.Transform("Square").Position.X, 1)
		assert.InDelta(t, 130, e.Game.Transform("Square").Position.Y, 1)
		assert.Equal(t, api.Vec2{X: 300, Y: 200}, e.Game.Transform("Other").Position)

		e.Press("cmd+z")
		assert.Equal(t, api.Vec2{X: 100, Y: 100}, e.Game.Transform("Square").Position)
	})
}

func TestACellOfATable(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Show the project")
		e.DoubleClick("towers")
		e.Fill(editortest.Cell("archer", "Cost"), "60")
		assert.Equal(t, 60, e.Game.Entry("towers", "archer", "Cost"))

		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/towers.toml"), "cost = 60")
	})
}

func TestANewScene(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Show the project")
		e.Choose("New", "New Scene")
		e.Type("cave")
		e.Press("enter")
		assert.Empty(t, e.Game.Entities())
		assert.NotEmpty(t, e.Read("scenes/cave.toml"))
	})
}

func TestABuildThatFails(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Game.Rebuild("scripts/walker.go:7: undefined: speed")
		assert.True(t, e.Sees("undefined: speed"))

		e.Game.Rebuild("")
		assert.Equal(t, 2, e.Game.Runs())
		assert.False(t, e.Sees("undefined: speed"))
	})
}

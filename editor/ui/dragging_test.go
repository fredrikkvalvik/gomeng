package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestDragAnEntity(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Drag(editortest.At(100, 100), editortest.At(140, 130))
		assert.InDelta(t, 140, e.Game.Transform("Square").Position.X, 1)
		assert.InDelta(t, 130, e.Game.Transform("Square").Position.Y, 1)
		assert.Equal(t, api.Vec2{X: 300, Y: 200}, e.Game.Transform("Other").Position)

		e.Press("cmd+z")
		assert.Equal(t, api.Vec2{X: 100, Y: 100}, e.Game.Transform("Square").Position, "the whole drag is one edit")
	})
}

func TestEscapeWhileDragging(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		drag := e.Hold(editortest.At(100, 100)).To(editortest.At(200, 100))
		assert.InDelta(t, 200, e.Game.Transform("Square").Position.X, 1, "it follows the pointer")
		e.Press("escape")
		drag.To(editortest.At(250, 100)).Release()
		assert.Equal(t, api.Vec2{X: 100, Y: 100}, e.Game.Transform("Square").Position)
	})
}

func TestWhilePlayingOnlySelecting(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Play")
		assert.True(t, e.Game.Playing())
		e.Drag(editortest.At(100, 100), editortest.At(140, 130))
		assert.Equal(t, "Square", e.Value("Name"), "it is selected")
		e.Press("right")
		assert.Equal(t, api.Vec2{X: 100, Y: 100}, e.Game.Transform("Square").Position)

		e.Click("Pause")
		assert.False(t, e.Game.Playing())
	})
}

func TestDragAGizmo(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Square")
		e.Drag(editortest.At(160, 100), editortest.At(200, 100))
		assert.InDelta(t, 100, e.Game.Field("Square", "Sight"), 1)
		assert.Equal(t, api.Vec2{X: 100, Y: 100}, e.Game.Transform("Square").Position)
	})
}

func TestPaintAMap(t *testing.T) {
	editortest.Run(t, painted, func(t *testing.T, e *editortest.Editor) {
		e.Click("Map")
		e.Click(editortest.Point("Tiles", 200, 60))
		assert.True(t, e.Sees("Painting tile 2"))
		e.Drag(editortest.At(16, 48), editortest.At(112, 48))
		assert.Equal(t, [][]int{{1, 1, 1, 1}, {2, 2, 2, 2}, {1, 1, 1, 1}}, e.Game.Field("Map", "Rows"))

		e.Press("cmd+z")
		assert.Equal(t, [][]int{{1, 1, 1, 1}, {1, 1, 1, 1}, {1, 1, 1, 1}}, e.Game.Field("Map", "Rows"), "the whole stroke is one edit")
	})
}

func TestDropAnImageInTheScene(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		card := e.Hold("box.png").To("rocks")
		e.Write("data/towers.toml", "format = 1\n") // what is new must not end the drag
		card.To(editortest.At(400, 300)).Release()
		assert.Contains(t, e.Game.Entities(), "box")
		assert.InDelta(t, 400, e.Game.Transform("box").Position.X, 1)
		assert.Equal(t, "assets/box.png", e.Game.Field("box", "Image"))
	})
}

func TestMoveAnEntityInTheList(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Drag("Square", "Other")
		assert.Equal(t, "Other", e.Game.Parent("Square"))

		e.Press("cmd+z")
		assert.Empty(t, e.Game.Parent("Square"))
		e.Drag("Other", editortest.Before("Square"))
		assert.Equal(t, []string{"Other", "Child", "Square"}, e.Game.Entities())
	})
}

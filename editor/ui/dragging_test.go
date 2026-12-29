package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestDragAnEntity(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.DragTo(api.Vec2{X: 140, Y: 130})
			assert.InDelta(t, 140, square.Place().X, 1)
			assert.InDelta(t, 130, square.Place().Y, 1)

			e.Press("cmd+z")
			assert.Equal(t, api.Vec2{X: 100, Y: 100}, square.Place(), "the whole drag is one edit")
		})
	})
}

func TestEscapeWhileDragging(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Hold(func(drag *editortest.Drag) {
				drag.To(editortest.At(200, 100))
				assert.InDelta(t, 200, square.Place().X, 1, "it follows the pointer")
				e.Press("escape")
				drag.To(editortest.At(250, 100))
			})
			assert.Equal(t, api.Vec2{X: 100, Y: 100}, square.Place())
		})
	})
}

func TestWhilePlayingOnlySelecting(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Play")
		assert.True(t, e.Game.Playing())
		e.Entity("Square", func(square *editortest.Entity) {
			square.DragTo(api.Vec2{X: 140, Y: 130})
			assert.True(t, square.IsSelected())
			e.Press("right")
			assert.Equal(t, api.Vec2{X: 100, Y: 100}, square.Place())
		})
		e.Click("Pause")
		assert.False(t, e.Game.Playing())
	})
}

func TestDragAGizmo(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Sight", func(sight *editortest.Field) {
				e.Drag(editortest.At(160, 100), editortest.At(200, 100))
				assert.InDelta(t, 100, sight.InGame(), 1)
			})
			assert.Equal(t, api.Vec2{X: 100, Y: 100}, square.Place())
		})
	})
}

func TestPaintAMap(t *testing.T) {
	editortest.Run(t, painted, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Map", func(ground *editortest.Entity) {
			ground.Field("Rows", func(rows *editortest.Field) {
				e.Click(editortest.Point("Tiles", 200, 60))
				assert.True(t, e.Sees("Painting tile 2"))
				e.Drag(editortest.At(16, 48), editortest.At(112, 48))
				assert.Equal(t, [][]int{{1, 1, 1, 1}, {2, 2, 2, 2}, {1, 1, 1, 1}}, rows.InGame())

				e.Press("cmd+z")
				assert.Equal(t, [][]int{{1, 1, 1, 1}, {1, 1, 1, 1}, {1, 1, 1, 1}}, rows.InGame(), "the whole stroke is one edit")
			})
		})
	})
}

func TestDropAnImageInTheScene(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Panel("Files", func(files *editortest.Scope) {
			files.Hold("box.png", func(card *editortest.Drag) {
				card.To("rocks")
				e.Write("data/towers.toml", "format = 1\n") // what is new must not end the drag
				card.To(editortest.At(400, 300))
			})
		})
		e.Entity("box", func(box *editortest.Entity) {
			assert.InDelta(t, 400, box.Place().X, 1)
			box.Field("Image", func(image *editortest.Field) {
				assert.Equal(t, "assets/box.png", image.InGame())
			})
		})
	})
}

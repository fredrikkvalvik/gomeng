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
			square.Handles("Walker")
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

// The user can be faster than the game answers what is under the pointer.
func TestDragBeforeTheGameAnswers(t *testing.T) {
	editortest.Run(t, turned, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			is := func(x, y float64) {
				t.Helper()
				assert.Equal(t, api.Vec2{X: x, Y: y}, square.Transform().Position)
			}
			e.Hold(editortest.At(100, 50), func(drag *editortest.Drag) {
				drag.To(editortest.At(130, 70))
				is(70, -130)
				drag.To(editortest.At(110, 50))
				is(50, -110)
			})
			is(50, -110)
			e.Press("cmd+z")
			is(50, -100)

			e.Game.Silent(func() { e.Drag(editortest.At(100, 50), editortest.At(120, 50)) })
			is(50, -120)
			e.Press("cmd+z")
			is(50, -100)

			e.Hold(editortest.At(100, 50), func(drag *editortest.Drag) {
				drag.To(editortest.At(130, 50))
				drag.To(editortest.At(100, 50))
			})
			is(50, -100)
			e.Close()
			assert.True(t, e.Outside.Quit, "back where it was is no edit")
		})
	})
}

func TestDragWhatSomethingElsePlaces(t *testing.T) {
	editortest.Run(t, stacked, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			before := square.Place()
			square.Hold(func(drag *editortest.Drag) {
				drag.To(editortest.At(250, 200))
				assert.Equal(t, before, square.Place(), "it stays")
				assert.False(t, e.Sees("the Stack of"))
			})
			assert.Equal(t, before, square.Place())
			assert.True(t, e.Sees("the Stack of"), "it says why")
		})
	})
}

func TestThe3DWorldOnTheGamesScreen(t *testing.T) {
	editortest.Run(t, filmed, func(t *testing.T, e *editortest.Editor) {
		e.Click("The game's screen, as the player sees it")
		e.Entity("Ball", func(ball *editortest.Entity) {
			on := editortest.InWorld(1.5, 0.5, 1)
			e.Drag(on, editortest.Beside(on, 60, 0))
			assert.True(t, ball.IsSelected())
			assert.Equal(t, api.Vec3{X: 2, Z: 1}, ball.Place3D(), "only its handles move it")
			ball.Handle("along X", by(1, 0))
			assert.Equal(t, api.Vec3{X: 3, Z: 1}, ball.Place3D())
		})
	})
}

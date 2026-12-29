package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// These tests are about clicking and looking around in the scene.

func TestClickInTheScene(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			e.Hold(editortest.At(100, 100), func(drag *editortest.Drag) {
				drag.To(editortest.At(101, 100)) // a hand is never quite still
			})
			assert.True(t, square.IsSelected())
			assert.Equal(t, api.Vec2{X: 100, Y: 100}, square.Place())
			e.Click(editortest.At(200, 300))
			assert.False(t, square.IsSelected())
		})
	})
}

func TestArrowKeysMoveAnEntity(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			e.Click(editortest.At(100, 100))
			e.Press("right")
			e.Press("shift+down")
			assert.Equal(t, api.Vec2{X: 101, Y: 110}, square.Place())
		})
		e.Press("delete")
		assert.NotContains(t, e.Game.Entities(), "Square")
	})
}

func TestDragWhatHasNoPicture(t *testing.T) {
	editortest.Run(t, yard.With("scenes/main.toml", yard["scenes/boss.toml"]+"position = [200.0, 100.0]\n"), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Boss", func(boss *editortest.Entity) {
			e.Drag(editortest.At(200, 100), editortest.At(230, 100))
			assert.Equal(t, api.Vec2{X: 200, Y: 100}, boss.Place(), "it has a marker once it is selected")
			boss.Select()
			e.Drag(editortest.At(200, 100), editortest.At(230, 100))
			assert.InDelta(t, 230, boss.Place().X, 1)
		})
	})
}

func TestLookAtTheScene(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		fits := e.Game.Look()
		scene := editortest.At(300, 200)
		e.Pinch(scene, 2)
		near := e.Game.Look()
		assert.InDelta(t, 2*fits.Scale, near.Scale, 1e-9)
		e.Scroll(scene, -100)
		assert.Greater(t, e.Game.Look().Scale, near.Scale, "a wheel zooms")
		near = e.Game.Look()
		e.Swipe(scene, 20, -10)
		moved := e.Game.Look()
		assert.InDelta(t, near.Scale, moved.Scale, 1e-9)
		assert.Greater(t, moved.Middle.X, near.Middle.X)
		assert.Less(t, moved.Middle.Y, near.Middle.Y)

		e.Entity("Square", func(square *editortest.Entity) {
			e.Click("Fit in the window")
			assert.Equal(t, fits, e.Game.Look())
			square.Select()
			list := e.Focus()
			e.Press("f")
			assert.Equal(t, list, e.Focus(), "the list has it again")
			assert.InDelta(t, 100, e.Game.Look().Middle.X, 1e-6)
			assert.InDelta(t, 100, e.Game.Look().Middle.Y, 1e-6)
			e.Press("shift+f")
			assert.InDelta(t, 320, e.Game.Look().Middle.X, 1, "the middle of the screen")
			assert.Less(t, e.Game.Look().Scale, 4*fits.Scale)

			// With Space, a drag is for the view.
			e.Click(editortest.At(100, 100))
			before := e.Game.Look()
			e.Holding("space", func() { e.Drag(editortest.At(100, 100), editortest.At(160, 100)) })
			assert.Less(t, e.Game.Look().Middle.X, before.Middle.X)
			assert.Equal(t, api.Vec2{X: 100, Y: 100}, square.Place())
			e.Drag(editortest.At(100, 100), editortest.At(160, 100))
			assert.InDelta(t, 160, square.Place().X, 1, "it is for the scene again")
		})
	})
}

func TestZoomWithTheKeysAndButtons(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		fits := e.Game.Look()
		e.Click(editortest.At(200, 300))
		e.Press("=")
		assert.Greater(t, e.Game.Look().Scale, fits.Scale)
		e.Click("Zoom out (pinch, wheel or −)")
		assert.InDelta(t, fits.Scale, e.Game.Look().Scale, 1e-9)
		e.Click("Zoom in (pinch, wheel or +)")
		e.Press("cmd+0")
		assert.Equal(t, fits, e.Game.Look())
	})
}

func TestEverySceneHasItsView(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		fits := e.Game.Look()
		e.Pinch(editortest.At(300, 200), 2)
		near := e.Game.Look()
		e.Click("Show the project")
		e.Click("boss")
		assert.Equal(t, fits, e.Game.Look())
		e.Click("Back")
		assert.Equal(t, near, e.Game.Look())
		e.Game.Rebuild("")
		assert.Equal(t, near, e.Game.Look(), "the game has started over")
	})
}

func TestLookAroundIn3D(t *testing.T) {
	editortest.Run(t, valley, func(t *testing.T, e *editortest.Editor) {
		home := *e.Game.Eye()
		ground := editortest.InWorld(0, 0, 0)
		e.Entity("Ball", func(ball *editortest.Entity) {
			e.Drag(ground, editortest.InWorld(-1, 0, 0))
			assert.False(t, ball.IsSelected())
			assert.NotEqual(t, home.Turn, e.Game.Eye().Turn)
			assert.InDelta(t, home.Distance, e.Game.Eye().Distance, 1e-9)

			before := *e.Game.Eye()
			e.Pinch(ground, 2)
			assert.InDelta(t, before.Distance/2, e.Game.Eye().Distance, 1e-9)
			e.Scroll(ground, 100)
			assert.Greater(t, e.Game.Eye().Distance, before.Distance/2, "a wheel zooms")
			before = *e.Game.Eye()
			e.Swipe(ground, 20, 0)
			assert.NotEqual(t, before.Middle, e.Game.Eye().Middle)
			assert.InDelta(t, before.Distance, e.Game.Eye().Distance, 1e-9)

			for range 20 {
				e.Drag(editortest.At(300, 100), editortest.At(300, 300))
			}
			assert.LessOrEqual(t, e.Game.Eye().Tilt, 90.0, "it does not go over the top")

			ball.Select()
			e.Press("f")
			assert.InDelta(t, 0, e.Game.Eye().Middle.Sub(ball.Place3D()).Length(), 1e-6)
			near := *e.Game.Eye()
			e.Click(editortest.InWorld(2, 0, 1)) // the keys are for what has the focus
			for _, key := range []string{"e", "q", "shift+left", "shift+up", "="} {
				before := *e.Game.Eye()
				e.Press(key)
				assert.NotEqual(t, before, *e.Game.Eye(), key)
			}
			e.Click("Show everything (Shift+F). F shows what is selected")
			assert.InDelta(t, 0, e.Game.Eye().Middle.Sub(ball.Place3D()).Length(), 1e-6)
			assert.Greater(t, e.Game.Eye().Distance, near.Distance/2)
			e.Click("Go back to the start (⌘0)")
			assert.Equal(t, home, *e.Game.Eye())
			assert.Equal(t, api.Vec3{X: 2, Z: 1}, ball.Place3D(), "looking changes nothing")
		})
	})
}

func TestThePlayersViewOf3D(t *testing.T) {
	editortest.Run(t, valley.With("scenes/other.toml", valley["scenes/main.toml"]), func(t *testing.T, e *editortest.Editor) {
		e.Pinch(editortest.InWorld(0, 0, 0), 2)
		near := *e.Game.Eye()
		e.Click("Play")
		assert.Nil(t, e.Game.Eye(), "the player sees it through the game's camera")
		e.Click("Stop")
		require.NotNil(t, e.Game.Eye())
		e.Click("The game's screen, as the player sees it")
		assert.Nil(t, e.Game.Eye())
		e.Click("Look around in the 3D world")
		assert.Equal(t, near, *e.Game.Eye())
		e.Click("Show the project")
		e.Click("other")
		assert.NotEqual(t, near, *e.Game.Eye())
		e.Click("Back")
		assert.Equal(t, near, *e.Game.Eye())
	})
}

func TestPaintAndErase(t *testing.T) {
	editortest.Run(t, painted, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Map", func(ground *editortest.Entity) {
			ground.Field("Rows", func(rows *editortest.Field) {
				first := func() []int { return rows.InGame().([][]int)[0] }
				e.Click(editortest.Point("Tiles", 200, 60))
				e.Hold(editortest.At(16, 16), func(stroke *editortest.Drag) {
					stroke.To(editortest.At(80, 16))
					stroke.To(editortest.At(80, 300)) // there is no map
					assert.Equal(t, []int{2, 2, 2, 1}, first())
					e.Press("escape")
				})
				assert.Equal(t, []int{1, 1, 1, 1}, first(), "it is put back")
				assert.True(t, e.Sees("Painting tile 2"))
				e.Press("escape")
				assert.False(t, e.Sees("Painting tile 2"))

				e.Click("Erase")
				e.Click(editortest.At(48, 16))
				assert.Equal(t, []int{1, 0, 1, 1}, first())
				e.Click("Play")
				e.Click(editortest.At(16, 16))
				assert.Equal(t, []int{1, 0, 1, 1}, first())
				assert.True(t, e.Sees("pause the game"))
				e.Click("Pause")
				e.Press("cmd+n")
				assert.False(t, e.Sees("Erasing"), "another entity is selected")
			})
		})
	})
}

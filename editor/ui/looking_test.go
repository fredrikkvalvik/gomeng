package ui_test

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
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

func TestArrowKeysAreUndoneTogether(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			start := api.Vec2{X: 100, Y: 100}
			e.Click(editortest.At(100, 100))
			for range 3 {
				e.Press("right")
			}
			e.Press("down")
			e.Wait(2 * time.Second)
			e.Press("right")
			assert.Equal(t, api.Vec2{X: 104, Y: 101}, square.Place())
			e.Press("cmd+z")
			assert.Equal(t, api.Vec2{X: 103, Y: 101}, square.Place(), "it came later")
			e.Press("cmd+z")
			assert.Equal(t, start, square.Place())
			e.Press("cmd+shift+z")
			assert.Equal(t, api.Vec2{X: 103, Y: 101}, square.Place())

			square.Field("Speed", func(speed *editortest.Field) {
				was := speed.InGame()
				speed.Click()
				e.Press("up")
				e.Press("up")
				e.Press("escape")
				e.Press("cmd+z")
				assert.Equal(t, was, speed.InGame())
				assert.Equal(t, api.Vec2{X: 103, Y: 101}, square.Place(), "another field is a step of its own")
			})
		})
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
		scene := editortest.At(300, 200)
		e.Scroll(scene, -100)
		near := e.Game.Look()
		e.Swipe(scene, 20, -10)
		assert.Equal(t, near.Scale, e.Game.Look().Scale)
		isAt(t, e, near.Middle.X+20/near.Scale, near.Middle.Y-10/near.Scale)

		e.Entity("Square", func(square *editortest.Entity) {
			// With Space, a drag is for the view.
			e.Click(editortest.At(200, 200))
			before, on := e.Game.Look(), editortest.At(100, 100)
			e.Holding("space", func() { e.Drag(on, editortest.Beside(on, 20, 8)) })
			isAt(t, e, before.Middle.X-20/before.Scale, before.Middle.Y-8/before.Scale)
			assert.Equal(t, api.Vec2{X: 100, Y: 100}, square.Place())
			assert.False(t, square.IsSelected())
			e.Drag(editortest.At(100, 100), editortest.At(160, 100))
			assert.InDelta(t, 160, square.Place().X, 1, "it is for the scene again")
		})
	})
}

// isAt checks which place is in the middle of what the editor shows.
func isAt(t *testing.T, e *editortest.Editor, x, y float64) {
	t.Helper()
	assert.InDelta(t, x, e.Game.Look().Middle.X, 1e-9)
	assert.InDelta(t, y, e.Game.Look().Middle.Y, 1e-9)
}

func TestZoomAroundThePointer(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		fits, scene := e.Game.Look(), editortest.At(100, 300)
		// How far the middle is from the place under the pointer, in points, stays the same, but for a point.
		stays := func(what string) {
			t.Helper()
			now := e.Game.Look()
			assert.InDelta(t, (fits.Middle.X-100)*fits.Scale, (now.Middle.X-100)*now.Scale, 1, what)
			assert.InDelta(t, (fits.Middle.Y-300)*fits.Scale, (now.Middle.Y-300)*now.Scale, 1, what)
		}
		e.Pinch(scene, 2)
		assert.InDelta(t, 2*fits.Scale, e.Game.Look().Scale, 1e-9)
		stays("pinch")
		for name, held := range map[string][]string{"wheel": nil, "with Command": {"cmd"}} {
			before := e.Game.Look().Scale
			e.Scroll(scene, -20, held...)
			assert.Greater(t, e.Game.Look().Scale, before, name)
			stays(name)
		}
		for range 10 {
			e.Pinch(scene, 2)
		}
		assert.Equal(t, 64.0, e.Game.Look().Scale)
		stays("as close as it goes")
		for range 14 {
			e.Pinch(scene, 0.5)
		}
		assert.Equal(t, 0.05, e.Game.Look().Scale)
		assert.Equal(t, "5%", e.Value("Fit in the window"))
		e.Click("Fit in the window")
		assert.Equal(t, fits, e.Game.Look())
	})
}

func TestKeysAndButtonsOfTheView(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		fits := e.Game.Look()
		e.Click(editortest.At(200, 300))
		e.Press("=")
		assert.InDelta(t, fits.Scale/0.8, e.Game.Look().Scale, 1e-9)
		e.Click("Zoom out (pinch, wheel or −)")
		assert.InDelta(t, fits.Scale, e.Game.Look().Scale, 1e-9)
		e.Click("Zoom in (pinch, wheel or +)")
		e.Press("cmd+0")
		assert.Equal(t, fits, e.Game.Look())

		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		list := e.Focus()
		e.Press("f")
		assert.Equal(t, list, e.Focus(), "the list has it again")
		isAt(t, e, 100, 100)
		size := e.Game.PictureSize()
		assert.InDelta(t, 0.85*float64(min(size.X, size.Y))/32, e.Game.Look().Scale, 1e-9, "it fills most of the view")
		e.Press("shift+f")
		isAt(t, e, 320, 240)
		assert.InDelta(t, 0.85*min(float64(size.X)/640, float64(size.Y)/480), e.Game.Look().Scale, 1e-9, "the whole screen")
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

func TestTurnTheViewIn3D(t *testing.T) {
	editortest.Run(t, valley, func(t *testing.T, e *editortest.Editor) {
		home := scene.Eye{Middle: api.Vec3{Y: 1}, Turn: 30, Tilt: 25, Distance: 14}
		assert.Equal(t, home, *e.Game.Eye())
		ground := editortest.InWorld(-2, 0, 0)
		turn := func(right, down float64) { e.Drag(ground, editortest.Beside(ground, right, down)) }
		e.Entity("Ball", func(ball *editortest.Entity) {
			turn(50, 20)
			assert.InDelta(t, 30-0.4*50, e.Game.Eye().Turn, 1e-9)
			assert.InDelta(t, 25+0.4*20, e.Game.Eye().Tilt, 1e-9)
			assert.Equal(t, home.Middle, e.Game.Eye().Middle)
			assert.Equal(t, home.Distance, e.Game.Eye().Distance)
			assert.False(t, ball.IsSelected())
			for range 3 {
				turn(0, 100)
			}
			assert.Equal(t, 89.0, e.Game.Eye().Tilt, "it does not go over the top")
			e.Click("Go back to the start (⌘0)")
			assert.Equal(t, home, *e.Game.Eye())
		})
	})
}

func TestMoveTheViewIn3D(t *testing.T) {
	editortest.Run(t, valley, func(t *testing.T, e *editortest.Editor) {
		ground := editortest.InWorld(-2, 0, 0)
		e.Pinch(ground, 2)
		assert.InDelta(t, 7, e.Game.Eye().Distance, 1e-9)
		e.Scroll(ground, -100)
		assert.Less(t, e.Game.Eye().Distance, 7.0, "a wheel zooms")
		moved := func(what string, long float64, move func()) api.Vec3 {
			t.Helper()
			before := *e.Game.Eye()
			move()
			by := e.Game.Eye().Middle.Sub(before.Middle)
			assert.InDelta(t, long*before.Distance, by.Length(), 1e-9, what)
			assert.Equal(t, before.Distance, e.Game.Eye().Distance, what)
			return by.Mul(1 / by.Length())
		}
		// Turned by 30 degrees, right is a bit to the back, and ahead a bit to the left.
		sin, cos := math.Sincos(math.Pi / 6)
		right, ahead := api.Vec3{X: cos, Z: -sin}, api.Vec3{X: -sin, Z: -cos}
		is := func(want, got api.Vec3) { t.Helper(); assert.InDelta(t, 0, want.Sub(got).Length(), 1e-9) }
		is(right, moved("swipe", 20/float64(e.Game.PictureSize().Y), func() { e.Swipe(ground, 20, 0) }))
		e.Click(ground) // the keys are for what has the focus
		is(right, moved("right", 0.05, func() { e.Press("right") }))
		is(right.Mul(-1), moved("shift+left", 0.2, func() { e.Press("shift+left") }))
		is(ahead, moved("up", 0.05, func() { e.Press("up") }))
		is(ahead.Mul(-1), moved("down", 0.05, func() { e.Press("down") }))
		is(api.Vec3{Y: 1}, moved("e", 0.05, func() { e.Press("e") }))
		is(api.Vec3{Y: -1}, moved("q", 0.05, func() { e.Press("q") }))

		before := e.Game.Eye().Distance
		e.Press("=")
		assert.InDelta(t, 0.8*before, e.Game.Eye().Distance, 1e-9)
		e.Entity("Ball", func(ball *editortest.Entity) {
			ball.Select()
			e.Press("f")
			assert.Equal(t, ball.Place3D(), e.Game.Eye().Middle)
			assert.InDelta(t, 2.8, e.Game.Eye().Distance, 1e-9, "just more than a ball of a metre")
			e.Click("Show everything (Shift+F). F shows what is selected")
			assert.Equal(t, ball.Place3D(), e.Game.Eye().Middle)
			assert.InDelta(t, 2.8*math.Sqrt(3), e.Game.Eye().Distance, 1e-9, "the box around it")
			assert.Equal(t, api.Vec3{X: 2, Z: 1}, ball.Place3D(), "looking changes nothing")
		})
	})
}

func TestZoomingIn3DNeverStops(t *testing.T) {
	editortest.Run(t, valley, func(t *testing.T, e *editortest.Editor) {
		way := e.Game.Eye().Place().Axis(2).Unit().Mul(-1)
		for range 30 {
			before := e.Game.Eye().Place().Origin()
			e.Click("Zoom in (pinch, wheel or +)")
			assert.Greater(t, e.Game.Eye().Place().Origin().Sub(before).Dot(way), 0.1)
		}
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

// A window does not hear that Space is up while another program has the focus.
func TestSpaceEndsWithTheFocus(t *testing.T) {
	inWorkbench(t, blazing, "effects", "torch", func(t *testing.T, e *editortest.Editor, _ *editortest.Entry) {
		e.Game.HasInPreviews(api.PreviewHandle{Name: "Tip", Is3D: true, Place: api.Vec3{Y: 2}})
		from, to := editortest.Point("Preview picture", 60, 200), editortest.Point("Preview picture", 120, 200)
		e.PointAt(from)
		e.Holding("space", func() {
			was := *e.Game.Preview().Eye
			e.Drag(from, to)
			moved := *e.Game.Preview().Eye
			assert.NotEqual(t, was.Middle, moved.Middle)
			e.Elsewhere(func() {})
			e.Drag(from, to)
			turned := *e.Game.Preview().Eye
			assert.Equal(t, moved.Middle, turned.Middle)
			assert.NotEqual(t, moved.Turn, turned.Turn)
		})
	})
}

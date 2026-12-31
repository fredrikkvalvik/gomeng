package ui_test

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

func TestHandlesOfATool(t *testing.T) {
	editortest.Run(t, planted, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Trail", func(trail *editortest.Entity) {
			way := func() (now []script.Vec2) {
				trail.Field("Way", func(way *editortest.Field) { require.NoError(t, value.Into(way.InGame().(api.Value), &now)) })
				return now
			}
			start := way()
			trail.Tool("Walk", func(walk *editortest.Tool) {
				walk.Drag(walk.Handle("Place 2"), walk.At(80, 40, 0))
				assert.Equal(t, []script.Vec2{{}, {X: 80, Y: 40}}, way())
				e.Press("cmd+z")
				assert.Equal(t, start, way(), "a drag is one step")

				walk.Hold(walk.Handle("Place 2"), func(d *editortest.Drag) {
					d.To(walk.At(80, 40, 0))
					assert.NotEqual(t, start, way(), "the game shows it at once")
					e.Press("escape")
					assert.Equal(t, start, way())
				})

				walk.DoubleClick(walk.At(25, 0, 0))
				assert.Equal(t, []script.Vec2{{}, {X: 50}, {X: 25}}, way())
				e.Press("backspace")
				assert.Equal(t, start, way(), "the new place was selected")
				assert.True(t, trail.IsSelected(), "it deleted the entity")
			})
		})
	})
}

func TestPaintWithATool(t *testing.T) {
	editortest.Run(t, planted, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Trail", func(trail *editortest.Entity) {
			trail.Tool("Plant", func(plant *editortest.Tool) {
				before := len(e.Game.Entities())
				plant.Drag(plant.At(0, 20, 0), plant.At(100, 20, 0))
				painted := len(e.Game.Entities()) - before
				assert.InDelta(t, 9, painted, 2, "they are about 10 apart")
				e.Press("cmd+z")
				assert.Len(t, e.Game.Entities(), before, "a stroke is one step")

				plant.Hold(plant.At(0, 20, 0), func(d *editortest.Drag) {
					d.To(plant.At(100, 20, 0))
					e.Press("escape")
				})
				assert.Len(t, e.Game.Entities(), before)
				e.Press("escape")
				plant.Drag(plant.At(0, 20, 0), plant.At(100, 20, 0))
				assert.Len(t, e.Game.Entities(), before, "the second time closes the tool")
			})
		})
	})
}

func TestPaintInThe3DWorld(t *testing.T) {
	editortest.Run(t, grown, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Trail", func(trail *editortest.Entity) {
			trail.Tool("Plant", func(plant *editortest.Tool) {
				plant.Click(plant.At(1, 0, 1))
			})
		})
		e.Entity("Rock", func(rock *editortest.Entity) {
			at := rock.Place3D()
			require.InDelta(t, 3, at.X, 0.02)
			assert.InDelta(t, 1, at.Z, 0.02)
		})
	})
}

func TestAHandleInAPreview(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Tool("Aim", func(aim *editortest.Tool) {
					aim.Drag(aim.Handle("Reach"), aim.At(4, 1, 0))
					assert.Equal(t, 4.0, archer.InGame("Range"))
					e.Press("cmd+z")
					assert.Equal(t, 2.5, archer.InGame("Range"))
				})
			})
		})
	})
}

// onPath opens the tool for the path of a shot, which goes 8 units to the right in its preview.
func onPath(t *testing.T, shot string, in3D bool, test func(*editortest.Editor, *editortest.Tool, func() Path)) {
	editortest.Run(t, armed, func(t *testing.T, e *editortest.Editor) {
		e.Game.HasInPreviews(
			api.PreviewHandle{Name: "From", Place: api.Vec3{X: -4}, Is3D: in3D},
			api.PreviewHandle{Name: "To", Place: api.Vec3{X: 4}, Is3D: in3D},
		)
		e.Table("shots", func(shots *editortest.Table) {
			shots.Entry(shot, func(shot *editortest.Entry) {
				shot.Tool("Draw", func(draw *editortest.Tool) {
					test(e, draw, func() (path Path) {
						if v, ok := shot.InGame("Path").(api.Value); ok {
							require.NoError(t, value.Into(v, &path))
						}
						return path
					})
				})
			})
		})
	})
}

func TestAToolForTheTypeOfAField(t *testing.T) {
	onPath(t, "stone", false, func(e *editortest.Editor, draw *editortest.Tool, path func() Path) {
		draw.Drag(draw.Handle("Bend 1"), draw.At(-2, 3, 0))
		assert.Equal(t, []Bend{{Along: 0.25, Off: 0.375}}, path().Bends)
		e.Press("cmd+z")
		assert.Equal(t, []Bend{{Along: 0.5, Off: 0.25}}, path().Bends, "a drag is one step")

		draw.Hold(draw.Handle("Bend 1"), func(d *editortest.Drag) {
			d.To(draw.At(-2, 1, 0))
			assert.NotNil(t, e.Game.Preview().Try, "the preview already shows it")
			assert.Equal(t, 0.5, path().Bends[0].Along)
			e.Press("escape")
		})
		assert.Equal(t, 0.5, path().Bends[0].Along)
		assert.Nil(t, e.Game.Preview().Try)

		draw.Click("Sharp")
		assert.True(t, path().Bends[0].Sharp, "it was pressed last")
		draw.Fill("Speed", "7.5")
		assert.Equal(t, 7.5, path().Speed)
		assert.Len(t, path().Bends, 1)
	})
}

func TestAMenuOfATool(t *testing.T) {
	onPath(t, "arrow", false, func(e *editortest.Editor, draw *editortest.Tool, path func() Path) {
		draw.Click("Shape")
		draw.Click("Bent")
		assert.Len(t, path().Bends, 2)
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/shots.toml"), "{ along = 0.75, sharp = true }", "what is empty is left out")
		draw.Click("Shape")
		draw.Click("Straight")
		assert.Empty(t, path().Bends)
		e.Press("cmd+s")
		assert.Equal(t, 1, strings.Count(e.Read("data/shots.toml"), "path"), "what is as it starts says nothing")
	})
}

func TestAHandleOnAPlaneIn3D(t *testing.T) {
	onPath(t, "stone", true, func(_ *editortest.Editor, draw *editortest.Tool, path func() Path) {
		draw.Drag(draw.Handle("Bend 1"), draw.At(-2, 3, 0))
		assert.InDelta(t, 0.25, path().Bends[0].Along, 0.02)
		assert.InDelta(t, 0.375, path().Bends[0].Off, 0.02)
	})
}

// On a plane that is seen from its side, a small step of the pointer would be a very large one.
func TestAHandleOnAPlaneSeenFromTheSide(t *testing.T) {
	onPath(t, "stone", true, func(e *editortest.Editor, draw *editortest.Tool, path func() Path) {
		before := path()
		turnTo(e, 86)
		draw.Drag(draw.Handle("Bend 1"), editortest.InPreviewWorld(0, 4, 2))
		assert.Equal(t, before, path())
		turnTo(e, 60)
		draw.Drag(draw.Handle("Bend 1"), draw.At(-2, 3, 0))
		assert.NotEqual(t, before, path())
	})
}

// An arrow begins a bit after its place, and keeps to its line wherever the pointer goes.
func TestAHandleAlongALine(t *testing.T) {
	onPath(t, "stone", false, func(e *editortest.Editor, draw *editortest.Tool, path func() Path) {
		draw.Drag(draw.At(-3, -3, 0), draw.At(-1, 2, 0))
		assert.InDelta(t, 2, path().Speed, 0.05)
		e.Press("cmd+z")
		assert.Zero(t, path().Speed, "a drag is one step")
	})
}

func TestAHandleAlongALineIn3D(t *testing.T) {
	onPath(t, "stone", true, func(e *editortest.Editor, draw *editortest.Tool, path func() Path) {
		for _, side := range []float64{150, 40, -20} {
			turnTo(e, side)
			draw.Drag(draw.At(-2, -3, 0), draw.At(0, -3, 0))
			assert.InDelta(t, 2, path().Speed, 0.05)
			e.Press("cmd+z")
		}
	})
}

// Along a line that leads to the user, a small step of the pointer would be a very large one.
func TestAHandleAlongALineToTheUser(t *testing.T) {
	onPath(t, "stone", true, func(e *editortest.Editor, draw *editortest.Tool, path func() Path) {
		turnTo(e, 86)
		for _, beside := range []float64{-30, 0, 30} {
			on := editortest.Beside(draw.Handle("Fast"), beside, 0)
			e.Drag(on, editortest.Beside(on, 60, 0))
			assert.Zero(t, path().Speed)
		}
	})
}

// turnTo looks at a 3D preview from another side, by dragging it at a place without handles.
func turnTo(e *editortest.Editor, degrees float64) {
	const perPoint = 0.4
	from := editortest.InPreviewWorld(0, -2, 0)
	e.Drag(from, editortest.Beside(from, (e.Game.Preview().Eye.Turn-degrees)/perPoint, 0))
}

// A plane that faces the user does so from every side, without asking the tool again.
func TestAPlaneThatFacesTheUser(t *testing.T) {
	onPath(t, "stone", true, func(e *editortest.Editor, draw *editortest.Tool, path func() Path) {
		on := func(right, up float64) editortest.Target { return onFacing(e, api.Vec3{Y: 3}, right, up) }
		lookFrom(e, 30, 10)
		used := e.Game.ToolsUsed()
		lookFrom(e, 110, 60)
		lookFrom(e, -100, 85)
		assert.Equal(t, used, e.Game.ToolsUsed())
		for _, from := range [][2]float64{{-100, 0}, {30, 40}, {120, 88}, {170, 20}} {
			lookFrom(e, from[0], from[1])
			e.Drag(on(3, 0), on(5, 0))
			assert.InDelta(t, 2, path().Wide, 0.05, "from %v", from)
			e.Press("cmd+z")
		}
		lookFrom(e, 30, 25)
		e.DoubleClick(on(-0.5, 1))
		assert.InDelta(t, 3+math.Cos(25*math.Pi/180), path().Speed, 0.05, "it returns a place in the world")
	})
}

func TestAPlaneThatFacesTheUserIn2D(t *testing.T) {
	onPath(t, "stone", false, func(e *editortest.Editor, draw *editortest.Tool, path func() Path) {
		draw.Drag(draw.At(1, 3, 0), draw.At(2, 3, 0))
		assert.InDelta(t, 1, path().Wide, 0.05)
		draw.DoubleClick(draw.At(-0.5, 2, 0))
		assert.InDelta(t, 2, path().Speed, 0.05, "up is less")
	})
}

// onFacing is a place in a 3D preview on the plane through middle that faces the user, some units to
// the right and up.
func onFacing(e *editortest.Editor, middle api.Vec3, right, up float64) editortest.Target {
	eye := e.Game.Preview().Eye.Place()
	at := middle.Add(eye.Axis(0).Mul(right)).Add(eye.Axis(1).Mul(up))
	return editortest.InPreviewWorld(at.X, at.Y, at.Z)
}

// lookFrom is turnTo, and also how far above the ground the user is. It drags at the lower left,
// because from above, the places over each other are all in the middle.
func lookFrom(e *editortest.Editor, degrees, tilt float64) {
	const perPoint = 0.4
	eye := e.Game.Preview().Eye
	from := onFacing(e, eye.Middle, -0.3*eye.Distance, -0.3*eye.Distance)
	e.Drag(from, editortest.Beside(from, (eye.Turn-degrees)/perPoint, (tilt-eye.Tilt)/perPoint))
}

func TestAToolFollowsTheHandlesOfAPreview(t *testing.T) {
	onPath(t, "stone", false, func(e *editortest.Editor, draw *editortest.Tool, path func() Path) {
		e.Drag(editortest.InPreview(4, 0), editortest.InPreview(0, 0))
		draw.Drag(draw.Handle("Bend 1"), draw.At(-3, 2, 0))
		assert.InDelta(t, 0.25, path().Bends[0].Along, 0.02)
		assert.InDelta(t, 0.5, path().Bends[0].Off, 0.02)
	})
}

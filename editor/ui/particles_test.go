package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

// bursting is yard with an effect of the package particles, which brings its own workbench.
var bursting = yard.With("data/effects.toml", `format = 1

[[entry]]
key = "boom"
parts = [
	{ name = "smoke", atOnce = 5, lifetime = 2.0, size = [9.0, 9.0] },
	{ name = "fire", atOnce = 20, lifetime = 1.0, direction = [1.0, 0.0, 0.0], speed = 3.0, area = [2.0, 2.0, 0.0], size = [4.0, 4.0] },
]
`)

// blazing is the same with an effect for the 3D world.
var blazing = yard.With("data/effects.toml", `format = 1

[[entry]]
key = "torch"
in3D = true
parts = [{ name = "fire", lifetime = 1.0, direction = [0.0, 1.0, 0.0], speed = 3.0, area = [2.0, 2.0, 2.0], size = [1.0, 1.0] }]
`)

// A new row in the inspector shows something at once too, also when it is the only one.
func TestAddAPartInTheInspector(t *testing.T) {
	editortest.Run(t, bursting, func(t *testing.T, e *editortest.Editor) {
		e.Table("effects", func(effects *editortest.Table) {
			effects.Entry("boom", func(boom *editortest.Entry) {
				boom.List("Parts", func(parts *editortest.List) {
					remove := func() { parts.Row(1, func(r *editortest.Row) { r.Select() }); parts.Click("Delete") }
					remove()
					remove()
					assert.Empty(t, listOf[particles.Part](t, boom, "Parts"))
					parts.Click("Add")
					assert.Equal(t, 30, listOf[particles.Part](t, boom, "Parts")[0].AtOnce)
				})
			})
		})
	})
}

func TestTheWorkbenchOfParticles(t *testing.T) {
	inWorkbench(t, bursting, "effects", "boom", func(t *testing.T, e *editortest.Editor, boom *editortest.Entry) {
		parts := func() []particles.Part { return listOf[particles.Part](t, boom, "Parts") }
		click := func(name string) {
			t.Helper()
			e.Panel("Parts", func(rows *editortest.Scope) { rows.Click(name) })
		}
		// shows says which row is selected, and what the panel with its fields has.
		shows := func(name, atOnce string) {
			t.Helper()
			e.Panel("Parts", func(rows *editortest.Scope) { assert.True(t, rows.IsSelected(name)) })
			e.Panel("Part", func(part *editortest.Scope) {
				assert.Equal(t, name, part.Value("Name"))
				assert.Equal(t, atOnce, part.Value("At Once"))
			})
		}
		shows("smoke", "5")
		e.Panel("Part", func(part *editortest.Scope) {
			assert.Equal(t, "how many particles come together at the start, as in an explosion", part.Description("At Once"))
			part.Fill("At Once", "6")
		})
		assert.Equal(t, 6, parts()[0].AtOnce)
		click("fire")
		shows("fire", "20")
		e.Panel("Part", func(part *editortest.Scope) { part.Fill("Name", "flames") })
		shows("flames", "20")

		click("Add")
		shows("sparks", "30")
		e.Press("cmd+z")
		assert.Len(t, parts(), 2)
		shows("flames", "20")

		click("smoke")
		e.Command("Move Down")
		assert.Equal(t, "smoke", parts()[1].Name)
		shows("smoke", "6")
		click("flames")
		e.Press("backspace")
		assert.Len(t, parts(), 1)
		shows("smoke", "6")
		e.Press("cmd+d")
		assert.Len(t, parts(), 2)
	})
}

// The gizmos are of the part whose row is selected, also after a click on one of them or beside
// them, and the section that has them stays the same for another part.
func TestShapeAnEffect(t *testing.T) {
	inWorkbench(t, bursting, "effects", "boom", func(t *testing.T, e *editortest.Editor, boom *editortest.Entry) {
		fire := func() particles.Part { return listOf[particles.Part](t, boom, "Parts")[1] }
		assert.False(t, e.Sees("Inspector"))
		e.Panel("Parts", func(rows *editortest.Scope) { rows.Click("fire") })
		e.Panel("Part", func(part *editortest.Scope) {
			assert.True(t, part.Sees("Size over Life"))
			assert.False(t, part.Sees("Randomness"), "it is in More")
			part.Click("Start")
		})
		e.Hold(editortest.InPreview(3, 0), func(d *editortest.Drag) {
			d.To(editortest.InPreview(0, -2))
			assert.NotNil(t, e.Game.Preview().Try, "it can be seen at once")
		})
		assert.Equal(t, 2.0, fire().Speed)
		assert.Equal(t, script.Vec3{Y: -1}, fire().Direction)
		e.Drag(editortest.InPreview(1, 1), editortest.InPreview(2, 1.5))
		assert.Equal(t, script.Vec3{X: 4, Y: 3}, fire().Area)
		e.Press("backspace")
		assert.Len(t, listOf[particles.Part](t, boom, "Parts"), 2, "a handle cannot be deleted, and the part is not meant")
		e.Click(editortest.InPreview(4, 2))
		e.Panel("Part", func(part *editortest.Scope) {
			assert.Equal(t, "fire", part.Value("Name"))
			part.Click("Amount")
		})
		before := fire()
		e.Drag(editortest.InPreview(0, -2), editortest.InPreview(0, -3))
		assert.Equal(t, before, fire(), "another section is selected")

		e.Panel("Parts", func(rows *editortest.Scope) { rows.Click("smoke") })
		e.Panel("Parts", func(rows *editortest.Scope) { rows.Click("fire") })
		e.Drag(editortest.InPreview(0, -2), editortest.InPreview(0, -3))
		assert.Equal(t, before, fire(), "it stays the same one")
	})
}

// The arrow at the end of a path turns around when the path goes up instead of down. That can be in
// the middle of a drag, which goes on.
func TestBendThePathOfAnEffect(t *testing.T) {
	inWorkbench(t, bursting, "effects", "boom", func(t *testing.T, e *editortest.Editor, boom *editortest.Entry) {
		gravity := func() float64 { return listOf[particles.Part](t, boom, "Parts")[1].Gravity }
		e.Panel("Parts", func(rows *editortest.Scope) { rows.Click("fire") })
		e.Panel("Part", func(part *editortest.Scope) { part.Click("Movement") })
		e.Drag(editortest.InPreview(3, 1), editortest.InPreview(3, 3))
		assert.InDelta(t, 4, gravity(), 0.05)
		e.Hold(editortest.InPreview(3, 3), func(d *editortest.Drag) {
			for _, y := range []float64{2, 0, -1, -2} {
				d.To(editortest.InPreview(3, y))
			}
		})
		assert.InDelta(t, -6, gravity(), 0.05)
		e.Drag(editortest.InPreview(3, -4), editortest.InPreview(3, -1.1))
		assert.Zero(t, gravity(), "it stops there")
	})
}

// Both frames are in one place, and each has arrows of its own.
func TestStretchTheParticlesOfAnEffect(t *testing.T) {
	inWorkbench(t, bursting, "effects", "boom", func(t *testing.T, e *editortest.Editor, boom *editortest.Entry) {
		smoke := func() particles.Part { return listOf[particles.Part](t, boom, "Parts")[0] }
		e.Panel("Part", func(part *editortest.Scope) { part.Click("Look") })
		e.Drag(editortest.InPreview(5, 0), editortest.InPreview(4, 0))
		assert.InDelta(t, 7, smoke().Size.X, 0.1)
		assert.Equal(t, 9.0, smoke().Size.Y)
		e.Press("cmd+z")
		e.Drag(editortest.InPreview(0, -5), editortest.InPreview(0, -4))
		assert.InDelta(t, 7, smoke().Size.Y, 0.1)
		assert.Empty(t, smoke().SizeOverLife)
		e.Press("cmd+z")
		e.Drag(editortest.InPreview(-5, 5), editortest.InPreview(-2.75, 2.75))
		assert.InDelta(t, 0.5, smoke().SizeOverLife.At(1), 0.05)
		assert.Equal(t, 1.0, smoke().SizeOverLife.At(0))
		assert.Equal(t, script.Vec2{X: 9, Y: 9}, smoke().Size)
	})
}

// In 3D, the frames face the user from every side, as the particles do.
func TestStretchTheParticlesOfAnEffectIn3D(t *testing.T) {
	inWorkbench(t, blazing, "effects", "torch", func(t *testing.T, e *editortest.Editor, torch *editortest.Entry) {
		e.Game.HasInPreviews(api.PreviewHandle{Name: "Far away", Place: api.Vec3{X: -4, Z: -4}, Is3D: true})
		fire := func() particles.Part { return listOf[particles.Part](t, torch, "Parts")[0] }
		e.Panel("Part", func(part *editortest.Scope) { part.Click("Look") })
		end := fire().Direction.Mul(fire().Speed * fire().Lifetime)
		for _, from := range [][2]float64{{30, 25}, {120, 0}, {-150, 60}, {75, 88}} {
			lookFrom(e, from[0], from[1])
			at := func(right, up float64) editortest.Target { return onFacing(e, api.Vec3{}, right, up) }
			e.Drag(at(1, 0), at(1.5, 0))
			assert.InDelta(t, 2, fire().Size.X, 0.1, "from %v", from)
			assert.Equal(t, 1.0, fire().Size.Y)
			e.Press("cmd+z")
			e.Drag(at(0, 1), at(0, 1.5))
			assert.InDelta(t, 2, fire().Size.Y, 0.1, "from %v", from)
			assert.Equal(t, 1.0, fire().Size.X)
			e.Press("cmd+z")
			e.Drag(onFacing(e, end, -0.8, -0.8), onFacing(e, end, -1.3, -1.3))
			assert.InDelta(t, 2, fire().SizeOverLife.At(1), 0.1, "from %v", from)
			assert.Equal(t, script.Vec2{X: 1, Y: 1}, fire().Size)
			e.Press("cmd+z")
		}
	})
}

// In 3D, an arrow of a handle goes one way, from whatever side one looks.
func TestShapeAnEffectIn3D(t *testing.T) {
	inWorkbench(t, blazing, "effects", "torch", func(t *testing.T, e *editortest.Editor, torch *editortest.Entry) {
		// The game of a test has no preview of its own, so this makes it one in 3D.
		e.Game.HasInPreviews(api.PreviewHandle{Name: "Far away", Place: api.Vec3{X: -4, Z: -4}, Is3D: true})
		fire := func() particles.Part { return listOf[particles.Part](t, torch, "Parts")[0] }
		for _, side := range []float64{30, 130, -140} {
			turnTo(e, side)
			e.Drag(editortest.InPreviewWorld(0, 4, 0), editortest.InPreviewWorld(0, 3, 0))
			assert.InDelta(t, 2, fire().Speed, 0.05)
			assert.Equal(t, script.Vec3{Y: 1}, fire().Direction)
			e.Press("cmd+z")

			// Those that turn it are 30 degrees beside its end, and a bit further out.
			beside := func(degrees float64) script.Vec2 { return script.Vec2{Y: 3.6}.Rotated(-degrees) }
			from, to := beside(30), beside(75)
			e.Drag(editortest.InPreviewWorld(from.X, from.Y, 0), editortest.InPreviewWorld(to.X, to.Y, 0))
			assert.Equal(t, script.Vec3{X: 0.707, Y: 0.707}, fire().Direction)
			assert.Equal(t, 3.0, fire().Speed)
			e.Press("cmd+z")
			e.Drag(editortest.InPreviewWorld(0, from.Y, -from.X), editortest.InPreviewWorld(0, to.Y, -to.X))
			assert.Equal(t, script.Vec3{Y: 0.707, Z: -0.707}, fire().Direction)
			e.Press("cmd+z")

			// Without a Spread, both points of a plane are on the line in the middle.
			e.Drag(editortest.InPreviewWorld(0, 1.8, 0), editortest.InPreviewWorld(1.8, 1.8, 0))
			assert.InDelta(t, 45, fire().Spread, 1)
			e.Press("cmd+z")

			// The box is 2 wide in all directions, and its handle half a particle outside.
			e.Drag(editortest.InPreviewWorld(1.5, -1.5, -1.5), editortest.InPreviewWorld(2.5, -1.5, -2.5))
			assert.InDelta(t, 4, fire().Area.X, 0.1)
			assert.Equal(t, 2.0, fire().Area.Y)
			assert.InDelta(t, 4, fire().Area.Z, 0.1)
			e.Press("cmd+z")
		}
		e.Panel("Part", func(part *editortest.Scope) { part.Click("Amount") })
		before := fire()
		e.Drag(editortest.InPreviewWorld(0, 4, 0), editortest.InPreviewWorld(0, 3, 0))
		assert.Equal(t, before, fire(), "another section is selected")
	})
}

package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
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
			part.Click("Look")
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

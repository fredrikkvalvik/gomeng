package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

// bursting is yard with an effect of the package particles, which brings its own workbench.
var bursting = yard.With("data/effects.toml", `format = 1

[[entry]]
key = "boom"
parts = [
	{ name = "smoke", burst = 5, life = 2.0, size = [9.0, 9.0] },
	{ name = "fire", burst = 20, life = 1.0, size = [4.0, 4.0] },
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
					assert.Equal(t, 30, listOf[particles.Part](t, boom, "Parts")[0].Burst)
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
		shows := func(name, burst string) {
			t.Helper()
			e.Panel("Parts", func(rows *editortest.Scope) { assert.True(t, rows.IsSelected(name)) })
			e.Panel("Part", func(part *editortest.Scope) {
				assert.Equal(t, name, part.Value("Name"))
				assert.Equal(t, burst, part.Value("Burst"))
			})
		}
		shows("smoke", "5")
		e.Panel("Part", func(part *editortest.Scope) {
			assert.Equal(t, "how many there are at once at the start", part.Description("Burst"))
			part.Fill("Burst", "6")
		})
		assert.Equal(t, 6, parts()[0].Burst)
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

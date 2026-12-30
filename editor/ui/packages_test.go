package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestAComponentOfAPackage(t *testing.T) {
	editortest.Run(t, afloat, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Boat", func(boat *editortest.Entity) {
			boat.Field("Weight", func(weight *editortest.Field) {
				assert.Equal(t, "2", weight.Value(), "the file does not say, so it is that of a new one")
				weight.Fill("5")
				assert.Equal(t, 5.0, weight.InGame())
				e.Press("cmd+z")
				assert.Equal(t, 2.0, weight.InGame())

				weight.Fill("-1")
				assert.True(t, e.Sees("the Weight of a ui_test.Buoy must be a number more than 0, and 100 at most, not -1"))
				assert.Equal(t, 2.0, weight.InGame())
				weight.DragBy(5000)
				assert.Equal(t, 100.0, weight.InGame())
			})
			e.Drag(editortest.At(140, 100), editortest.At(150, 100))
			boat.Field("Rope X", func(rope *editortest.Field) { assert.Equal(t, "50", rope.Value()) })
		})
		e.Press("cmd+s")
		assert.Contains(t, e.Read("scenes/main.toml"), "type = \"ui_test.Buoy\"\nrope = [50.0, 0.0]\nweight = 100.0\n")
	})
}

func TestAddAComponentOfAPackage(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			other.Select()
			e.Choose("Add component", "ui_test.Buoy")
			assert.Equal(t, []string{"Sprite", "ui_test.Buoy"}, other.Components())
			other.Field("Weight", func(weight *editortest.Field) { assert.Equal(t, 2.0, weight.InGame()) })
			e.Click("Remove ui_test.Buoy")
			assert.Equal(t, []string{"Sprite"}, other.Components())
		})
	})
}

func TestAComponentOfAPackageThatIsGone(t *testing.T) {
	editortest.Run(t, afloat, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Boat", func(boat *editortest.Entity) {
			boat.Select()
			assert.False(t, e.Sees("The game has no ui_test.Buoy"))
			e.Game.ChangeTypes(func(types *api.Types) { types.Components = nil })
			assert.True(t, e.Sees("The game has no ui_test.Buoy"))
			assert.Equal(t, "40", e.Value("Rope X"), "what the file says stays")
			assert.NotContains(t, e.Choices("Add component"), "ui_test.Buoy")
		})
	})
}

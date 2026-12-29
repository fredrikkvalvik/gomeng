package ui_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Board is an entry of the table boards. Its workbench has modes, for working on the surface.
type Board struct{ Pins []Pin }

// Pin is something on a Board.
type Pin struct {
	Name string
	At   script.Vec2
}

func init() {
	script.RegisterData("boards", func() Board { return Board{} })
	script.RegisterWorkbench("Board", func(w *script.Workbench[Board]) {
		w.Surface(func(script.Preview, script.Ref[Board]) {})
		w.Mode("Pick", pickPins)
		w.Mode("Tidy", tidyPins)
		w.Panel("Pins", func(t *script.Tool, b *Board) {
			t.Text(fmt.Sprintf("%d pins", len(b.Pins)))
			for i := range b.Pins {
				t.Group(fmt.Sprint("Pin ", i+1), func() { t.Field(&b.Pins[i].Name) })
			}
		})
	})
}

func pickPins(t *script.Tool, b *Board) {
	for i := range b.Pins {
		b.Pins[i].At = t.Handle(b.Pins[i].Name, b.Pins[i].At).At
	}
}

func tidyPins(t *script.Tool, b *Board) {
	down := t.Slider("Down", 1, 0, 5)
	if t.Button("Lower all") {
		for i := range b.Pins {
			b.Pins[i].At.Y += down
		}
	}
}

// atBoard opens the workbench of the board wall.
func atBoard(t *testing.T, test func(t *testing.T, e *editortest.Editor, wall *editortest.Entry)) {
	t.Helper()
	inWindow(t, pinned, "boards", "wall", test)
}

// pinsOf returns the pins that the game has.
func pinsOf(t *testing.T, wall *editortest.Entry) (pins []Pin) {
	t.Helper()
	v, _ := wall.InGame("Pins").(api.Value) // nothing if there is no field
	if v.Kind != 0 {
		require.NoError(t, value.Into(v, &pins))
	}
	return pins
}

func TestModesOfAWorkbench(t *testing.T) {
	atBoard(t, func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		assert.False(t, e.Sees("Lower all"))
		e.Drag(editortest.InPreview(-2, 0), editortest.InPreview(-2, 1))
		assert.Equal(t, []Pin{{"a", script.Vec2{X: -2, Y: 1}}, {"b", script.Vec2{}}, {"c", script.Vec2{X: 2}}}, pinsOf(t, wall))

		e.Click("Tidy")
		assert.True(t, e.Sees("Lower all"))
		assert.Equal(t, "Preview picture", e.Focus())
		e.Drag(editortest.InPreview(2, 0), editortest.InPreview(2, 1))
		assert.Equal(t, script.Vec2{X: 2}, pinsOf(t, wall)[2].At, "the handles are of the other mode")
		e.Fill("Down", "2")
		e.Click("Lower all")
		assert.Equal(t, script.Vec2{Y: 2}, pinsOf(t, wall)[1].At)
		assert.True(t, panelSees(e, "Pins", "3 pins"))

		modes := func(names ...string) {
			e.Game.ChangeTypes(func(types *api.Types) {
				at := slices.IndexFunc(types.Data, func(d api.DataType) bool { return d.Name == "boards" })
				types.Data[at].Workbench.Modes = names
			})
		}
		modes("Pick", "Sort", "Tidy")
		assert.True(t, e.Sees("Sort"), "the code has another one")
		assert.True(t, e.Sees("Lower all"))
		modes("Pick", "Sort")
		assert.False(t, e.Sees("Lower all"), "it is back to the first one")
		e.Drag(editortest.InPreview(2, 2), editortest.InPreview(2, 3))
		assert.Equal(t, script.Vec2{X: 2, Y: 3}, pinsOf(t, wall)[2].At)
	})
}

package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// These tests are about the sections of a workbench, which are the groups of its panels, and about
// the sliders in them.

// Lamp is an entry of the table lamps. Its workbench has a section for each thing that a lamp has,
// and one for each of its Hooks.
type Lamp struct {
	Name      string
	BeamWidth float64 `least:"0" most:"180"` // how wide the light is
	Far       float64 `least:"0"`
	Bulbs     int     `least:"1" most:"9"`
	Lit       bool
	Note      string
	Hooks     []Hook
}

// Hook is something that a Lamp hangs on.
type Hook struct{ At script.Vec2 }

func init() {
	script.RegisterData("lamps", func() Lamp { return Lamp{BeamWidth: 90, Bulbs: 3} })
	script.RegisterPreview(func(script.Preview, script.Ref[Lamp]) {})
	script.RegisterWorkbench("Lamp", func(w *script.Workbench[Lamp]) {
		w.Panel("Light", lightOfLamp)
		w.Panel("Hooks", hooksOfLamp)
	})
}

func lightOfLamp(t *script.Tool, l *Lamp) {
	t.Field(&l.Name)
	t.Group("Beam", func() {
		t.Field(&l.BeamWidth)
		t.Field(&l.Lit)
		if g := t.Handle("Tip", script.Vec2{X: l.Far}); g.Moved {
			l.Far = g.At.X
		}
	})
	t.Group("Inside", func() {
		t.Field(&l.Bulbs)
		if g := t.Handle("Row", script.Vec2{X: float64(l.Bulbs) / 2, Y: 1}); g.Moved {
			l.Bulbs = int(g.At.X * 2)
		}
	})
	t.FoldedGroup("More", func() { t.Field(&l.Note) })
}

// hooksOfLamp has a section for each item of a list, and a handle that is in none.
func hooksOfLamp(t *script.Tool, l *Lamp) {
	for i := range l.Hooks {
		t.Group(fmt.Sprint("Hook ", i+1), func() {
			t.Field(&l.Hooks[i].At)
			if g := t.Handle("Place", l.Hooks[i].At); g.Moved {
				l.Hooks[i].At = g.At
			}
		})
	}
	if g := t.Handle("New", script.Vec2{X: 3, Y: -2}); g.Moved {
		l.Hooks = append(l.Hooks, Hook{g.At})
	}
}

// lit is yard with two lamps.
var lit = yard.With("data/lamps.toml", `format = 1

[[entry]]
key = "torch"
far = 2.0
hooks = [{ at = [-2.0, 0.0] }, { at = [-2.0, 2.0] }]

[[entry]]
key = "candle"
far = 1.0
`)

func atLamp(t *testing.T, test func(t *testing.T, e *editortest.Editor, torch *editortest.Entry, light *editortest.Scope)) {
	t.Helper()
	inWorkbench(t, lit, "lamps", "torch", func(t *testing.T, e *editortest.Editor, torch *editortest.Entry) {
		e.Panel("Light", func(light *editortest.Scope) { test(t, e, torch, light) })
	})
}

// lengthen drags the handle of the section Beam, and refill the one of Inside. They say if the
// handle has moved with the pointer.
func lengthen(e *editortest.Editor, torch *editortest.Entry) bool {
	before := torch.InGame("Far").(float64)
	e.Drag(editortest.InPreview(before, 0), editortest.InPreview(before+0.5, 0))
	return torch.InGame("Far") == before+0.5
}

func refill(e *editortest.Editor, torch *editortest.Entry) bool {
	before := 3
	if now, set := torch.InGame("Bulbs").(int); set {
		before = now
	}
	at := float64(before) / 2
	e.Drag(editortest.InPreview(at, 1), editortest.InPreview(at+0.5, 1))
	return torch.InGame("Bulbs") == before+1
}

func TestOneSectionHasTheGizmos(t *testing.T) {
	atLamp(t, func(t *testing.T, e *editortest.Editor, torch *editortest.Entry, light *editortest.Scope) {
		assert.True(t, lengthen(e, torch), "at first all have them")
		assert.True(t, refill(e, torch))

		light.Click("Beam")
		assert.True(t, light.Sees("Beam Width"), "the first click does not fold it")
		assert.True(t, lengthen(e, torch))
		assert.False(t, refill(e, torch))

		light.Click("Bulbs")
		assert.False(t, lengthen(e, torch), "a click in a field selects its section")
		assert.True(t, refill(e, torch))

		light.Click("Name")
		assert.True(t, refill(e, torch), "a field outside of any section changes nothing")

		e.Press("escape") // leaves the field
		e.Press("escape")
		assert.True(t, lengthen(e, torch), "all have them again")
		assert.True(t, refill(e, torch))
	})
}

func TestEscapeLeavesASection(t *testing.T) {
	atLamp(t, func(t *testing.T, e *editortest.Editor, torch *editortest.Entry, light *editortest.Scope) {
		for _, control := range []string{"Knob of Beam Width", "Lit"} {
			light.Click(control)
			assert.False(t, refill(e, torch), control)
			light.Click(control)
			e.Press("escape")
			assert.True(t, refill(e, torch), control)
		}
	})
}

func TestFoldASection(t *testing.T) {
	atLamp(t, func(t *testing.T, e *editortest.Editor, _ *editortest.Entry, light *editortest.Scope) {
		assert.False(t, light.Sees("Note"), "it starts folded")
		light.Click("More")
		assert.True(t, light.Sees("Note"), "one click unfolds it")
		light.Click("More")
		assert.False(t, light.Sees("Note"))

		light.Click("Beam")
		light.Click("Beam")
		assert.False(t, light.Sees("Beam Width"))
		assert.True(t, light.Sees("Bulbs"), "the next one stays")
		light.Click("Beam")
		assert.True(t, light.Sees("Beam Width"))
	})
}

func TestOpenOrCloseAllSections(t *testing.T) {
	atLamp(t, func(t *testing.T, e *editortest.Editor, torch *editortest.Entry, light *editortest.Scope) {
		light.Click("Open or close all")
		assert.False(t, light.Sees("Beam Width"))
		assert.False(t, light.Sees("Bulbs"))
		light.Click("Open or close all")
		assert.True(t, light.Sees("Beam Width"))
		assert.True(t, light.Sees("Bulbs"))
		assert.True(t, light.Sees("Note"), "also what starts folded")
		assert.True(t, lengthen(e, torch), "all sections still have the gizmos")
		assert.True(t, refill(e, torch))
	})
}

func TestTheArrowOfASectionOnlyFolds(t *testing.T) {
	atLamp(t, func(t *testing.T, e *editortest.Editor, torch *editortest.Entry, light *editortest.Scope) {
		light.Click("Fold Beam")
		assert.False(t, light.Sees("Beam Width"), "the first click folds it")
		light.Click("Unfold Beam")
		assert.True(t, light.Sees("Beam Width"))
		assert.True(t, lengthen(e, torch), "all sections still have the gizmos")
		assert.True(t, refill(e, torch))
	})
}

func TestSectionsWithTheKeyboard(t *testing.T) {
	atLamp(t, func(t *testing.T, e *editortest.Editor, torch *editortest.Entry, light *editortest.Scope) {
		light.Click("Name")
		e.Press("tab")
		e.Press("tab")
		assert.Equal(t, "Beam Width", e.Focus(), "after its slider")
		assert.True(t, lengthen(e, torch))
		assert.False(t, refill(e, torch))
	})
}

func TestSectionsOfAList(t *testing.T) {
	atLamp(t, func(t *testing.T, e *editortest.Editor, torch *editortest.Entry, _ *editortest.Scope) {
		hooks := func() []Hook { return listOf[Hook](t, torch, "Hooks") }
		e.Drag(editortest.InPreview(-2, 0), editortest.InPreview(-2, 1))
		assert.Equal(t, script.Vec2{X: -2, Y: 1}, hooks()[0].At, "nobody has to select one first")
		e.Panel("Hooks", func(panel *editortest.Scope) { panel.Click("Hook 2") })
		e.Drag(editortest.InPreview(-2, 1), editortest.InPreview(-3, 1))
		assert.Equal(t, script.Vec2{X: -2, Y: 1}, hooks()[0].At, "it is faint")
		e.Drag(editortest.InPreview(-2, 2), editortest.InPreview(-3, 2))
		assert.Equal(t, script.Vec2{X: -3, Y: 2}, hooks()[1].At)
		e.Drag(editortest.InPreview(3, -2), editortest.InPreview(4, -2))
		assert.Len(t, hooks(), 3, "what is in no section is always bright")
	})
}

func TestASliderInAPanel(t *testing.T) {
	atLamp(t, func(t *testing.T, e *editortest.Editor, torch *editortest.Entry, light *editortest.Scope) {
		knob := "Knob of Beam Width"
		light.Hold(knob, func(d *editortest.Drag) {
			d.To(editortest.Beside(knob, 1000, 0))
			assert.Equal(t, "180", light.Value("Beam Width"), "it stops at the end")
			assert.NotNil(t, e.Game.Preview().Try, "the preview shows it at once")
		})
		assert.Equal(t, 180.0, torch.InGame("Beam Width"))
		assert.False(t, refill(e, torch), "it has selected its section")
		e.Press("cmd+z")
		assert.Equal(t, "90", light.Value("Beam Width"), "a drag is one step")

		light.Hold(knob, func(d *editortest.Drag) {
			d.To(editortest.Beside(knob, -1000, 0))
			e.Press("escape")
		})
		assert.Equal(t, "90", light.Value("Beam Width"))

		light.Click(knob)
		before := light.Value("Beam Width")
		e.Press("right")
		assert.NotEqual(t, before, light.Value("Beam Width"), "with the keyboard")

		light.Fill("Beam Width", "45.5")
		assert.Equal(t, 45.5, torch.InGame("Beam Width"), "a number can still be typed")
		light.Drag("Beam Width", editortest.Beside("Beam Width", 13, 0))
		assert.Greater(t, torch.InGame("Beam Width"), 45.5, "and dragged")

		light.Hold("Knob of Bulbs", func(d *editortest.Drag) { d.To(editortest.Beside("Knob of Bulbs", 1000, 0)) })
		assert.Equal(t, 9, torch.InGame("Bulbs"))
		assert.False(t, light.Sees("Knob of Far"), "it has no highest value")
	})
}

func TestAColumnReadsInWords(t *testing.T) {
	editortest.Run(t, lit, func(t *testing.T, e *editortest.Editor) {
		e.Table("lamps", func(lamps *editortest.Table) {
			lamps.Entry("torch", func(torch *editortest.Entry) {
				torch.Cell("Beam Width", func(cell *editortest.Field) { cell.Fill("30") })
				assert.Equal(t, 30.0, torch.InGame("Beam Width"))
				torch.Field("Beam Width", func(width *editortest.Field) {
					width.Fill("200")
					assert.Equal(t, 30.0, width.InGame(), "it is more than there can be")
				})
			})
		})
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/lamps.toml"), "beamWidth = 30")
	})
}

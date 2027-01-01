package ui_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Board is an entry of the table boards. Its workbench has modes, for working on the surface.
type Board struct {
	Pins  []Pin
	Ropes []Rope
	Posts []script.Ref[Tower]
}

// Pin is something on a Board.
type Pin struct {
	Name script.MarkName
	At   script.Vec2
}

// Rope goes from one pin to another, by their names.
type Rope struct{ From, To script.MarkName }

func init() {
	script.RegisterData("boards", func() Board { return Board{} })
	script.RegisterPreview(func(script.Preview, script.Ref[Board]) {})
	script.RegisterWorkbench("Board", func(w *script.Workbench[Board]) {
		w.Mode("Pick", pickPins)
		w.Mode("Tidy", tidyPins)
		w.Mode("Draw", drawRopes)
		w.Command("Duplicate", script.Shortcut{Key: "D"}, func(t *script.Tool, b *Board) {
			var names []script.MarkName
			for _, p := range b.Pins {
				if slices.Contains(t.Selected(), p.Name) {
					p = Pin{p.Name + "2", p.At.Add(script.Vec2{Y: 1})}
					b.Pins, names = append(slices.Clone(b.Pins), p), append(names, p.Name)
				}
			}
			t.Select(names...)
		})
		w.Command("Delete", script.Shortcut{}, func(t *script.Tool, b *Board) {
			b.Pins = slices.DeleteFunc(slices.Clone(b.Pins), func(p Pin) bool { return slices.Contains(t.Selected(), p.Name) })
		})
		w.Command("Straighten", script.Shortcut{Key: "S"}, func(_ *script.Tool, b *Board) {
			for i := range b.Pins {
				b.Pins[i].At.Y = 0
			}
		})
		w.Panel("Pins", func(t *script.Tool, b *Board) {
			t.Text(fmt.Sprintf("%d pins", len(b.Pins)))
			t.Text("Selected: " + strings.Trim(fmt.Sprint(t.Selected()), "[]"))
			for _, p := range b.Pins {
				t.Row(p.Name, "Pin "+string(p.Name))
			}
			if len(b.Pins) > 1 {
				t.Field(&b.Pins[1].Name) // of the second one, whichever that is
			}
		})
	})
}

func pickPins(t *script.Tool, b *Board) {
	var left []Pin
	for _, p := range b.Pins {
		if grip := t.Handle(p.Name, p.At); !grip.Deleted {
			left = append(left, Pin{p.Name, grip.At})
		}
	}
	b.Pins = left
}

func tidyPins(t *script.Tool, b *Board) {
	down := t.Slider("Down", 1, 0, 5)
	if t.Button("Lower all") {
		for i := range b.Pins {
			b.Pins[i].At.Y += down
		}
	}
}

// drawRopes adds a pin where the user clicks, and a rope where they draw from one to another. It
// ends in a new pin where there is none.
func drawRopes(t *script.Tool, b *Board) {
	places := map[script.MarkName]script.Vec2{}
	for _, p := range b.Pins {
		t.Spot(p.Name, p.At)
		places[p.Name] = p.At
	}
	for i, r := range b.Ropes {
		if _, clicked := t.Line(fmt.Sprint("Rope ", i+1), []script.Vec2{places[r.From], places[r.To]}); clicked {
			b.Ropes = slices.Delete(slices.Clone(b.Ropes), i, i+1)
			return
		}
	}
	s, ok := t.Stroke()
	if !ok {
		return
	}
	if s.To == "" {
		s.To = script.NewMarkName(fmt.Sprint("new", len(b.Pins)))
		b.Pins = append(b.Pins, Pin{s.To, s.Way[len(s.Way)-1]})
	}
	if s.From != "" && s.From != s.To {
		b.Ropes = append(b.Ropes, Rope{s.From, s.To})
	}
}

// atBoard opens the workbench of the board wall.
func atBoard(t *testing.T, test func(t *testing.T, e *editortest.Editor, wall *editortest.Entry)) {
	t.Helper()
	inWorkbench(t, pinned, "boards", "wall", test)
}

// pinsOf returns the pins that the game has.
func pinsOf(t *testing.T, wall *editortest.Entry) []Pin { return listOf[Pin](t, wall, "Pins") }

func ropesOf(t *testing.T, wall *editortest.Entry) []Rope { return listOf[Rope](t, wall, "Ropes") }

func listOf[T any](t *testing.T, entry *editortest.Entry, field string) (all []T) {
	t.Helper()
	v, _ := entry.InGame(field).(api.Value) // nothing if the file says nothing
	if v.Kind != 0 {
		require.NoError(t, value.Into(v, &all))
	}
	return all
}

func TestModesOfAWorkbench(t *testing.T) {
	atBoard(t, func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		assert.False(t, e.Sees("Lower all"))
		e.Drag(editortest.InPreview(-2, 0), editortest.InPreview(-2, 1))
		assert.Equal(t, []Pin{{"a", script.Vec2{X: -2, Y: 1}}, {"b", script.Vec2{}}, {"c", script.Vec2{X: 2}}}, pinsOf(t, wall))

		e.Click("Tidy")
		assert.True(t, e.Sees("Lower all"))
		assert.Equal(t, "Preview picture", e.Focus())
		e.Drag(editortest.InPreview(2, 0), editortest.InPreview(2, 3))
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

func TestDrawOnASurface(t *testing.T) {
	atBoard(t, func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		e.Click("Draw")
		e.Drag(editortest.InPreview(-2, 0), editortest.InPreview(0, 0))
		assert.Equal(t, []Rope{{"a", "b"}}, ropesOf(t, wall))
		assert.Equal(t, script.Vec2{X: -2}, pinsOf(t, wall)[0].At, "it is no handle in this mode")

		e.Hold(editortest.InPreview(2, 0), func(d *editortest.Drag) {
			d.To(editortest.InPreview(2, 2))
			d.To(editortest.InPreview(0, 2))
			try, ok := e.Game.Preview().Try.(data.Together)
			require.True(t, ok, "the surface shows both")
			assert.Len(t, try.Edits, 2)
			assert.Len(t, pinsOf(t, wall), 3, "nothing is stored yet")
		})
		assert.Nil(t, e.Game.Preview().Try)
		require.Len(t, pinsOf(t, wall), 4)
		assert.InDelta(t, 2, pinsOf(t, wall)[3].At.Y, 0.05)
		assert.InDelta(t, 0, pinsOf(t, wall)[3].At.X, 0.05)
		assert.Equal(t, []Rope{{"a", "b"}, {"c", "new3"}}, ropesOf(t, wall))
		for _, n := range []float64{pinsOf(t, wall)[3].At.X, pinsOf(t, wall)[3].At.Y} {
			assert.InDelta(t, math.Round(n*1000)/1000, n, 1e-9, "without what nobody can see")
		}
		e.Press("cmd+z")
		assert.Len(t, pinsOf(t, wall), 3, "all of it is one step")
		assert.Len(t, ropesOf(t, wall), 1)

		e.Click(editortest.InPreview(1, 3))
		assert.Len(t, pinsOf(t, wall), 4, "a click is a short one")
		e.Click(editortest.InPreview(0, 0))
		assert.Len(t, pinsOf(t, wall), 4, "on something, it selects that")
		e.DoubleClick(editortest.InPreview(-1, 0))
		assert.Empty(t, ropesOf(t, wall), "a line comes first")
		assert.Len(t, pinsOf(t, wall), 4)
	})
}

func TestWhatDropsADrawing(t *testing.T) {
	for name, drop := range map[string]func(*editortest.Editor){
		"Escape":   func(e *editortest.Editor) { e.Press("escape") },
		"undo":     func(e *editortest.Editor) { e.Press("cmd+z") },
		"new code": func(e *editortest.Editor) { e.Game.ChangeTypes(func(*api.Types) {}) },
	} {
		t.Run(name, func(t *testing.T) {
			atBoard(t, func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
				e.Click("Draw")
				e.Click(editortest.InPreview(1, 3))
				e.Hold(editortest.InPreview(-2, 0), func(d *editortest.Drag) {
					d.To(editortest.InPreview(-2, 2))
					assert.NotNil(t, e.Game.Preview().Try)
					drop(e)
					assert.Nil(t, e.Game.Preview().Try)
					d.To(editortest.InPreview(-1, 3))
					assert.Nil(t, e.Game.Preview().Try, "the rest of the drag does nothing")
				})
				assert.Len(t, pinsOf(t, wall), 4, "what was there before stays")
				assert.Empty(t, ropesOf(t, wall))
			})
		})
	}
}

func TestMoveTheViewWithAButton(t *testing.T) {
	atBoard(t, func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		const hand = "Drag to move the view (or hold Space)"
		e.Click("Draw")
		before := e.Game.Preview().Look
		e.Click(hand)
		e.Drag(editortest.InPreview(-2, 0), editortest.InPreview(0, 0))
		assert.Len(t, ropesOf(t, wall), 0)
		assert.InDelta(t, before.Middle.X-2*16, e.Game.Preview().Look.Middle.X, 1)
		e.Click(hand)
		e.Drag(editortest.InPreview(-2, 0), editortest.InPreview(0, 0))
		assert.Len(t, ropesOf(t, wall), 1)
	})
}

// selectedOnSurface returns what the editor tells the preview about that.
func selectedOnSurface(e *editortest.Editor) (names []string) {
	for _, name := range e.Game.Preview().Selected {
		names = append(names, string(name))
	}
	return names
}

func TestSelectWithABox(t *testing.T) {
	atBoard(t, func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		selected := func(names ...string) {
			t.Helper()
			assert.Equal(t, names, selectedOnSurface(e), "the surface knows")
			assert.True(t, panelSees(e, "Pins", "Selected: "+strings.Join(names, " ")), "and the panels")
		}
		places := func() (all []script.Vec2) {
			for _, p := range pinsOf(t, wall) {
				all = append(all, p.At)
			}
			return all
		}
		look := e.Game.Preview().Look
		e.Drag(editortest.InPreview(-3, -1), editortest.InPreview(1, 1))
		assert.Equal(t, look, e.Game.Preview().Look, "that does not move the view")
		selected("a", "b")

		e.Drag(editortest.InPreview(0, 0), editortest.InPreview(0, 2))
		assert.Equal(t, []script.Vec2{{X: -2, Y: 2}, {Y: 2}, {X: 2}}, places())
		selected("a", "b")
		e.Press("cmd+z")
		assert.Equal(t, []script.Vec2{{X: -2}, {}, {X: 2}}, places(), "all of it is one step")

		e.Click(editortest.InPreview(2, 0), "shift")
		selected("a", "b", "c")
		e.Click(editortest.InPreview(-2, 0), "shift")
		selected("b", "c")
		e.Click("Draw")
		selected("b", "c")
		e.Click("Pick")
		e.Press("backspace")
		assert.Equal(t, []script.Vec2{{X: -2}}, places())
		e.Press("cmd+z")
		selected("b", "c")
		e.Game.ChangeTypes(func(*api.Types) {})
		selected("b", "c")

		e.Click(editortest.InPreview(2, 0))
		selected("c")
		e.Drag(editortest.InPreview(-3, -1), editortest.InPreview(-1, 1), "shift")
		selected("c", "a")
		e.Hold(editortest.InPreview(-3, -1), func(d *editortest.Drag) {
			d.To(editortest.InPreview(3, 1))
			e.Press("escape")
		})
		selected("c", "a")
		e.Click(editortest.InPreview(1, 3))
		assert.Empty(t, selectedOnSurface(e))
	})
}

func TestSelectWithARow(t *testing.T) {
	atBoard(t, func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		selected := func(want ...string) {
			t.Helper()
			var is []string
			e.Panel("Pins", func(pins *editortest.Scope) {
				for _, name := range []string{"a", "b", "c"} {
					if pins.IsSelected("Pin " + name) {
						is = append(is, name)
					}
				}
			})
			assert.Equal(t, want, is, "the rows")
			assert.Equal(t, want, selectedOnSurface(e), "and the surface")
		}
		e.Click("Pin b")
		selected("b")
		e.Drag(editortest.InPreview(-3, -1), editortest.InPreview(1, 1))
		selected("a", "b")
		e.Click("Pin c")
		selected("c")
		e.Press("backspace")
		assert.Len(t, pinsOf(t, wall), 2, "the keys are for what is selected")
		e.Press("cmd+z")
		selected("c")
	})
}

func TestADragWithoutModesMovesTheView(t *testing.T) {
	atGate(t, func(t *testing.T, e *editortest.Editor, _ *editortest.Entry) {
		before := e.Game.Preview().Look
		e.Drag(editortest.InPreview(1, 1), editortest.InPreview(2, 1))
		assert.NotEqual(t, before, e.Game.Preview().Look)
	})
}

func TestCommandsOfAWorkbench(t *testing.T) {
	names := func(t *testing.T, wall *editortest.Entry) (all []string) {
		t.Helper()
		for _, p := range pinsOf(t, wall) {
			all = append(all, string(p.Name))
		}
		return all
	}
	for system, keys := range map[string]struct{ command, other string }{
		"darwin": {"cmd+d", "ctrl+d"}, "linux": {"ctrl+d", ""}, "windows": {"ctrl+d", ""},
	} {
		t.Run(system, func(t *testing.T) {
			editortest.RunOn(t, system, pinned, func(t *testing.T, e *editortest.Editor) {
				openEntry(e, "boards", "wall")
				e.Workbench("boards", "wall", func(wall *editortest.Entry) {
					e.Click(editortest.InPreview(0, 0))
					if keys.other != "" {
						e.Press(keys.other)
						assert.Equal(t, []string{"a", "b", "c"}, names(t, wall))
					}
					e.Press(keys.command)
					assert.Equal(t, []string{"a", "b", "c", "b2"}, names(t, wall))
					assert.Equal(t, []string{"b2"}, selectedOnSurface(e))
					e.Command("Duplicate")
					assert.Equal(t, []string{"a", "b", "c", "b2", "b22"}, names(t, wall), "it is in the menu bar too")
					e.Press("cmd+z")
					e.Press("cmd+z")
					assert.Equal(t, []string{"a", "b", "c"}, names(t, wall), "each is one step")

					e.Drag(editortest.InPreview(2, 0), editortest.InPreview(2, 2))
					e.Press("cmd+s")
					assert.Equal(t, 2.0, pinsOf(t, wall)[2].At.Y, "the editor needs this one")
					assert.Contains(t, e.Read("data/boards.toml"), "at = [2.0, 2.0]")
					e.Command("Straighten")
					assert.Equal(t, 0.0, pinsOf(t, wall)[2].At.Y)
				})
				e.Click("Log")
				key := map[bool]string{true: "⌘S", false: "Ctrl+S"}[system == "darwin"]
				e.Panel("Log", func(log *editortest.Scope) {
					assert.True(t, log.Sees("The command Straighten has no shortcut, because the editor needs "+key))
				})
			})
		})
	}
}

func TestDeleteOnASurfaceIsACommand(t *testing.T) {
	atBoard(t, func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		e.Click(editortest.InPreview(0, 0))
		e.Click("Tidy")
		e.Press("backspace")
		assert.Len(t, pinsOf(t, wall), 2, "also in a mode without handles")
	})
}

func TestACommandAfterTyping(t *testing.T) {
	atBoard(t, func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		e.Click(editortest.InPreview(-2, 0))
		e.Panel("Pins", func(pins *editortest.Scope) {
			pins.Click("Name")
			e.Press("cmd+a")
			e.Type("long")
			e.Command("Delete")
			assert.Equal(t, []Pin{{"long", script.Vec2{}}, {"c", script.Vec2{X: 2}}}, pinsOf(t, wall))
			e.Press("x")
			assert.Equal(t, script.MarkName("c"), pinsOf(t, wall)[1].Name, "the next one does not get what is typed then")
		})
		e.Hold(editortest.InPreview(0, 0), func(d *editortest.Drag) {
			d.To(editortest.InPreview(0, 2))
			e.Press("cmd+d")
		})
		assert.Len(t, pinsOf(t, wall), 2, "nothing happens in the middle of a drag")
	})
}

func TestAListComesBeforeACommand(t *testing.T) {
	atBoard(t, func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		e.Command("Right Panel") // the Inspector
		e.Click(editortest.InPreview(0, 0))
		wall.List("Posts", func(posts *editortest.List) {
			posts.Click("Add")
			posts.Row(1, func(r *editortest.Row) { r.Select() })
			e.Press("cmd+d")
			assert.Len(t, posts.Column("#"), 2)
			assert.Len(t, pinsOf(t, wall), 3)
			e.Click(editortest.InPreview(0, 0))
			e.Press("cmd+d")
			assert.Len(t, posts.Column("#"), 2)
			assert.Len(t, pinsOf(t, wall), 4)
		})
	})
}

func TestCommandsFollowTheCode(t *testing.T) {
	atBoard(t, func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		e.Click(editortest.InPreview(0, 0))
		e.Game.ChangeTypes(func(types *api.Types) {
			for i := range types.Data {
				if own := types.Data[i].Workbench; types.Data[i].Name == "boards" {
					changed := *own
					changed.Commands = []api.CommandType{{Name: "Duplicate", Shortcut: api.Shortcut{Key: "E", Shift: true}}}
					types.Data[i].Workbench = &changed
				}
			}
		})
		e.Press("cmd+d")
		assert.Len(t, pinsOf(t, wall), 3)
		e.Press("cmd+shift+e")
		assert.Len(t, pinsOf(t, wall), 4)
	})
}

package particles

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// The workbench of an Effect has its parts beside the preview. What is selected is one of them,
// by its place in the list.
func init() {
	script.RegisterWorkbench("Effect", func(w *script.Workbench[Effect]) {
		w.Panel("Parts", showParts)
		w.Panel("Part", showPart)
		w.Command("Duplicate", script.Shortcut{Key: "D"}, func(t *script.Tool, e *Effect) {
			if at := selected(t, e); at >= 0 {
				e.Parts = slices.Insert(e.Parts, at+1, e.Parts[at])
				selectPart(t, at+1)
			}
		})
		w.Command("Delete", script.Shortcut{}, func(t *script.Tool, e *Effect) {
			// With a handle selected too, the user means that, and it cannot be deleted.
			if at := selected(t, e); at >= 0 && len(t.Selected()) == 1 {
				e.Parts = slices.Delete(e.Parts, at, at+1)
			}
		})
		w.Command("Move Up", script.Shortcut{}, func(t *script.Tool, e *Effect) { move(t, e, -1) })
		w.Command("Move Down", script.Shortcut{}, func(t *script.Tool, e *Effect) { move(t, e, 1) })
	})
}

// showParts is a panel with a row for each part, and what is for all of them.
func showParts(t *script.Tool, e *Effect) {
	selected(t, e)
	for i, p := range e.Parts {
		label := p.Name
		if label == "" {
			label = fmt.Sprint("Part ", i+1)
		}
		t.Row(rowOf(i), label)
	}
	if t.Button("Add") {
		e.Parts = append(e.Parts, firstPart(e.In3D))
		selectPart(t, len(e.Parts)-1)
	}
	t.Field(&e.In3D)
	t.Field(&e.Layer)
}

// showPart is a panel with the fields of the selected part.
func showPart(t *script.Tool, e *Effect) {
	at := selected(t, e)
	if at < 0 {
		return
	}
	p := &e.Parts[at]
	canShape := e.In3D == t.In3D() // or else the preview is about to follow
	t.Field(&p.Name)
	t.Group("Look", func() {
		t.Field(&p.Image)
		t.Field(&p.Size)
		t.Field(&p.SizeOverLife)
		t.Field(&p.Color)
		t.Field(&p.EndColor)
		t.Field(&p.Glow)
		if canShape {
			shapeLook(t, p, e.In3D)
		}
	})
	t.Group("Amount", func() {
		t.Field(&p.AtOnce)
		t.Field(&p.PerSecond)
		t.Field(&p.Lifetime)
	})
	t.Group("Start", func() {
		t.Field(&p.Area)
		t.Field(&p.Direction)
		t.Field(&p.Spread)
		t.Field(&p.Speed)
		switch {
		case !canShape:
		case e.In3D:
			shapeStart3D(t, p)
		default:
			shapeStart(t, p)
		}
	})
	t.Group("Movement", func() {
		t.Field(&p.Slowdown)
		t.Field(&p.Gravity)
		t.Field(&p.Facing)
		t.Field(&p.Spin)
		if canShape {
			shapeMovement(t, p, e.In3D)
		}
	})
	t.FoldedGroup("More", func() {
		t.Field(&p.Randomness)
		t.Field(&p.StartAfter)
		t.Field(&p.StopAfter)
	})
}

// selected returns the place of the selected part, or -1 if there are no parts. Until the user
// has selected one it is the first, and if that one is gone, the last. Handles can be selected too.
func selected(t *script.Tool, e *Effect) int {
	last, at := len(e.Parts)-1, 0
	for _, name := range t.Selected() {
		if row, err := strconv.Atoi(string(name)); err == nil {
			if at = row; at <= last {
				return at
			}
		}
	}
	if at = min(at, last); at >= 0 {
		selectPart(t, at)
	}
	return at
}

func selectPart(t *script.Tool, at int) { t.Select(rowOf(at)) }

// rowOf returns the name of the row of a part, which is its place in the list.
func rowOf(at int) script.MarkName { return script.NewMarkName(strconv.Itoa(at)) }

// move moves the selected part in the list, if it is not at the end of that already.
func move(t *script.Tool, e *Effect, by int) {
	at := selected(t, e)
	if to := at + by; at >= 0 && to >= 0 && to < len(e.Parts) {
		e.Parts[at], e.Parts[to] = e.Parts[to], e.Parts[at]
		selectPart(t, to)
	}
}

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
			if at := selected(t, e); at >= 0 {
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
		t.Row(strconv.Itoa(i), label)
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
	t.Field(&p.Name)
	t.Field(&p.Look)
	t.Group("Amount", func() {
		t.Field(&p.Burst)
		t.Field(&p.Rate)
		t.Field(&p.Delay)
		t.Field(&p.Time)
		t.Field(&p.Life)
	})
	t.Group("Start", func() {
		t.Field(&p.Area)
		t.Field(&p.Way)
		t.Field(&p.Spread)
	})
	t.Group("Movement", func() {
		t.Field(&p.Speed)
		t.Field(&p.Drag)
		t.Field(&p.Gravity)
		t.Field(&p.Turned)
		t.Field(&p.Spin)
	})
	t.Group("Appearance", func() {
		t.Field(&p.Size)
		t.Field(&p.Scale)
		t.Field(&p.Color)
		t.Field(&p.EndColor)
		t.Field(&p.Glow)
		t.Field(&p.Vary)
	})
}

// selected returns the place of the selected part, or -1 if there are no parts. Until the user
// has selected one it is the first, and if that one is gone, the last.
func selected(t *script.Tool, e *Effect) (at int) {
	for _, name := range t.Selected() {
		at, _ = strconv.Atoi(name)
	}
	if at = min(at, len(e.Parts)-1); at >= 0 {
		selectPart(t, at)
	}
	return at
}

func selectPart(t *script.Tool, at int) { t.Select(strconv.Itoa(at)) }

// move moves the selected part in the list, if it is not at the end of that already.
func move(t *script.Tool, e *Effect, by int) {
	at := selected(t, e)
	if to := at + by; at >= 0 && to >= 0 && to < len(e.Parts) {
		e.Parts[at], e.Parts[to] = e.Parts[to], e.Parts[at]
		selectPart(t, to)
	}
}

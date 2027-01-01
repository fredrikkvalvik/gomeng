package ui

import (
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// This file has what elements of every kind need.

// elementID is what code calls an element of a window, or a gizmo, to find it again. No two in a
// window have the same one. What is inside another element has the ID of that, and a part of its
// own after it: id + "/menu".
//
//gomeng:parts
type elementID string

const noElement elementID = ""

// IsSet says if it is the ID of something.
func (id elementID) IsSet() bool { return len(id) > 0 }

// isIn says if it begins with another one, as that of what is inside an element does.
func (id elementID) isIn(other elementID) bool { return strings.HasPrefix(string(id), string(other)) }

// focusedIn returns the element that has the focus in a window. It is empty if none has it.
func focusedIn(ui *fluidui.UI) elementID { return elementID(ui.Focused()) }

func selectAll(ui *fluidui.UI, id elementID) {
	if w, ok := ui.Lookup(string(id)); ok {
		_ = ui.SetSelection(w.ID, 0, len([]rune(w.Text))) // it fails only for what is not a text field
	}
}

// bind connects an element to a value in a way FluidUI has no method for.
func bind[T any](e fluidui.Element, r fluidui.Ref[T], target fluidui.Target[T]) fluidui.Element {
	return whenShown(e, func(ui *fluidui.UI, id elementID) {
		_, _ = fluidui.Bind(ui, string(id), r, target) // it fails only if the element is gone already
	})
}

// looks is bind for how an element looks, which then is right from its first frame on. With bind, it
// is from the second one on, so what is made anew while the user looks at it would flicker. The
// first time, Apply gets no UI.
func looks[T any](e fluidui.Element, r fluidui.Ref[T], target fluidui.Target[T]) fluidui.Element {
	_ = target.Apply(nil, e.Widget, r.Get()) // what bind does again reports nothing either
	return bind(e, r, target)
}

// whenShown calls ready once, on the UI thread, when the element is on screen.
func whenShown(e fluidui.Element, ready func(ui *fluidui.UI, id elementID)) fluidui.Element {
	var once sync.Once
	return e.WithBeforeLayout(func(ui *fluidui.UI, w *fluidui.Widget) {
		once.Do(func() {
			id := elementID(w.ID)
			ui.Post(func() { ready(ui, id) })
		})
	})
}

// inFrames lets an element look in every frame of its window if it has to be painted again,
// while it is seen. A surface with an Update of its own, or an OnStep alone, makes FluidUI draw
// the window 60 times a second for ever. With this, the window rests until the user does
// something or wake is called, so what changes the element on another goroutine has to call
// that. moves says if the element needs frames by itself now; nil is never.
func inFrames(e fluidui.Element, changed func(ui *fluidui.UI) bool, moves func() bool) fluidui.Element {
	e.Widget.OnStep = func(ui *fluidui.UI, w *fluidui.Widget) bool { return ui.Visible(w.ID) && changed(ui) }
	e.Widget.OnStepPending = func() bool { return moves != nil && moves() }
	return e
}

// tips is for every tooltip. It waits, and goes away with the pointer: one that stays open takes
// the click that is meant for the button below it.
var tips = fluidui.TooltipOptions{OpenDelay: new(600 * time.Millisecond), DisableHoverableContent: true}

func iconButton(id elementID, icon lucide.Icon, name string, onClick func()) fluidui.Element {
	return fluidui.Button("").ID(string(id)).Icon(icon.Name()).AccessibleName(name).WithTooltip(name).WithTooltipOptions(tips).
		Variant(fluidui.Ghost).Size(26, rowHeight).OnClick(onClick)
}

// wideButton fills the row that it is in. A button centres its text, so this one has
// none, and what is after it in the row lies on top.
func wideButton(id elementID, name string, onClick func()) fluidui.Element {
	edge := fluidui.Px(0)
	return fluidui.Button("").ID(string(id)).AccessibleName(name).Variant(fluidui.Ghost).
		WithFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: edge, Right: edge, Top: edge, Bottom: edge}).OnClick(onClick)
}

func line() fluidui.Element {
	return fluidui.FlexRow().Height(fluidui.Px(1)).NoShrink().Background(paint(fluidui.ColorBorder))
}

// faded shows an element greyed out while a value is missing.
func faded(e fluidui.Element, missing fluidui.Ref[bool]) fluidui.Element {
	return looks(e, missing, fluidui.Target[bool]{
		Name: "faded", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, missing bool) error {
			w.Opacity = nil
			if missing {
				half := 0.5
				w.Opacity = &half
			}
			return nil
		},
	})
}

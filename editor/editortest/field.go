package editortest

import (
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Field is a value that the user can change: a field in the inspector or a cell of a table.
type Field struct {
	in     *Scope
	name   string
	target Target
	inGame func() any
}

// inspectorField finds a field in the inspector, and scrolls to it.
func (e *Editor) inspectorField(name string, inGame func() any, test func(*Field)) {
	e.t.Helper()
	panel := e.inspector()
	e.scrollTo(panel, name)
	field := named(name)
	field.find = func(e *Editor, nodes []node) (spot, string) {
		// A list next to it can have a column with that name.
		return named(name).find(e, slices.DeleteFunc(nodes, func(n node) bool { return n.Role == fluidui.AccessibilityColumnHeader }))
	}
	e.enter(name, func() { test(&Field{panel, name, field, inGame}) })
}

// inspector is the panel with the fields of what is selected.
func (e *Editor) inspector() *Scope { return e.part("Inspector", isPart) }

// scrollTo turns the wheel in a panel until all of something in it is in view.
func (e *Editor) scrollTo(panel *Scope, name string) {
	e.t.Helper()
	view := panel.nodes()[0].VisibleBounds
	for _, n := range e.ui.AccessibilityTree() {
		if n.Name == name && (n.Offscreen || n.VisibleBounds.H < n.Bounds.H) && n.Bounds.X >= view.X && n.Bounds.X < view.X+view.W && n.Role != fluidui.AccessibilityText {
			e.ui.PointerMove(view.X+view.W/2, view.Y+view.H/2)
			e.ui.Wheel(view.X+view.W/2, view.Y+view.H/2, 0, n.Bounds.Y+n.Bounds.H/2-view.Y-view.H/2)
			e.settle()
			return
		}
	}
}

// Fill puts a text in it instead of what it has, and presses Enter.
func (f *Field) Fill(text string) {
	f.in.e.t.Helper()
	f.in.Fill(f.target, text)
}

// Choose picks one of its choices, or None for nothing if it refers to something.
func (f *Field) Choose(choice string) {
	f.in.e.t.Helper()
	f.in.Choose(f.target, choice)
}

// Pick chooses something in the menu of a right click, such as Clear.
func (f *Field) Pick(item string) {
	f.in.e.t.Helper()
	f.in.RightClick(f.target)
	f.in.e.Click(item)
}

// Click clicks in it, to type there.
func (f *Field) Click() {
	f.in.e.t.Helper()
	f.in.Click(f.target)
}

// Hold presses on it, and keeps the button down for as long as the test runs.
func (f *Field) Hold(test func(*Drag)) {
	f.in.e.t.Helper()
	f.in.Hold(f.target, test)
}

// DragBy drags it sideways, by points on the screen. The first 3 only make it a drag.
func (f *Field) DragBy(right float64) {
	f.in.e.t.Helper()
	f.in.Drag(f.target, f.By(right))
}

// By is where the pointer is after moving sideways from its middle.
func (f *Field) By(right float64) Target {
	at := Beside(f.target, right, 0)
	return Target{text: at.text, find: func(e *Editor, _ []node) (spot, string) {
		nodes, away := f.in.inside()
		if away != "" {
			return spot{}, away
		}
		return at.find(e, nodes)
	}}
}

// DoubleClick opens a cell to type in it, or changes it if it is a switch.
func (f *Field) DoubleClick() {
	f.in.e.t.Helper()
	f.in.DoubleClick(f.target)
}

// Button clicks a button that belongs to it, by the first part of its name: "Go to" for the
// button Go to Next of the field Next.
func (f *Field) Button(name string) {
	f.in.e.t.Helper()
	f.in.Click(name + " " + f.name)
}

// Value returns what the user sees in it: its text, or "on" or "off".
func (f *Field) Value() string {
	f.in.e.t.Helper()
	return f.in.Value(f.target)
}

// InGame returns the value that the game has: a bool, int, float64 or string, or nil if data
// does not set it. What refers to an entity has its ID. A list in a component is what the
// engine has, and any other list or struct is an api.Value.
func (f *Field) InGame() any {
	f.in.e.t.Helper()
	return f.inGame()
}

// Comment returns what the user reads while the pointer is on its name, or nothing.
func (f *Field) Comment() string {
	f.in.e.t.Helper()
	return f.in.Tooltip(Label(f.name))
}

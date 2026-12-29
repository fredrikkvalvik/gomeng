package editortest

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// step notes what the test does, for when it fails.
func (e *Editor) step(format string, args ...any) {
	e.steps = append(e.steps, fmt.Sprintf(format, args...))
}

// Click clicks on a target. Keys such as "shift" can be held.
func (e *Editor) Click(target any, held ...string) {
	e.t.Helper()
	e.step("click %s", targetOf(target).text)
	e.press(e.reach(target), held)
	time.Sleep(clickTime)
	e.settle()
}

// DoubleClick clicks twice, quickly.
func (e *Editor) DoubleClick(target any) {
	e.t.Helper()
	e.step("double click %s", targetOf(target).text)
	at := e.reach(target)
	e.press(at, nil)
	e.press(at, nil)
	time.Sleep(clickTime)
	e.settle()
}

func (e *Editor) press(at spot, held []string) {
	e.t.Helper()
	if at.at.VisibleBounds == (fluidui.Rect{}) {
		e.chooseInMenu(*at.at)
		return
	}
	modifiers := e.modifiers(held)
	e.ui.PointerMove(at.x, at.y)
	e.frame()
	e.ui.PointerDownWithModifiers(at.x, at.y, modifiers)
	e.frame()
	e.ui.PointerUp(at.x, at.y)
	e.frame()
}

// RightClick opens the menu of a target.
func (e *Editor) RightClick(target any) {
	e.t.Helper()
	e.step("right click %s", targetOf(target).text)
	at := e.reach(target)
	e.ui.PointerMove(at.x, at.y)
	e.ui.SecondaryPointerDown(at.x, at.y)
	e.frame()
	e.ui.SecondaryPointerUp(at.x, at.y)
	e.noteMenu()
	e.settle()
}

// Drag drags one target to another.
func (e *Editor) Drag(from, to any, held ...string) {
	e.t.Helper()
	e.Hold(from, held...).To(to).Release()
}

// Drag is one that is not over.
type Drag struct {
	e    *Editor
	x, y float64
	from string
}

// Hold presses on a target and keeps the button down.
func (e *Editor) Hold(target any, held ...string) *Drag {
	e.t.Helper()
	d := &Drag{e: e, from: targetOf(target).text}
	e.step("hold %s", d.from)
	at := e.reach(target)
	d.x, d.y = at.x, at.y
	e.ui.PointerMove(d.x, d.y)
	e.settle()
	e.ui.PointerDownWithModifiers(d.x, d.y, e.modifiers(held))
	e.settle()
	return d
}

// To moves what is held over a target.
func (d *Drag) To(target any) *Drag {
	d.e.t.Helper()
	d.e.step("move to %s", targetOf(target).text)
	const steps = 4 // one large jump is not a drag that a hand can make
	to, fromX, fromY := d.e.reach(target), d.x, d.y
	for i := 1.0; i <= steps; i++ {
		d.x, d.y = fromX+(to.x-fromX)*i/steps, fromY+(to.y-fromY)*i/steps
		d.e.ui.PointerMove(d.x, d.y)
		d.e.frame()
	}
	d.e.settle()
	return d
}

// Release lets go of the button.
func (d *Drag) Release() {
	d.e.t.Helper()
	d.e.step("release")
	d.e.ui.PointerUp(d.x, d.y)
	time.Sleep(clickTime)
	d.e.settle()
}

// Scroll turns the wheel over a target: down in a list, or closer in a scene if up.
func (e *Editor) Scroll(target any, down float64) {
	e.t.Helper()
	e.step("scroll %s by %v", targetOf(target).text, down)
	at := e.reach(target)
	e.ui.PointerMove(at.x, at.y)
	e.ui.Wheel(at.x, at.y, 0, down)
	e.settle()
}

// Type types text where the focus is.
func (e *Editor) Type(text string) {
	e.t.Helper()
	e.step("type %q", text)
	if _, ok := e.focusedField(); !ok {
		e.t.Fatalf("type %q: nothing that has the focus takes text", text)
	}
	e.ui.TextInput(text)
	e.settle()
}

// longKeys are the keys that tests press, besides those with one character.
var longKeys = []fluidui.Key{
	fluidui.KeyTab, fluidui.KeyEnter, fluidui.KeySpace, fluidui.KeyEscape, fluidui.KeyBackspace, fluidui.KeyDelete,
	fluidui.KeyLeft, fluidui.KeyRight, fluidui.KeyUp, fluidui.KeyDown, fluidui.KeyHome, fluidui.KeyEnd,
	fluidui.KeyPageUp, fluidui.KeyPageDown, fluidui.KeyMinus, fluidui.KeyEqual, fluidui.KeyF2,
}

// Press presses a key, with others held: "enter", "shift+tab", "cmd+z". On Linux and Windows
// cmd is Ctrl, as it is in the editor.
func (e *Editor) Press(keys string) {
	e.t.Helper()
	e.step("press %s", keys)
	e.key(keys)
	e.settle()
}

func (e *Editor) key(keys string) {
	e.t.Helper()
	parts := strings.Split(keys, "+")
	key, held := parts[len(parts)-1], parts[:len(parts)-1]
	modifiers := e.modifiers(held)
	if len(key) > 1 && !slices.Contains(longKeys, fluidui.Key(key)) {
		e.t.Fatalf("%q is not a key", key)
	}
	if err := e.ui.KeyDownWithModifiers(fluidui.Key(key), modifiers); err != nil {
		e.t.Fatalf("press %s: %v", keys, err)
	}
	e.ui.KeyUpWithModifiers(fluidui.Key(key), modifiers)
}

func (e *Editor) modifiers(held []string) (m fluidui.Modifiers) {
	e.t.Helper()
	for _, key := range held {
		switch key {
		case "shift":
			m.Shift = true
		case "alt":
			m.Alt = true
		case "ctrl":
			m.Control = true
		case "cmd":
			m.Meta, m.Control = runtime.GOOS == "darwin", runtime.GOOS != "darwin"
		default:
			e.t.Fatalf("%q is not a key that can be held", key)
		}
	}
	return m
}

// Fill puts a text in a field or a cell instead of what it has, and presses Enter.
func (e *Editor) Fill(target any, text string) {
	e.t.Helper()
	e.step("fill %s with %q", targetOf(target).text, text)
	at := e.reach(target)
	e.press(at, nil)
	if at.at != nil && at.at.Role == fluidui.AccessibilityCell {
		e.press(at, nil) // a cell opens with a double click
	}
	time.Sleep(clickTime)
	e.settle()
	if _, ok := e.focusedField(); !ok {
		e.t.Fatalf("fill %s: it does not take text", targetOf(target).text)
	}
	e.key("cmd+a")
	if text == "" {
		e.key("backspace")
	}
	e.ui.TextInput(text)
	e.frame()
	e.key("enter")
	e.settle()
}

func (e *Editor) focusedField() (node, bool) {
	nodes := e.inView()
	at := slices.IndexFunc(nodes, func(n node) bool { return n.Focused && n.Text != nil && !n.Text.ReadOnly })
	if at < 0 {
		return node{}, false
	}
	return nodes[at], true
}

// Choose opens a list of choices and picks one.
func (e *Editor) Choose(target any, choice string) {
	e.t.Helper()
	e.step("choose %q for %s", choice, targetOf(target).text)
	e.press(e.reach(target), nil)
	time.Sleep(clickTime)
	e.settle()
	e.press(e.reach(choice), nil)
	time.Sleep(clickTime)
	e.settle()
}

// Value returns the text of a field, or "on" or "off" for a switch.
func (e *Editor) Value(target any) string {
	e.t.Helper()
	at := e.find(target).at
	switch {
	case at.Checked == fluidui.AccessibilityTrue:
		return "on"
	case at.Checked == fluidui.AccessibilityFalse:
		return "off"
	case at.Role == fluidui.AccessibilityCell:
		return at.Name
	case at.Text == nil && at.ValueText == "":
		e.t.Fatalf("%s has no value", targetOf(target).text)
	}
	return textOf(*at)
}

// Column returns what is in a column of the table in view, from top to bottom.
func (e *Editor) Column(title string) (cells []string) {
	e.t.Helper()
	nodes := e.inView()
	header := slices.IndexFunc(nodes, func(n node) bool { return n.Role == fluidui.AccessibilityColumnHeader && n.Name == title })
	if header < 0 {
		e.t.Fatalf("no table in view has a column %q", title)
	}
	for _, n := range nodes {
		if n.Role == fluidui.AccessibilityCell && n.ColumnIndex == nodes[header].ColumnIndex {
			cells = append(cells, n.Name)
		}
	}
	return cells
}

// Sees says if a target is in view. Unlike an action, it also takes a part of a text, so that
// a test need not repeat a whole message.
func (e *Editor) Sees(target any) bool {
	e.t.Helper()
	nodes := e.inView()
	if text, ok := target.(string); ok {
		return slices.ContainsFunc(nodes, func(n node) bool {
			return n.Modal && strings.Contains(n.Description, text) || !isPart(n) && (strings.Contains(n.Name, text) || strings.Contains(textOf(n), text)) || isPart(n) && n.Name == text
		})
	}
	_, problem := targetOf(target).find(e, nodes)
	return problem == ""
}

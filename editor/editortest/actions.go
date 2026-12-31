package editortest

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// step notes what the user does, for when the test fails. The window that the user is in
// draws for it.
func (e *Editor) step(format string, args ...any) {
	e.note(format, args...)
	if e.at != nil {
		e.at.due = afterNews
	}
}

// note is step for what is not done in the window.
func (e *Editor) note(format string, args ...any) {
	e.steps = append(e.steps, strings.Repeat("  ", len(e.path))+fmt.Sprintf(format, args...))
}

// Click clicks on a target. Keys such as "shift" can be held.
func (s *Scope) Click(target any, held ...string) {
	e := s.e
	e.t.Helper()
	e.step("click %s", targetOf(target).text)
	e.press(s.reach(target), held)
	time.Sleep(clickTime)
	e.settle()
}

// DoubleClick clicks twice, quickly.
func (s *Scope) DoubleClick(target any) {
	e := s.e
	e.t.Helper()
	e.step("double click %s", targetOf(target).text)
	at := s.reach(target)
	e.press(at, nil)
	e.press(at, nil)
	time.Sleep(clickTime)
	e.settle()
}

func (e *Editor) press(at spot, held []string) {
	e.t.Helper()
	modifiers := e.modifiers(held)
	e.ui.PointerMove(at.x, at.y)
	e.frame()
	e.ui.PointerDownWithModifiers(at.x, at.y, modifiers)
	e.frame()
	e.ui.PointerUp(at.x, at.y)
	e.frame()
}

// RightClick opens the menu of a target.
func (s *Scope) RightClick(target any) {
	e := s.e
	e.t.Helper()
	e.step("right click %s", targetOf(target).text)
	at := s.reach(target)
	e.ui.PointerMove(at.x, at.y)
	e.ui.SecondaryPointerDown(at.x, at.y)
	e.frame()
	e.ui.SecondaryPointerUp(at.x, at.y)
	e.settle()
}

// Drag drags one target to another.
func (s *Scope) Drag(from, to any, held ...string) {
	s.e.t.Helper()
	end := fixed(targetOf(to).text, s.reach(to)) // before the press, which can change what is there
	s.Hold(from, func(d *Drag) { d.To(end) }, held...)
}

// Drag is one that is not over.
type Drag struct {
	in   *Scope
	x, y float64
}

// Hold presses on a target, and keeps the button down for as long as the test runs.
func (s *Scope) Hold(target any, test func(*Drag), held ...string) {
	e := s.e
	e.t.Helper()
	text := targetOf(target).text
	e.step("hold %s", text)
	at := s.reach(target)
	d := &Drag{s, at.x, at.y}
	e.ui.PointerMove(d.x, d.y)
	e.settle()
	e.ui.PointerDownWithModifiers(d.x, d.y, e.modifiers(held))
	e.settle()
	e.enter("holding "+text, func() { test(d) })
	e.step("release")
	e.ui.PointerUp(d.x, d.y)
	time.Sleep(clickTime)
	e.settle()
}

// To moves what is held over a target, anywhere in the window.
func (d *Drag) To(target any) {
	e := d.in.e
	e.t.Helper()
	e.step("move to %s", targetOf(target).text)
	const steps = 4 // one large jump is not a drag that a hand can make
	to, fromX, fromY := e.reach(target), d.x, d.y
	for i := 1.0; i <= steps; i++ {
		d.x, d.y = fromX+(to.x-fromX)*i/steps, fromY+(to.y-fromY)*i/steps
		e.ui.PointerMove(d.x, d.y)
		e.frame()
	}
	e.settle()
}

// PointAt moves the pointer to a target, with no button held.
func (s *Scope) PointAt(target any) {
	e := s.e
	e.t.Helper()
	e.step("point at %s", targetOf(target).text)
	at := s.reach(target)
	e.ui.PointerMove(at.x, at.y)
	e.settle()
}

// Scroll turns the wheel over a target: down in a list, or closer in a scene if up.
func (s *Scope) Scroll(target any, down float64, held ...string) {
	e := s.e
	e.t.Helper()
	e.step("scroll %s by %v", targetOf(target).text, down)
	at := s.reach(target)
	e.ui.PointerMove(at.x, at.y)
	e.ui.HandleScroll(fluidui.ScrollInput{X: at.x, Y: at.y, DeltaY: down, Modifiers: e.modifiers(held)})
	e.settle()
}

// Swipe moves two fingers on a trackpad.
func (s *Scope) Swipe(target any, right, down float64, held ...string) {
	e := s.e
	e.t.Helper()
	e.step("swipe on %s by %v, %v", targetOf(target).text, right, down)
	at := s.reach(target)
	e.ui.PointerMove(at.x, at.y)
	e.ui.HandleScroll(fluidui.ScrollInput{X: at.x, Y: at.y, DeltaX: right, DeltaY: down, Precise: true, Modifiers: e.modifiers(held)})
	e.settle()
}

// Pinch moves two fingers on a trackpad apart, which makes things larger by a factor.
func (s *Scope) Pinch(target any, factor float64) {
	e := s.e
	e.t.Helper()
	e.step("pinch on %s by %v", targetOf(target).text, factor)
	at := s.reach(target)
	if !e.ui.Pinch(at.x, at.y, factor) {
		e.fail("pinch on %s: nothing there gets larger", targetOf(target).text)
	}
	e.settle()
}

// Type types text where the focus is.
func (e *Editor) Type(text string) {
	e.t.Helper()
	e.step("type %q", text)
	e.needFront()
	if _, ok := e.focusedField(); !ok {
		e.fail("type %q: nothing that has the focus takes text", text)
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
	e.needFront()
	e.key(keys)
	e.settle()
}

// Command chooses an item of the menu bar, which is outside the window.
func (e *Editor) Command(label string) {
	e.t.Helper()
	e.step("choose %q in the menu bar", label)
	e.needFront()
	if !e.editor.Command(label) {
		e.fail("the menu bar has no %q", label)
	}
	e.settle()
}

// Holding keeps a key down for as long as the test runs.
func (e *Editor) Holding(key string, test func()) {
	e.t.Helper()
	e.step("hold the key %s", key)
	e.needFront()
	of := e.keyOf(key)
	e.ui.KeyDown(of, false)
	e.settle()
	e.enter("holding the key "+key, test)
	e.ui.KeyUp(of, false)
	e.settle()
}

func (e *Editor) keyOf(name string) fluidui.Key {
	e.t.Helper()
	if len(name) > 1 && !slices.Contains(longKeys, fluidui.Key(name)) {
		e.fail("%q is not a key", name)
	}
	return fluidui.Key(name)
}

func (e *Editor) key(keys string) {
	e.t.Helper()
	parts := strings.Split(keys, "+")
	key, held := e.keyOf(parts[len(parts)-1]), parts[:len(parts)-1]
	modifiers := e.modifiers(held)
	if err := e.ui.KeyDownWithModifiers(key, modifiers); err != nil {
		e.fail("press %s: %v", keys, err)
	}
	if len(key) == 1 && len(held) == 0 {
		e.ui.TextInput(string(key)) // as a keyboard does
	}
	e.ui.KeyUpWithModifiers(key, modifiers)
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
			m.Meta, m.Control = e.system == "darwin", e.system != "darwin"
		default:
			e.fail("%q is not a key that can be held", key)
		}
	}
	return m
}

// Fill puts a text in a field or a cell instead of what it has, and presses Enter.
func (s *Scope) Fill(target any, text string) {
	e := s.e
	e.t.Helper()
	e.step("fill %s with %q", targetOf(target).text, text)
	at := s.reach(target)
	e.press(at, nil)
	if at.at != nil && at.at.Role == fluidui.AccessibilityCell {
		e.press(at, nil) // a cell opens with a double click
	}
	time.Sleep(clickTime)
	e.settle()
	if _, ok := e.focusedField(); !ok {
		e.fail("fill %s: it does not take text", targetOf(target).text)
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

// Focus returns the name of what has the focus, or nothing.
func (e *Editor) Focus() string {
	nodes := e.inView()
	if at := slices.IndexFunc(nodes, func(n node) bool { return n.Focused }); at >= 0 {
		return nodes[at].Name
	}
	return ""
}

// IsSelected says if a row of a list or tree is the selected one.
func (s *Scope) IsSelected(target any) bool {
	s.e.t.Helper()
	return s.find(target).at.Selected == fluidui.AccessibilityTrue
}

// IsTyping says if what has the focus takes text.
func (e *Editor) IsTyping() bool {
	_, is := e.focusedField()
	return is
}

func (e *Editor) focusedField() (node, bool) {
	nodes := e.inView()
	at := slices.IndexFunc(nodes, func(n node) bool { return n.Focused && n.Text != nil && !n.Text.ReadOnly })
	if at < 0 {
		return node{}, false
	}
	return nodes[at], true
}

// Choose opens a list of choices, or a dialog with them, and picks one. In a dialog, None is
// the choice of nothing. A cell opens with a double click.
func (s *Scope) Choose(target any, choice string) {
	e := s.e
	e.t.Helper()
	e.step("choose %q for %s", choice, targetOf(target).text)
	at := s.reach(target)
	e.press(at, nil)
	if at.at != nil && at.at.Role == fluidui.AccessibilityCell {
		e.press(at, nil)
	}
	time.Sleep(clickTime)
	e.settle()
	if _, isDialog := e.dialog(); isDialog && !e.Sees(named(choice)) {
		if _, searches := e.focusedField(); searches {
			// It is in a folder, or too far down. A search does not look at the ending of a file.
			e.ui.TextInput(strings.TrimSuffix(choice, path.Ext(choice)))
			e.settle()
		}
	}
	e.press(e.reach(choice), nil)
	time.Sleep(clickTime)
	e.settle()
}

// dialog returns the node of the open dialog, if there is one.
func (e *Editor) dialog() (node, bool) {
	nodes := e.inView()
	at := slices.IndexFunc(nodes, func(n node) bool { return n.Modal })
	if at < 0 {
		return node{}, false
	}
	return nodes[at], true
}

// Value returns the text of a field, or "on" or "off" for a switch or a button that stays down.
func (s *Scope) Value(target any) string {
	e := s.e
	e.t.Helper()
	at := s.find(target).at
	switch {
	case at.Checked == fluidui.AccessibilityTrue, at.Pressed == fluidui.AccessibilityTrue:
		return "on"
	case at.Checked == fluidui.AccessibilityFalse, at.Pressed == fluidui.AccessibilityFalse:
		return "off"
	case at.Role == fluidui.AccessibilityCell:
		return at.Name
	case at.Text == nil && at.ValueText == "":
		e.fail("%s has no value", targetOf(target).text)
	}
	return textOf(*at)
}

// Hint returns the faint text in an empty field.
func (s *Scope) Hint(target any) string {
	s.e.t.Helper()
	return s.find(target).at.Placeholder
}

// Tooltip rests the pointer on a target, and returns what the editor says about it then, or nothing.
func (s *Scope) Tooltip(target any) string {
	e := s.e
	e.t.Helper()
	e.step("take the pointer away")
	e.ui.PointerMove(0, 0)
	e.Wait(2 * time.Second) // or a tooltip that was just there makes the next one come at once
	e.frame()               // a window knows the time from its last frame, and the pointer moves in one
	s.PointAt(target)
	at, ok := e.ui.Lookup(e.ui.Hovered())
	if !ok || at.Tooltip == "" {
		return ""
	}
	e.ui.AnimationTime++
	if !e.ui.StepTooltips() {
		e.fail("the tooltip of %s did not wait, or never came", targetOf(target).text)
	}
	return at.Tooltip
}

// Description returns what a screen reader says about a target after its name.
func (s *Scope) Description(target any) string {
	s.e.t.Helper()
	return s.find(target).at.Description
}

// IsDisabled says if the user cannot use a control now.
func (s *Scope) IsDisabled(target any) bool {
	s.e.t.Helper()
	return s.find(target).at.Disabled
}

// Sees says if a target is in view. Unlike an action, it also takes a part of a text, so that
// a test need not repeat a whole message.
func (s *Scope) Sees(target any) bool {
	e := s.e
	e.t.Helper()
	nodes, away := s.inside()
	if away != "" {
		return false
	}
	if text, ok := target.(string); ok {
		return slices.ContainsFunc(nodes, func(n node) bool {
			return n.Modal && strings.Contains(n.Description, text) || !isPart(n) && (strings.Contains(n.Name, text) || strings.Contains(textOf(n), text)) || isPart(n) && n.Name == text
		})
	}
	_, problem := targetOf(target).find(e, nodes)
	return problem == ""
}

package editortest

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Scope is a part of the window. Names are only looked up in it, and everything that a user
// can do anywhere, a test can do in it: see actions.go.
//
// The methods that go into a smaller scope take a function, and there must be exactly one of
// what they are asked for. A kind of thing with operations of its own, such as an Entity, is a
// type with a Scope and those operations, in a file of its own.
type Scope struct {
	e      *Editor
	inside func() ([]node, string) // what is in view in it, or why it is not there
}

// enter runs a test's function for a scope. What fails in it says where it was.
func (e *Editor) enter(name string, test func()) {
	e.t.Helper()
	e.step("in %s:", name)
	e.path = append(e.path, name)
	defer func() { e.path = e.path[:len(e.path)-1] }()
	test()
}

// fail ends the test.
func (e *Editor) fail(format string, args ...any) {
	e.t.Helper()
	where := ""
	if len(e.path) > 0 {
		where = strings.Join(e.path, " > ") + ": "
	}
	e.t.Fatal(where + fmt.Sprintf(format, args...))
}

// Panel is a panel by its title: Project, Inspector, Files, Log, or the name of a table.
func (e *Editor) Panel(title string, test func(panel *Scope)) {
	e.t.Helper()
	panel := e.part(title, func(n node) bool {
		// A list can have the name of a panel, but only that has a button with it.
		return n.Role == fluidui.AccessibilityGroup && (e.hasTitle(n) || !slices.ContainsFunc(e.inView(), func(other node) bool { return other.Name == title && e.hasTitle(other) }))
	})
	e.enter(title, func() {
		e.t.Helper()
		panel.nodes() // it must be there, also if the test does nothing with it
		test(panel)
	})
}

// hasTitle says if a group is a panel, whose title is a button.
func (e *Editor) hasTitle(group node) bool {
	nodes := e.inView()
	return group.Role == fluidui.AccessibilityGroup && slices.ContainsFunc(nodes, func(n node) bool {
		return n.Role == fluidui.AccessibilityButton && n.Name == group.Name && isIn(nodes, n, group.ID)
	})
}

// Size returns how large the scope is, in points.
func (s *Scope) Size() (width, height float64) {
	s.e.t.Helper()
	at := s.nodes()[0].VisibleBounds
	return at.W, at.H
}

// Remade counts what a test makes the editor make again or anew in the scope, of all that is
// in view after it. What only shows another value is still the same.
func (s *Scope) Remade(test func()) (count int) {
	s.e.t.Helper()
	before := s.nodes()
	test()
	for _, n := range s.nodes() {
		if !slices.ContainsFunc(before, func(was node) bool { return was.ID == n.ID }) {
			count++
		}
	}
	return count
}

// StretchPanel drags the edge between a panel and the middle, to make it larger by a number of
// points.
func (e *Editor) StretchPanel(title string, by float64) {
	e.t.Helper()
	e.Panel(title, func(panel *Scope) {
		e.t.Helper()
		b := panel.nodes()[0].Bounds
		// There is a line of a point between them, which is what the user takes.
		edge, to := spot{x: b.X - 0.5, y: b.Y + b.H/2}, spot{x: b.X - 0.5 - by, y: b.Y + b.H/2} // on the right
		switch {
		case b.X == 0:
			edge.x, to.x = b.W+0.5, b.W+0.5+by
		case b.X+b.W < e.at.width(): // below
			edge, to = spot{x: b.X + b.W/2, y: b.Y - 0.5}, spot{x: b.X + b.W/2, y: b.Y - 0.5 - by}
		}
		e.Drag(fixed("the edge of "+title, edge), fixed("another size", to))
	})
}

// Dialog is the open dialog, by its title. The test must answer it.
func (e *Editor) Dialog(title string, test func(dialog *Scope)) {
	e.t.Helper()
	dialog := e.part(title, func(n node) bool { return n.Modal })
	e.enter(title, func() {
		e.t.Helper()
		dialog.nodes()
		test(dialog)
		if _, gone := dialog.inside(); gone == "" {
			e.fail("the dialog is still open")
		}
	})
}

// part returns the scope of what is in a node, and the node.
func (e *Editor) part(name string, is func(node) bool) *Scope {
	return &Scope{e: e, inside: func() ([]node, string) {
		nodes := e.inView()
		var parts []node
		for _, n := range nodes {
			if n.Name == name && is(n) {
				parts = append(parts, n)
			}
		}
		if len(parts) != 1 {
			return nil, fmt.Sprintf("%d parts of the window in view are named %q", len(parts), name)
		}
		return slices.DeleteFunc(nodes, func(n node) bool {
			// The items of a menu are on top of everything.
			return n.ID != parts[0].ID && !isIn(nodes, n, parts[0].ID) && !isMenuItem(n)
		}), ""
	}}
}

func isIn(nodes []node, n node, parent fluidui.AccessibilityID) bool {
	for n.Parent != parent {
		at := slices.IndexFunc(nodes, func(other node) bool { return other.ID == n.Parent })
		if at < 0 || n.Parent == 0 {
			return false
		}
		n = nodes[at]
	}
	return true
}

func isPart(n node) bool { return n.Role == fluidui.AccessibilityGroup || n.Modal }

// nodes returns what is in view in the scope, or ends the test if it is not there.
func (s *Scope) nodes() []node {
	s.e.t.Helper()
	nodes, problem := s.inside()
	if problem != "" {
		s.e.fail("%s", problem)
	}
	return nodes
}

// find returns where a target is, or ends the test.
func (s *Scope) find(target any) spot {
	s.e.t.Helper()
	of := targetOf(target)
	found, problem := of.find(s.e, s.nodes())
	if problem != "" {
		s.e.fail("%s: %s", of.text, problem)
	}
	return found
}

// reach returns where a target is that the user is about to use, or ends the test. That gives
// its window the focus.
func (s *Scope) reach(target any) spot {
	s.e.t.Helper()
	s.e.at.Focus()
	if name, ok := target.(string); ok {
		s.e.scrollMenuTo(name)
	}
	at := s.find(target)
	if at.at.Disabled {
		s.e.fail("%s: it is disabled", targetOf(target).text)
	}
	return at
}

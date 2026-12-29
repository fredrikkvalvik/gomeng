package editortest

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Target is something on the screen. Where a method takes a target, it can also be a string:
// the whole name of something, which only one thing in view may have.
type Target struct {
	text string // how the test says it
	find func(*Editor, []node) (spot, string)
}

// spot is where a target is in the window, and what is there if it is a node.
type spot struct {
	x, y float64
	at   *node
}

type node = fluidui.AccessibilityNode

// In is a target in a part of the window: a panel, by its title, or a dialog.
func In(part string, target any) Target {
	of := targetOf(target)
	return Target{text: fmt.Sprintf("%s in %s", of.text, part), find: func(e *Editor, nodes []node) (spot, string) {
		var inside []node
		found := 0
		for _, n := range nodes {
			if n.Name != part || !isPart(n) {
				continue
			}
			found++
			for _, other := range nodes {
				if isIn(nodes, other, n.ID) {
					inside = append(inside, other)
				}
			}
		}
		if found != 1 {
			return spot{}, fmt.Sprintf("%d parts of the window are named %q", found, part)
		}
		return of.find(e, inside)
	}}
}

func isPart(n node) bool { return n.Role == fluidui.AccessibilityGroup || n.Modal }

func isIn(nodes []node, n node, parent fluidui.AccessibilityID) bool {
	for n.Parent != parent {
		at := slices.IndexFunc(nodes, func(other node) bool { return other.ID == n.Parent })
		if at < 0 {
			return false
		}
		n = nodes[at]
	}
	return true
}

// Cell is a cell of a table, by what is in the first column of its row, and the title of its
// column.
func Cell(row, column string) Target {
	return Target{text: fmt.Sprintf("the cell %s of %s", column, row), find: func(_ *Editor, nodes []node) (spot, string) {
		var titles, keys []node
		for _, n := range nodes {
			switch {
			case n.Role == fluidui.AccessibilityColumnHeader && n.Name == column:
				titles = append(titles, n)
			case n.Role == fluidui.AccessibilityCell && n.ColumnIndex == firstColumn && n.Name == row:
				keys = append(keys, n)
			}
		}
		if len(titles) != 1 || len(keys) != 1 {
			return spot{}, fmt.Sprintf("%d columns have the title %q, and %d rows begin with %q", len(titles), column, len(keys), row)
		}
		for _, n := range nodes {
			if n.Role == fluidui.AccessibilityCell && n.RowIndex == keys[0].RowIndex && n.ColumnIndex == titles[0].ColumnIndex {
				return middleOf(n)
			}
		}
		return spot{}, "the cell is out of view"
	}}
}

const firstColumn = 0

// At is a place in the scene, as positions in it count.
func At(x, y float64) Target {
	return Target{text: fmt.Sprintf("%v, %v in the scene", x, y), find: func(e *Editor, nodes []node) (spot, string) {
		scene, problem := named("Scene").find(e, nodes)
		if problem != "" {
			return spot{}, problem
		}
		at, ok := e.Game.inPicture(api.Vec2{X: x, Y: y})
		if !ok {
			return spot{}, "the editor does not show the scene"
		}
		b := scene.at.Bounds
		if at.X < 0 || at.Y < 0 || at.X >= b.W || at.Y >= b.H {
			return spot{}, "that is outside the picture"
		}
		return spot{b.X + at.X, b.Y + at.Y, scene.at}, ""
	}}
}

// Point is a place on a target, from its top left corner. It is for pictures, such as a sheet of
// tiles, where nothing else has a name.
func Point(target any, x, y float64) Target {
	of := targetOf(target)
	return Target{text: fmt.Sprintf("%v, %v on %s", x, y, of.text), find: func(e *Editor, nodes []node) (spot, string) {
		found, problem := of.find(e, nodes)
		if problem != "" {
			return spot{}, problem
		}
		b := found.at.VisibleBounds
		if x < 0 || y < 0 || x >= b.W || y >= b.H {
			return spot{}, fmt.Sprintf("it is only %.0f by %.0f", b.W, b.H)
		}
		found.x, found.y = b.X+x, b.Y+y
		return found, ""
	}}
}

// Before is where to drop something so that it comes before a target in a list.
func Before(target any) Target {
	of := targetOf(target)
	return Target{text: "before " + of.text, find: func(e *Editor, nodes []node) (spot, string) {
		found, problem := of.find(e, nodes)
		if problem == "" && found.at != nil {
			found.y = found.at.VisibleBounds.Y + 2
		}
		return found, problem
	}}
}

func targetOf(target any) Target {
	switch target := target.(type) {
	case Target:
		return target
	case string:
		return named(target)
	}
	panic(fmt.Sprintf("a target is a string or a Target, not %T", target))
}

// named finds something by its name. An open menu is on top, so then only its items count.
// What just shows a text, such as the label of a field, counts if there is nothing else.
func named(name string) Target {
	return Target{text: fmt.Sprintf("%q", name), find: func(e *Editor, nodes []node) (spot, string) {
		menu := slices.ContainsFunc(e.inView(), isMenuItem)
		var controls, texts []node
		for _, n := range nodes {
			switch {
			case n.Name != name || isPart(n) || menu && !isMenuItem(n):
			case n.Role == fluidui.AccessibilityText || n.Role == fluidui.AccessibilityImage:
				texts = append(texts, n)
			default:
				controls = append(controls, n)
			}
		}
		found := controls
		if len(found) == 0 {
			found = texts
		}
		switch len(found) {
		case 0:
			if menu {
				return spot{}, "nothing in the open menu has that name"
			}
			return spot{}, "nothing in view has that name"
		case 1:
			return middleOf(found[0])
		}
		var roles []string
		for _, n := range found {
			roles = append(roles, fmt.Sprintf("a %s at %.0f, %.0f", n.Role, n.Bounds.X, n.Bounds.Y))
		}
		return spot{}, fmt.Sprintf("%d things have that name: %s. Say which with In", len(found), strings.Join(roles, ", "))
	}}
}

func isMenuItem(n node) bool {
	return slices.Contains([]fluidui.AccessibilityRole{fluidui.AccessibilityMenuItem, fluidui.AccessibilityMenuItemCheckbox, fluidui.AccessibilityMenuItemRadio}, n.Role)
}

func middleOf(n node) (spot, string) {
	b := n.VisibleBounds
	return spot{b.X + b.W/2, b.Y + b.H/2, &n}, ""
}

// inView returns everything that the user can see.
func (e *Editor) inView() []node {
	nodes := slices.DeleteFunc(e.ui.AccessibilityTree(), func(n node) bool {
		return n.Offscreen || n.VisibleBounds.W <= 0 || n.VisibleBounds.H <= 0
	})
	for i, n := range nodes {
		if w, ok := e.ui.Lookup(n.WidgetID); ok && n.Modal && n.Description == "" {
			nodes[i].Description = w.Content // FluidUI shows it, but leaves it out of the tree
		}
	}
	if menu := e.openMenu(); menu != nil {
		nodes = append(nodes, menuItems(menu)...)
	}
	return nodes
}

// reach returns where a target is that the user is about to use, or ends the test.
func (e *Editor) reach(target any) spot {
	e.t.Helper()
	at := e.find(target)
	if at.at.Disabled {
		e.t.Fatalf("%s: it is disabled", targetOf(target).text)
	}
	return at
}

// find returns where a target is, or ends the test.
func (e *Editor) find(target any) spot {
	e.t.Helper()
	of := targetOf(target)
	found, problem := of.find(e, e.inView())
	if problem != "" {
		e.t.Fatalf("%s: %s", of.text, problem)
	}
	return found
}

// outline is what is in view, for people.
func (e *Editor) outline() string {
	var out strings.Builder
	nodes := e.inView()
	depth := map[fluidui.AccessibilityID]int{}
	for i, n := range nodes {
		value := textOf(n)
		said := n.Name != "" || value != "" || n.Role != fluidui.AccessibilityGroup && n.Role != fluidui.AccessibilityText
		if n.Role == fluidui.AccessibilityText && i > 0 && slices.ContainsFunc(nodes[max(0, i-3):min(len(nodes), i+3)], func(other node) bool {
			return other.Name == n.Name && other.Role != n.Role
		}) {
			said = false // it is the label of what is next to it
		}
		depth[n.ID] = depth[n.Parent]
		if !said {
			continue
		}
		depth[n.ID]++
		fmt.Fprintf(&out, "  %s%s %q", strings.Repeat("  ", depth[n.ID]-1+max(0, n.Level-1)), n.Role, n.Name)
		if value != "" {
			fmt.Fprintf(&out, " = %q", value)
		}
		if value == "" && n.Placeholder != "" && n.Placeholder != n.Name {
			fmt.Fprintf(&out, " (%s)", n.Placeholder)
		}
		if n.Modal && n.Description != "" {
			fmt.Fprintf(&out, ": %s", n.Description)
		}
		for _, is := range []struct {
			on   bool
			text string
		}{
			{n.Focused, "focused"}, {n.Disabled, "disabled"}, {n.Selected == fluidui.AccessibilityTrue, "selected"},
			{n.Checked == fluidui.AccessibilityTrue, "on"}, {n.Expanded == fluidui.AccessibilityTrue, "open"},
		} {
			if is.on {
				out.WriteString(", " + is.text)
			}
		}
		out.WriteString("\n")
	}
	return out.String()
}

// textOf returns the text that a field has, or what a control shows as its value.
func textOf(n node) string {
	if n.Text != nil {
		return n.Text.Value
	}
	return n.ValueText
}

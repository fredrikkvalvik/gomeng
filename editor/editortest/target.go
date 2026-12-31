package editortest

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Target is something on the screen. Where a method takes a target, it can also be a string:
// the whole name of something, which only one thing in the scope may have.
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

// At is a place in the scene, as positions in it count.
func At(x, y float64) Target {
	return inScene(fmt.Sprintf("%v, %v in the scene", x, y), func(*run) (api.Vec2, bool) { return api.Vec2{X: x, Y: y}, true })
}

// inScene is a target in the picture of the scene. where returns its place on the game's
// screen, or false if that is not seen.
func inScene(text string, where func(*run) (api.Vec2, bool)) Target {
	return Target{text: text, find: func(e *Editor, _ []node) (spot, string) {
		scene, problem := named("Scene").find(e, e.inView())
		if problem != "" {
			return spot{}, problem
		}
		at, ok := e.Game.inPicture(where)
		if !ok {
			return spot{}, "the editor does not show that"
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

// Beside is a place at a distance from the middle of a target, in points.
func Beside(target any, right, down float64) Target {
	of := targetOf(target)
	return Target{text: fmt.Sprintf("%v, %v from %s", right, down, of.text), find: func(e *Editor, nodes []node) (spot, string) {
		found, problem := of.find(e, nodes)
		found.x, found.y = found.x+right, found.y+down
		return found, problem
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

// fixed is a place in the window.
func fixed(text string, at spot) Target {
	return Target{text: text, find: func(e *Editor, _ []node) (spot, string) {
		at.at = &node{}
		return at, ""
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
		return spot{}, fmt.Sprintf("%d things have that name: %s. Say which with a scope, such as Panel", len(found), strings.Join(roles, ", "))
	}}
}

// Label is the name of a field beside its control, or the title of a column.
func Label(name string) Target {
	return Target{text: "the label " + name, find: func(e *Editor, nodes []node) (spot, string) {
		return named(name).find(e, slices.DeleteFunc(slices.Clone(nodes), func(n node) bool {
			return n.Role != fluidui.AccessibilityText && n.Role != fluidui.AccessibilityColumnHeader
		}))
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
		return !isShown(n)
	})
	for i, n := range nodes {
		w, ok := e.ui.Lookup(n.WidgetID)
		if !ok {
			continue
		}
		// FluidUI shows these, but leaves them out of the tree.
		if n.Modal && n.Description == "" {
			nodes[i].Description = w.Content
		}
		if w.Kind == fluidui.ButtonKind && w.Text != n.Name {
			nodes[i].ValueText = cmp.Or(w.Text, textOn(n, nodes))
		}
		if at := slices.IndexFunc(w.Options, func(o fluidui.SelectOption) bool { return o.Value == w.Choice }); w.Kind == fluidui.SelectKind && at >= 0 {
			nodes[i].ValueText = w.Options[at].Label
		}
	}
	rows := e.ui.Inspect()
	return append(append(nodes, e.icons(rows, nodes)...), e.contextMenu(rows)...)
}

// textOn returns the text that lies on a button, if it is not the name of that.
func textOn(button node, nodes []node) string {
	b := button.Bounds
	at := slices.IndexFunc(nodes, func(n node) bool {
		return n.Role == fluidui.AccessibilityText && n.Parent == button.Parent && n.Name != button.Name &&
			n.Bounds.X >= b.X && n.Bounds.X+n.Bounds.W <= b.X+b.W && n.Bounds.Y >= b.Y && n.Bounds.Y+n.Bounds.H <= b.Y+b.H
	})
	if at < 0 {
		return ""
	}
	return nodes[at].Name
}

// icons returns the icons that say something when the pointer is on them, by what they say.
// FluidUI's accessibility tree does not have them.
func (e *Editor) icons(rows []fluidui.WidgetInfo, nodes []node) (icons []node) {
	for _, row := range rows {
		if row.Kind != fluidui.IconKind || row.Hidden || row.Bounds.W == 0 {
			continue
		}
		w, _ := e.ui.Lookup(row.ID)
		in := slices.IndexFunc(nodes, func(n node) bool { return n.WidgetID == row.Parent })
		if w != nil && w.Tooltip != "" && in >= 0 {
			icons = append(icons, node{Role: fluidui.AccessibilityImage, Name: w.Tooltip, Parent: nodes[in].ID, WidgetID: row.ID, Bounds: row.Bounds, VisibleBounds: row.Bounds})
		}
	}
	return icons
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

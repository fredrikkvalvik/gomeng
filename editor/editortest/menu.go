package editortest

import (
	"slices"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// contextMenu returns the items of the menu that a right click has opened, which FluidUI's
// accessibility tree does not have.
func (e *Editor) contextMenu(rows []fluidui.WidgetInfo) (items []node) {
	for _, w := range rows {
		if w.Kind != fluidui.ContextMenuKind || !e.ui.SelectOpen(w.ID) {
			continue
		}
		for _, row := range rows {
			if row.Kind == fluidui.MenuRowKind && row.Parent == w.ID {
				items = append(items, node{Role: fluidui.AccessibilityMenuItem, Name: row.Text, Disabled: row.Disabled, Bounds: row.Bounds, VisibleBounds: row.Bounds})
			}
		}
	}
	return items
}

// Shortcut returns the keys that an item shows, in the menu that a right click has opened or in
// the finder.
func (e *Editor) Shortcut(item string) string {
	e.t.Helper()
	for _, w := range e.ui.Inspect() {
		list, _ := e.ui.Lookup(w.ID)
		switch {
		case w.Kind == fluidui.ContextMenuKind && e.ui.SelectOpen(w.ID):
			for _, option := range list.Options {
				if option.Label == item {
					return option.Shortcut
				}
			}
		case w.Kind == fluidui.CommandKind:
			for _, found := range list.Command.Items {
				if found.Text == item {
					return found.Shortcut
				}
			}
		}
	}
	e.fail("no open list has %q", item)
	return ""
}

// scrollMenuTo turns the wheel in the open menu, if there is one, until an item is in view.
func (e *Editor) scrollMenuTo(name string) {
	e.t.Helper()
	at := func(items []node) int { return slices.IndexFunc(items, func(n node) bool { return n.Name == name }) }
	isWhole := func(n node) bool { return isShown(n) && n.VisibleBounds.H >= n.Bounds.H }
	for all := e.menuItems(); at(all) >= 0 && !isWhole(all[at(all)]); all = e.menuItems() {
		over := slices.IndexFunc(all, isShown)
		if over < 0 {
			return
		}
		seen, _ := middleOf(all[over])
		before, to := all[over].Bounds.Y, all[at(all)].Bounds.Y
		e.ui.PointerMove(seen.x, seen.y)
		e.ui.Wheel(seen.x, seen.y, 0, to-before)
		e.settle()
		if now := e.menuItems(); over < len(now) && now[over].Bounds.Y == before {
			return // it does not scroll, so the item cannot be reached
		}
	}
}

// menuItems returns all items of an open list of choices, also those that it has to scroll to.
func (e *Editor) menuItems() (items []node) {
	tree := e.ui.AccessibilityTree()
	for _, n := range tree {
		if !isMenuItem(n) {
			continue
		}
		// FluidUI says that an item is visible also when it is beyond the end of its menu.
		if at := slices.IndexFunc(tree, func(menu node) bool { return menu.ID == n.Parent }); at >= 0 {
			menu, seen := tree[at].Bounds, n.VisibleBounds
			top, bottom := max(seen.Y, menu.Y), min(seen.Y+seen.H, menu.Y+menu.H)
			n.VisibleBounds.Y, n.VisibleBounds.H = top, max(bottom-top, 0)
		}
		items = append(items, n)
	}
	return items
}

func isShown(n node) bool {
	return !n.Offscreen && n.VisibleBounds.W > 0 && n.VisibleBounds.H > 0
}

// Choices opens a list of choices, or a dialog with them, and returns the names of all that it
// shows.
func (s *Scope) Choices(target any) (names []string) {
	e := s.e
	e.t.Helper()
	e.step("look at the choices of %s", targetOf(target).text)
	e.press(s.reach(target), nil)
	time.Sleep(clickTime)
	e.settle()
	for _, n := range e.menuItems() {
		names = append(names, n.Name)
	}
	if _, isDialog := e.dialog(); isDialog && len(names) == 0 {
		names = e.Cards()
	}
	if len(names) == 0 {
		e.fail("%s has no choices", targetOf(target).text)
	}
	e.key("escape")
	e.settle()
	return names
}

// Cards returns what can be read on the cards of a dialog or a panel, and between them.
func (s *Scope) Cards() (texts []string) {
	s.e.t.Helper()
	for _, n := range s.e.part("Cards", isPart).nodes() {
		if n.Role == fluidui.AccessibilityText {
			texts = append(texts, n.Name)
		}
	}
	return texts
}

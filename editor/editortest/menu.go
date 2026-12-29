package editortest

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// FluidUI's accessibility tree does not have the menu that a right click opens. So its items
// are added here, from the options of the menu, and they are chosen with the keyboard, because
// nothing says where they are.

// openMenu returns the open context menu, or nil.
func (e *Editor) openMenu() *fluidui.Widget {
	if e.menu == "" || !e.ui.SelectOpen(e.menu) {
		return nil
	}
	menu, ok := e.ui.Lookup(e.menu)
	if !ok {
		return nil
	}
	return menu
}

// noteMenu finds out which context menu has just opened.
func (e *Editor) noteMenu() {
	e.menu = ""
	for _, w := range e.ui.Inspect() {
		if w.Kind == fluidui.ContextMenuKind && e.ui.SelectOpen(w.ID) {
			e.menu = w.ID
		}
	}
}

func menuItems(menu *fluidui.Widget) (items []node) {
	enabled := 0
	for _, o := range menu.Options {
		if o.Kind == fluidui.MenuSeparator || o.Kind == fluidui.MenuLabel {
			continue
		}
		n := node{Role: fluidui.AccessibilityMenuItem, Name: o.Label, Disabled: o.Disabled}
		if !o.Disabled {
			enabled++
			n.PositionInSet = enabled // among those that the arrow keys go to
		}
		items = append(items, n)
	}
	return items
}

func (e *Editor) chooseInMenu(item node) {
	e.t.Helper()
	e.key("home")
	for range item.PositionInSet - 1 {
		e.key("down")
	}
	e.key("enter")
	e.frame()
}

package editortest

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// contextMenu returns the items of the menu that a right click has opened, which FluidUI's
// accessibility tree does not have.
func (e *Editor) contextMenu() (items []node) {
	rows := e.ui.Inspect()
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

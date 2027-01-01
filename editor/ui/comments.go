package ui

import (
	"cmp"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/project"
)

// This file shows what the code says about a field, a component or a script, while the pointer is
// on its name.

// commentTips is how that looks: as every tooltip, but a sentence can need more lines.
var commentTips = fluidui.TooltipOptions{OpenDelay: tips.OpenDelay, DisableHoverableContent: tips.DisableHoverableContent, MaxWidth: 280}

// explained shows a comment while the pointer is on a name. All else that the mouse can do there
// is for what is around the name, as if this was not there.
func explained(m *workbench, name fluidui.Element, comment string) fluidui.Element {
	if comment == "" {
		return name
	}
	name.Widget.OnPointer = func(event fluidui.PointerEvent) bool { // without one, FluidUI has no tooltip for a text
		if event.Phase == fluidui.PointerPress {
			m.ui.Load().Blur() // a name cannot have the focus
		}
		return false
	}
	return name.WithTooltip(comment).WithTooltipOptions(commentTips).WithTabStop(func() bool { return false })
}

// componentComment returns what the code says about a type of component, or about a script if
// that has a name.
func componentComment(said project.Comments, components *scene.Catalogue, scripts []api.ScriptType, component api.ComponentName, script api.ScriptName) string {
	if !script.IsSet() {
		return said.OfType(components.In(component))
	}
	if at := slices.IndexFunc(scripts, func(t api.ScriptType) bool { return t.Name == script }); at >= 0 {
		return said.OfType(scripts[at].In)
	}
	return ""
}

// describedAs lets a screen reader say a comment about a control, after its name.
func describedAs(control fluidui.Element, comment string) fluidui.Element {
	if comment != "" {
		control.Widget.Accessibility.Description = comment
	}
	return control
}

// wideName is the name of a field that has the line for itself.
func wideName(m *workbench, name fluidui.Element, comment string) fluidui.Element {
	return fluidui.FlexRow(explained(m, name.Truncate(), comment)).Grow(1).MinWidth(fluidui.Px(0))
}

// titles lie on the titles of the columns and show their comments, as a DataGrid has only one
// tooltip for all of them. What the mouse does there is for the header.
func (g *entryGrid) titles(fields []api.FieldShape) []fluidui.Element {
	const grip, edge = 14, 8 // at the sides of a title: there the user drags
	var all []fluidui.Element
	for i, f := range fields {
		if f.In == "" {
			continue // it is no field in the code
		}
		title := fluidui.FlexRow().ID(string(g.id+"-title/"+elementID(f.Name))).Absolute(fluidui.Px(0), fluidui.Length{}, fluidui.Length{}, fluidui.Px(0)).
			WithTooltipOptions(commentTips).WithTabStop(func() bool { return false })
		title.Widget.OnPointer = func(event fluidui.PointerEvent) bool { return g.onHeader(title.Widget, event) }
		title = bind(title, g.m.comments, fluidui.Target[project.Comments]{
			Name: "comment", OneWay: true,
			Apply: func(_ *fluidui.UI, w *fluidui.Widget, now project.Comments) error { w.Tooltip = now.Of(f); return nil },
		})
		all = append(all, title.WithBeforeLayout(func(ui *fluidui.UI, w *fluidui.Widget) {
			header, ok := ui.Lookup(g.headerID())
			layout := g.grid.ColumnLayout()
			if !ok || w.Tooltip == "" || i+1 >= len(layout) {
				w.Flex.Width = fluidui.Px(0) // one that is hidden would not get here again
				return
			}
			left := 0.
			for _, column := range layout[:i+1] { // the first one has the keys
				left += column.Width
			}
			w.Flex.Left, w.Flex.Height = fluidui.Px(left+grip), fluidui.Px(cmp.Or(header.Bounds.H, rowHeight))
			w.Flex.Width = fluidui.Px(max(0, layout[i+1].Width-grip-edge))
		}))
	}
	return all
}

// headerID is what FluidUI calls the header of the DataGrid.
func (g *entryGrid) headerID() string { return string(g.id + "::header") }

// onHeader gives the header what the mouse does on a title.
func (g *entryGrid) onHeader(title *fluidui.Widget, event fluidui.PointerEvent) bool {
	ui := g.m.ui.Load()
	header, ok := ui.Lookup(g.headerID())
	if !ok {
		return false
	}
	if event.Phase == fluidui.PointerPress {
		_ = ui.Focus(header.ID) // it is there, so it can
	}
	event.X += title.Bounds.X - header.Bounds.X
	event.Y += title.Bounds.Y - header.Bounds.Y
	event.Target, event.Bounds = header.ID, fluidui.Rect{W: header.Bounds.W, H: header.Bounds.H}
	return header.OnPointer(event)
}

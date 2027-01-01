package ui

import (
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// entityPicker shows the entities of the open scene as a tree with a search, to choose one of
// them for a field. It is for the UI thread, except for its properties.
type entityPicker struct {
	m       *workbench
	pick    func(id string)
	search  *fluidui.Property[string]
	current *fluidui.Property[string] // the ID of the marked one
	view    *fluidui.TreeView
	nodes   []fluidui.TreeNode
	marks   map[string]treeMark
	pressed string // the ID of the one under the pointer
}

const entityPickerID elementID = "pick-entity"

func newEntityPicker(m *workbench, pick func(id string)) *entityPicker {
	return &entityPicker{m: m, pick: pick, search: fluidui.NewProperty(""), current: fluidui.NewProperty("")}
}

// start shows all entities, with one of them marked.
func (p *entityPicker) start(current string) {
	p.search.Set("")
	p.current.Set(current)
}

func (p *entityPicker) element() fluidui.Element {
	tree := fluidui.NewTreeView(fluidui.TreeViewOptions{
		RowHeight: rowHeight, TextSize: 12, Indent: listIndent, ManualPress: true, OnActivate: p.pick,
	}).ID(string(entityPickerID + "/tree")).Into(&p.view).Grow(1)
	tree = bind(tree, fluidui.Computed2(p.m.entities, p.search, pickable), fluidui.Target[[]session.Entity]{
		Name: "entities", OneWay: true,
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, entities []session.Entity) error { return p.show(entities) },
	})
	tree = bind(tree, p.current, fluidui.Target[string]{
		Name: "current", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, string) error { return p.mark() },
	})
	tree = whenShown(tree, func(ui *fluidui.UI, _ elementID) {
		p.handlePointer(ui)
		inkIcons(ui, p.view, listIndent, func() map[string]treeMark { return p.marks })
	})
	return fluidui.FlexColumn(
		fluidui.Input().ID(string(entityPickerID+"/search")).AccessibleName("Search for an entity").Placeholder("Search").BindValue(p.search).
			OnCommit(func(string) { p.pickFirst() }).Width(fluidui.Percent(100)).NoShrink(),
		tree,
	).ID(string(entityPickerID)).Gap(space).Width(fluidui.Percent(100))
}

// pickable returns the entities of the open scene that a search finds by their name, and those
// that they are under.
func pickable(entities []session.Entity, search string) (found []session.Entity) {
	edited := slices.DeleteFunc(slices.Clone(entities), func(e session.Entity) bool { return e.Running })
	nodes := matching(treeNodes(edited), search, isEntityGroup)
	return slices.DeleteFunc(edited, func(e session.Entity) bool { return nodeWith(nodes, nodeOfEntity(e.ID)).ID == "" })
}

func (p *entityPicker) show(entities []session.Entity) error {
	p.nodes = treeNodes(entities)
	p.marks = templateMarks(p.nodes, entities)
	var parents []string
	for _, n := range p.nodes {
		if n.Parent != "" {
			parents = append(parents, n.Parent)
		}
	}
	if err := p.view.SetTree(p.nodes, parents); err != nil {
		return err
	}
	return p.mark()
}

// mark selects the one that the field has now, if the search has not left it out.
func (p *entityPicker) mark() error { return p.view.Select(nodeWith(p.nodes, p.current.Get()).ID) }

// pickFirst picks the first one that the search has found, for Enter.
func (p *entityPicker) pickFirst() {
	words := searchWords(p.search.Get())
	if len(words) == 0 {
		return
	}
	for _, n := range p.nodes {
		if hasWords(n.Text, words) { // or else it is only there for what is under it
			p.pick(n.ID)
			return
		}
	}
}

func (p *entityPicker) handlePointer(ui *fluidui.UI) {
	p.view.Root().OnPointer = func(event fluidui.PointerEvent) bool {
		switch event.Phase {
		case fluidui.PointerPress:
			p.pressed = pressedRow(ui, p.view, p.nodes, event)
		case fluidui.PointerRelease:
			if id := p.pressed; id != "" && id == pressedRow(ui, p.view, p.nodes, event) {
				p.pick(id)
			}
		}
		return false
	}
}

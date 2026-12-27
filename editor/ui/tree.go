package ui

import (
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

const (
	treeID     = "tree"
	entityDrag = "entity" // what is dragged, for FluidUI
)

// entityPane is the tree with its buttons, and the scene they are about.
func entityPane(m *model) fluidui.Element {
	return fluidui.FlexColumn(
		sceneMenu(m),
		fluidui.FlexRow(
			iconButton("add", "plus", "Add entity", m.addEntity).BindEnabled(m.hasScene),
			iconButton("duplicate", "copy", "Duplicate", m.duplicate).BindEnabled(m.hasEntity),
			iconButton("delete", "trash", "Delete", m.remove).BindEnabled(m.hasEntity),
		).Gap(space).Padding(space).NoShrink(),
		line(),
		tree(m),
	).ID("entities")
}

func tree(m *model) fluidui.Element {
	t := &entityTree{model: m, collapsed: map[string]bool{}}
	element := fluidui.NewTreeView(fluidui.TreeViewOptions{
		RowHeight: rowHeight, TextSize: 12, Indent: 14,
		ManualPress: true, // or the tree would keep the press that starts a drag
		OnExpand: func(change fluidui.TreeExpansion) {
			t.collapsed[change.ID] = !change.Expanded
		},
	}).ID(treeID).Into(&t.view).BindValue(m.selected).Grow(1)
	element = bind(element, m.entities, fluidui.Target[[]session.Entity]{
		Name: "entities", OneWay: true,
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, entities []session.Entity) error { return t.show(entities) },
	})
	element = whenShown(element, func(ui *fluidui.UI, _ string) { t.handlePointer(ui) })
	element = bind(element, m.selected, fluidui.Target[string]{
		Name:  "drag",
		Apply: func(*fluidui.UI, *fluidui.Widget, string) error { return nil }, // BindValue shows it
		Read: func(_ *fluidui.UI, _ *fluidui.Widget, event fluidui.Event) (string, bool) {
			t.handleDrag(event)
			return "", false
		},
	})
	menu := fluidui.NewContextMenu(fluidui.ContextMenuProps{OnAction: m.act}, element).ID("tree-menu").Grow(1)
	menu.Widget.OptionsAt = func(x, y float64) []fluidui.SelectOption {
		id, _ := t.view.RowAt(x, y)
		t.choose(id)
		return m.menuOptions(t.canEdit(id))
	}
	return menu
}

// entityTree is the tree view and what the user does to it. It is for the UI
// thread only.
type entityTree struct {
	model     *model
	view      *fluidui.TreeView
	entities  []session.Entity
	collapsed map[string]bool
	dragged   string // an ID
}

func (t *entityTree) show(entities []session.Entity) error {
	t.entities = entities
	nodes := make([]fluidui.TreeNode, 0, len(entities))
	var open []string
	for _, e := range entities {
		nodes = append(nodes, fluidui.TreeNode{ID: e.ID, Parent: e.Parent, Text: e.Name, Muted: e.Running})
		if e.Parent != "" && !t.collapsed[e.Parent] {
			open = append(open, e.Parent)
		}
	}
	if err := t.view.SetTree(nodes, open); err != nil {
		return err
	}
	// The tree forgets a selected entity that is gone, but undo can bring it back.
	if id := t.model.selected.Get(); id != t.view.State().Selected && t.index(id) >= 0 {
		return t.view.Select(id)
	}
	return nil
}

func (t *entityTree) index(id string) int {
	return slices.IndexFunc(t.entities, func(e session.Entity) bool { return e.ID == id })
}

// canEdit says if an entity is in the scene that is being edited.
func (t *entityTree) canEdit(id string) bool {
	i := t.index(id)
	return i >= 0 && !t.entities[i].Running
}

// choose selects an entity, or nothing if the ID is empty.
func (t *entityTree) choose(id string) {
	if t.view.Select(id) == nil {
		t.model.selected.Set(id)
	}
}

func (t *entityTree) handlePointer(ui *fluidui.UI) {
	root := t.view.Root()
	root.OnPointer = func(event fluidui.PointerEvent) bool {
		if event.Phase == fluidui.PointerPress {
			bounds, _ := ui.Bounds(root.ID)
			id, _ := t.view.RowAt(bounds.X+event.X, bounds.Y+event.Y)
			t.choose(id)
			t.dragged = id
			root.Draggable = t.canEdit(id)
		}
		return false // it may be the start of a drag
	}
	root.DragType, root.DropTypes, root.DropOnSelf = entityDrag, []string{entityDrag}, true
	root.CanDrop = func(event fluidui.DragEvent) bool {
		_, _, ok := t.place(t.dropAt(event))
		return ok
	}
	root.DragPaint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		if i := t.index(t.dragged); i >= 0 {
			r.Button(bounds, t.entities[i].Name, fluidui.Outline, fluidui.State{})
		}
	}
}

func (t *entityTree) handleDrag(event fluidui.Event) {
	drag, _ := event.Value.(fluidui.DragEvent)
	switch event.Type {
	case fluidui.DragEnter, fluidui.DragOver:
		drop := t.dropAt(drag)
		if _, _, ok := t.place(drop); !ok {
			drop = fluidui.TreeDrop{}
		}
		t.view.SetDrop(drop)
	case fluidui.Drop:
		if parent, before, ok := t.place(t.dropAt(drag)); ok {
			t.model.move(t.dragged, parent, before)
		}
	case fluidui.DragLeave, fluidui.DragEnd:
		t.view.SetDrop(fluidui.TreeDrop{})
	}
}

// dropAt says where in the tree the pointer is: the middle of a row is in that
// entity, its edges are before and after it, and below all rows is the end.
func (t *entityTree) dropAt(drag fluidui.DragEvent) fluidui.TreeDrop {
	id, ok := t.view.RowAt(drag.X, drag.Y)
	if !ok {
		for _, e := range t.entities {
			if e.Parent == "" && !e.Running {
				id = e.ID
			}
		}
		return fluidui.TreeDrop{ID: id, Position: fluidui.TreeDropAfter}
	}
	bounds, _ := t.view.RowBounds(id)
	switch at := (drag.Y - bounds.Y) / bounds.H; {
	case at < 0.25:
		return fluidui.TreeDrop{ID: id, Position: fluidui.TreeDropBefore}
	case at > 0.75:
		return fluidui.TreeDrop{ID: id, Position: fluidui.TreeDropAfter}
	}
	return fluidui.TreeDrop{ID: id, Position: fluidui.TreeDropInside}
}

// place turns a drop into the parent the dragged entity gets and the sibling it
// comes before, which is empty for the last place. It reports false if the
// entity cannot go there.
func (t *entityTree) place(drop fluidui.TreeDrop) (parent, before string, ok bool) {
	over := t.index(drop.ID)
	if !t.canEdit(drop.ID) || !t.canEdit(t.dragged) {
		return "", "", false
	}
	for i := over; i >= 0; i = t.index(t.entities[i].Parent) {
		if t.entities[i].ID == t.dragged {
			return "", "", false // into itself
		}
	}
	parent = t.entities[over].Parent
	switch drop.Position {
	case fluidui.TreeDropInside:
		return drop.ID, "", true
	case fluidui.TreeDropBefore:
		return parent, drop.ID, true
	case fluidui.TreeDropAfter:
		// Right below an open parent is where its first child goes.
		if first := t.next(-1, drop.ID); first != "" && !t.collapsed[drop.ID] {
			return drop.ID, first, true
		}
		return parent, t.next(over, parent), true
	}
	return "", "", false
}

// next returns the first entity after index i that has this parent and is not
// being dragged.
func (t *entityTree) next(i int, parent string) string {
	for _, e := range t.entities[i+1:] {
		if e.Parent == parent && e.ID != t.dragged && !e.Running {
			return e.ID
		}
	}
	return ""
}

package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

const (
	treeID     = "tree"
	searchID   = "search"
	entityDrag = "entity" // what is dragged, for FluidUI
)

// entityButtons are above the tree.
func entityButtons(m *model) fluidui.Element {
	return fluidui.FlexRow(
		iconButton("add", "plus", "Add entity", m.addEntity).BindEnabled(m.hasScene),
		iconButton("duplicate", "copy", "Duplicate", m.duplicate).BindEnabled(m.hasEntity),
		iconButton("delete", "trash", "Delete", m.remove).BindEnabled(m.hasEntity),
		iconButton("make-template", "component", "Make a template of it", m.makeTemplate).BindEnabled(m.hasEntity),
		fluidui.FlexRow().Grow(1), // the last one goes to the right
		iconButton("fold", "chevrons-up-down", "Open or close all", m.tree.foldAll).BindEnabled(fluidui.Computed(m.search, func(search string) bool { return search == "" })),
	).Gap(space).Padding(space).NoShrink()
}

// searchField has what the names in the list must contain. Escape empties it.
func searchField(m *model) fluidui.Element {
	input := fluidui.Input().ID(searchID).AccessibleName("Search the list").Placeholder("Search").BindValue(m.search).Grow(1).Basis(fluidui.Px(0))
	input.Widget.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
		if key != fluidui.KeyEscape || m.search.Get() == "" {
			return false
		}
		m.clearSearch()
		return true
	}
	return fluidui.FlexRow(input,
		iconButton(searchID+"/clear", "x", "Clear the search", m.clearSearch).
			BindVisible(fluidui.Computed(m.search, func(search string) bool { return search != "" })),
	).Gap(space).Padding(0, space, space, space).Align(fluidui.AlignCenter).NoShrink()
}

func (m *model) clearSearch() {
	if ui := m.ui.Load(); ui != nil && ui.Focused() == searchID {
		ui.Blur() // a text that has the focus only changes by typing
	}
	m.search.Set("")
}

// findEntity puts the cursor in the search field, and shows that if it is hidden.
func (m *model) findEntity() {
	ui := m.ui.Load()
	if ui == nil {
		return
	}
	find := func() error {
		err := ui.Focus(searchID)
		if err == nil {
			selectAll(ui, searchID)
		}
		return err
	}
	if find() != nil {
		m.panels.reveal(projectView)
		ui.Post(func() { _ = find() }) // it fails while no project is open
	}
}

func tree(m *model) fluidui.Element {
	t := m.tree
	element := fluidui.NewTreeView(fluidui.TreeViewOptions{
		RowHeight: rowHeight, TextSize: 12, Indent: listIndent,
		ManualPress: true, // or the tree would keep the press that starts a drag
		OnExpand: func(change fluidui.TreeExpansion) {
			if m.search.Get() == "" { // or else it only counts until the list changes
				t.unfolded[change.ID] = change.Expanded
			}
		},
	}).ID(treeID).Into(&t.view).Grow(1)
	// A search can leave out what is selected. show selects it when it is back.
	element = bind(element, m.selected, fluidui.Target[string]{Name: "value", Show: func(id string) string {
		if !t.listed[id] {
			return ""
		}
		return id
	}})
	element = bind(element, m.entities, fluidui.Target[[]session.Entity]{
		Name: "entities", OneWay: true,
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, entities []session.Entity) error { return t.show(entities) },
	})
	element = bind(element, m.search, fluidui.Target[string]{
		Name: "search", OneWay: true,
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, search string) error {
			if err := t.show(t.entities); err != nil || search != "" {
				return err
			}
			return t.reveal(m.selected.Get()) // it may have been found with the search
		},
	})
	element = whenShown(element, func(ui *fluidui.UI, _ string) {
		t.handlePointer(ui)
		inkIcons(ui, t.view, listIndent, func() map[string]treeMark { return t.marks })
	})
	element = bind(element, m.selected, fluidui.Target[string]{
		Name: "drag",
		// The binding above shows it, but not if it is in a folded group.
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, id string) error { return t.reveal(id) },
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
	model    *model
	view     *fluidui.TreeView
	entities []session.Entity
	listed   map[string]bool // the IDs of all nodes
	unfolded map[string]bool // by ID; what is not in here is folded
	dragged  string          // an ID
	marks    map[string]treeMark
}

func (t *entityTree) show(entities []session.Entity) error {
	t.entities = entities
	search := t.model.search.Get()
	nodes := matching(treeNodes(entities), search, isEntityGroup)
	var open []string
	t.listed = map[string]bool{}
	for _, n := range nodes {
		t.listed[n.ID] = true
		if n.Parent != "" && (search != "" || t.unfolded[n.Parent]) {
			open = append(open, n.Parent)
		}
	}
	if err := t.view.SetTree(nodes, open); err != nil {
		return err
	}
	placed := map[string]bool{}
	for _, e := range entities {
		placed[e.ID] = e.Template != "" && !e.Broken
	}
	t.marks = treeMarks(nodes, func(id string) (mark, bool) { return templateMark, placed[id] })
	// The tree forgets a selected entity that is gone, but undo can bring it back.
	if id := t.model.selected.Get(); id != t.view.State().Selected && t.listed[id] {
		return t.view.Select(id)
	}
	return nil
}

// matching returns the nodes whose name contains a search, and what they are under.
// Capitals do not matter, and groups are not searched.
func matching(nodes []fluidui.TreeNode, search string, isGroup func(id string) bool) []fluidui.TreeNode {
	if search == "" {
		return nodes
	}
	parents, found := map[string]string{}, map[string]bool{}
	for _, n := range nodes {
		parents[n.ID] = n.Parent
	}
	search = strings.ToLower(search)
	for _, n := range nodes {
		if isGroup(n.ID) || !strings.Contains(strings.ToLower(n.Text), search) {
			continue
		}
		for id := n.ID; id != "" && !found[id]; id = parents[id] {
			found[id] = true
		}
	}
	return slices.DeleteFunc(nodes, func(n fluidui.TreeNode) bool { return !found[n.ID] })
}

// Groups are nodes for running entities that are not in the edited scene. Their
// IDs begin with one of these.
const (
	sceneGroup = "scene/" // and the name of the scene
	madeGroup  = "made/"  // and the name of the entities, or nothing for all of them
)

// tellApart shows the script or main component of siblings that have the same name, if
// that is not the same too.
func tellApart(nodes []fluidui.TreeNode, entities []session.Entity) {
	type name struct{ parent, text string }
	mains := map[string]string{}
	for _, e := range entities {
		mains[e.ID] = e.Main
	}
	seen, differ := map[name]string{}, map[name]bool{}
	for _, n := range nodes {
		at := name{n.Parent, n.Text}
		if other, ok := seen[at]; ok && other != mains[n.ID] {
			differ[at] = true
		}
		seen[at] = mains[n.ID]
	}
	for i, n := range nodes {
		if differ[name{n.Parent, n.Text}] {
			nodes[i].Detail = mains[n.ID]
		}
	}
}

func isEntityGroup(id string) bool {
	return strings.HasPrefix(id, sceneGroup) || strings.HasPrefix(id, madeGroup)
}

// treeNodes returns the edited scene, then the other scenes that run, and then
// what scripts have made, by name.
func treeNodes(entities []session.Entity) []fluidui.TreeNode {
	var edited, others, made []fluidui.TreeNode
	groups := map[string]int{} // the index in others or made
	group := func(nodes *[]fluidui.TreeNode, id, parent, text string) int {
		i, ok := groups[id]
		if !ok {
			i = len(*nodes)
			groups[id] = i
			*nodes = append(*nodes, fluidui.TreeNode{ID: id, Parent: parent, Text: text, Muted: true})
		}
		return i
	}
	counts := map[string]int{}
	for _, e := range entities {
		node := fluidui.TreeNode{ID: e.ID, Parent: e.Parent, Text: e.Name, Muted: e.Running || e.Hidden}
		switch {
		case e.Broken:
			node.Icon = lucide.TriangleAlert
		case e.Template != "":
			node.Icon = templateMark.icon
		}
		switch {
		case !e.Running:
			edited = append(edited, node)
		case e.Made:
			if e.Parent == "" {
				node.Parent = madeGroup + e.Name
				group(&made, madeGroup, "", "Made by scripts")
				i := group(&made, node.Parent, madeGroup, e.Name)
				counts[node.Parent]++
				made[i].Detail = strconv.Itoa(counts[node.Parent])
			}
			made = append(made, node)
		default:
			if e.Parent == "" {
				node.Parent = sceneGroup + e.Scene
				group(&others, node.Parent, "", session.SceneTitle(e.Scene))
			}
			others = append(others, node)
		}
	}
	tellApart(edited, entities)
	return slices.Concat(edited, others, made)
}

// foldAll folds everything, or unfolds everything if nothing is unfolded.
func (t *entityTree) foldAll() {
	open := len(t.view.State().Expanded) > 0
	clear(t.unfolded)
	if !open {
		for _, n := range treeNodes(t.entities) {
			if n.Parent != "" {
				t.unfolded[n.Parent] = true
			}
		}
	}
	t.model.report(t.show(t.entities))
}

// reveal unfolds everything that an entity is under.
func (t *entityTree) reveal(id string) error {
	parents := map[string]string{}
	for _, n := range treeNodes(t.entities) {
		parents[n.ID] = n.Parent
	}
	folded := false
	for parent := parents[id]; parent != ""; parent = parents[parent] {
		if !t.unfolded[parent] {
			t.unfolded[parent], folded = true, true
		}
	}
	if !folded {
		return nil
	}
	return t.show(t.entities)
}

func (t *entityTree) index(id string) int {
	return slices.IndexFunc(t.entities, func(e session.Entity) bool { return e.ID == id })
}

// canEdit says if an entity is in the scene that is being edited.
func (t *entityTree) canEdit(id string) bool {
	i := t.index(id)
	return i >= 0 && !t.entities[i].Running
}

// isPart says if an entity is in a placed template, and not the one at its top. The
// template decides where that is.
func (t *entityTree) isPart(id string) bool {
	i := t.index(id)
	return i >= 0 && t.entities[i].Part
}

// choose selects an entity, or nothing if the ID is empty or that of a group.
func (t *entityTree) choose(id string) {
	if t.index(id) < 0 {
		id = ""
	}
	if t.view.Select(id) == nil {
		t.model.selected.Set(id)
	}
	if id != "" {
		t.model.closeTable() // also if it was selected already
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
			// With entities missing from the list, it is not clear where one would go.
			root.Draggable = t.canEdit(id) && !t.isPart(id) && t.model.search.Get() == ""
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
			t.unfolded[parent] = true // or it would be out of sight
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
		parent, before = drop.ID, ""
	case fluidui.TreeDropBefore:
		if before = drop.ID; t.isPart(before) {
			before = t.next(over, parent) // what the scene adds comes after the parts
		}
	case fluidui.TreeDropAfter:
		// Right below an open parent is where its first child goes.
		if t.unfolded[drop.ID] && slices.ContainsFunc(t.entities, func(e session.Entity) bool { return e.Parent == drop.ID && e.ID != t.dragged && !e.Running }) {
			parent, over = drop.ID, -1
		}
		before = t.next(over, parent)
	default:
		return "", "", false
	}
	return parent, before, !t.isPart(parent)
}

// next returns the first entity after index i that has this parent, is not being dragged,
// and is not part of a placed template.
func (t *entityTree) next(i int, parent string) string {
	for _, e := range t.entities[i+1:] {
		if e.Parent == parent && e.ID != t.dragged && !e.Running && !e.Part {
			return e.ID
		}
	}
	return ""
}

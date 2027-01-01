package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const (
	treeID       elementID = "tree"
	treeMenuID   elementID = "tree-menu"
	searchID     elementID = "search"
	entityNameID elementID = "entity-name"
	addID        elementID = "add"
	duplicateID  elementID = "duplicate"
	deleteID     elementID = "delete"
	templateID   elementID = "make-template"
	foldID       elementID = "fold"

	entityDrag = "entity" // what is dragged, for FluidUI
)

// entityButtons are above the tree.
func entityButtons(m *model) fluidui.Element {
	button := buttonsFor(m.workbench, m.entities, m.selected, m.entity)
	return fluidui.FlexRow(
		button(addID, lucide.Plus, "Add entity", addVerb.id),
		button(duplicateID, lucide.Copy, "Duplicate", duplicateVerb.id),
		button(deleteID, lucide.Trash, "Delete", deleteVerb.id),
		button(templateID, lucide.Component, "Make a template of it", makeTemplateCommand),
		fluidui.FlexRow().Grow(1), // the last one goes to the right
		iconButton(foldID, lucide.ChevronsUpDown, "Open or close all", m.tree.foldAll).BindEnabled(fluidui.Computed(m.search, func(search string) bool { return search == "" })),
	).Gap(space).Padding(space).NoShrink()
}

// searchField has the words that the names in the list must have. Escape empties it.
func searchField(m *model) fluidui.Element {
	input := fluidui.Input().ID(string(searchID)).AccessibleName("Search the list").Placeholder("Search").BindValue(m.search).Grow(1).Basis(fluidui.Px(0))
	input.Widget.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
		if key != fluidui.KeyEscape || m.search.Get() == "" {
			return false
		}
		m.clearSearch()
		return true
	}
	return fluidui.FlexRow(input,
		iconButton(searchID+"/clear", lucide.X, "Clear the search", m.clearSearch).
			BindVisible(fluidui.Computed(m.search, func(search string) bool { return search != "" })),
	).Gap(space).Padding(0, space, space, space).Align(fluidui.AlignCenter).NoShrink()
}

func (t *entityTree) projectOpened(ProjectOpened) error {
	t.model.clearSearch()
	return nil
}

func (m *model) clearSearch() {
	if ui := m.ui.Load(); ui != nil && focusedIn(ui) == searchID {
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
		err := ui.Focus(string(searchID))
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
	}).ID(string(treeID)).Into(&t.view).Grow(1)
	t.nodes = nil // it has none yet, also if there was a tree before it in another panel
	// A search can leave out what is selected. show selects it when it is back.
	element = bind(element, fluidui.Mapped(m.selected, nodeOfEntity, t.entityOf), fluidui.Target[string]{Name: "value", Show: func(id string) string {
		if t.node(id).ID == "" {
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
	element = whenShown(element, func(ui *fluidui.UI, _ elementID) {
		t.handlePointer(ui)
		inkIcons(ui, t.view, listIndent, func() map[string]treeMark { return t.marks })
	})
	element = bind(element, m.selected, fluidui.Target[api.EntityID]{
		Name: "drag",
		// The binding above shows it, but not if it is in a folded group.
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, id api.EntityID) error { return t.reveal(id) },
		Read: func(_ *fluidui.UI, _ *fluidui.Widget, event fluidui.Event) (api.EntityID, bool) {
			t.handleDrag(event)
			return api.NoEntity, false
		},
	})
	element = bind(element, t.renaming, fluidui.Target[api.EntityID]{
		Name: "renaming", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, api.EntityID) error { return t.show(t.entities) },
	})
	menu := m.commandMenu(treeMenuID, element, func(x, y float64) thing {
		node, _ := t.view.RowAt(x, y)
		id := t.entityOf(node)
		t.choose(id)
		return m.entity(id)
	})
	return fluidui.FlexColumn(menu, t.nameField()).Grow(1)
}

// nameField lies over the row of the entity that is being renamed.
func (t *entityTree) nameField() fluidui.Element {
	field := rowNameField(entityNameID, treeID, &t.view, t.node, fluidui.Computed(t.renaming, nodeOfEntity), t.name, func() {
		t.finish()
		t.model.focusLater(treeID)
	}, func() {
		t.renaming.Set(api.NoEntity)
		t.model.focusLater(treeID)
	})
	return bind(field, t.name, fluidui.Target[string]{
		Name:  "commit",
		Apply: func(*fluidui.UI, *fluidui.Widget, string) error { return nil }, // BindValue shows it
		Read: func(_ *fluidui.UI, _ *fluidui.Widget, event fluidui.Event) (string, bool) {
			if event.Type == fluidui.Blur {
				t.finish()
			}
			return "", false
		},
	})
}

// typeName lets the user type another name for an entity, in its row.
func (t *entityTree) typeName(of thing) {
	m := t.model
	if !m.finishTyping() {
		return
	}
	m.clearSearch() // it could leave the row out
	m.panels.reveal(projectView)
	m.outside.Set(false)
	m.report(t.reveal(of.at.Entity))
	t.name.Set(t.entities[t.index(of.at.Entity)].Name)
	t.renaming.Set(of.at.Entity)
	m.typeIn(entityNameID)
}

// finish gives the entity the name that the user has typed, unless that is empty.
func (t *entityTree) finish() {
	id, name := t.renaming.Get(), strings.TrimSpace(t.name.Get())
	t.renaming.Set(api.NoEntity)
	if i := t.index(id); i >= 0 && name != "" && name != t.entities[i].Name {
		_ = t.model.renameEntity(t.model.entity(id), name) // it shows the error
	}
}

// entityTree is the tree view and what the user does to it. It is for the UI
// thread only.
type entityTree struct {
	model    *model
	view     *fluidui.TreeView
	entities []session.Entity
	nodes    []fluidui.TreeNode // what is listed of them
	unfolded map[string]bool    // by the ID of a node; what is not in here is folded
	dragged  api.EntityID
	marks    map[string]treeMark

	renaming *fluidui.Property[api.EntityID] // the one whose name is being typed, if any
	name     *fluidui.Property[string]       // that name
}

// nodeOfEntity returns the ID of the node for an entity.
func nodeOfEntity(id api.EntityID) string { return string(id) }

// entityOf is the reverse of nodeOfEntity. A group is no entity.
func (t *entityTree) entityOf(node string) api.EntityID {
	if i := slices.IndexFunc(t.entities, func(e session.Entity) bool { return nodeOfEntity(e.ID) == node }); i >= 0 {
		return t.entities[i].ID
	}
	return api.NoEntity
}

func (t *entityTree) node(id string) fluidui.TreeNode { return nodeWith(t.nodes, id) }

// nodeWith returns the node with an ID, or an empty one.
func nodeWith(nodes []fluidui.TreeNode, id string) fluidui.TreeNode {
	if i := slices.IndexFunc(nodes, func(n fluidui.TreeNode) bool { return n.ID == id }); i >= 0 {
		return nodes[i]
	}
	return fluidui.TreeNode{}
}

func (t *entityTree) show(entities []session.Entity) error {
	t.entities = entities
	search := t.model.search.Get()
	nodes := matching(treeNodes(entities), search, isEntityGroup)
	t.nodes = nodes
	var open []string
	renamed := nodeOfEntity(t.renaming.Get())
	for i, n := range nodes {
		if n.ID == renamed {
			nodes[i].Text, nodes[i].Detail = " ", "" // the field for it lies there
		}
		if n.Parent != "" && (search != "" || t.unfolded[n.Parent]) {
			open = append(open, n.Parent)
		}
	}
	if err := t.view.SetTree(nodes, open); err != nil {
		return err
	}
	t.marks = templateMarks(nodes, entities)
	// The tree forgets a selected entity that is gone, but undo can bring it back.
	if node := nodeOfEntity(t.model.selected.Get()); node != t.view.State().Selected && t.node(node).ID != "" {
		return t.view.Select(node)
	}
	return nil
}

// matching returns the nodes that a search finds by their name, and what they are under.
// Groups are not searched.
func matching(nodes []fluidui.TreeNode, search string, isGroup func(id string) bool) []fluidui.TreeNode {
	words := searchWords(search)
	if len(words) == 0 {
		return nodes
	}
	parents, found := map[string]string{}, map[string]bool{}
	for _, n := range nodes {
		parents[n.ID] = n.Parent
	}
	for _, n := range nodes {
		if isGroup(n.ID) || !hasWords(n.Text, words) {
			continue
		}
		for id := n.ID; id != "" && !found[id]; id = parents[id] {
			found[id] = true
		}
	}
	return slices.DeleteFunc(nodes, func(n fluidui.TreeNode) bool { return !found[n.ID] })
}

// templateMarks returns the marks of the nodes that are placed templates.
func templateMarks(nodes []fluidui.TreeNode, entities []session.Entity) map[string]treeMark {
	placed := map[string]bool{}
	for _, e := range entities {
		placed[nodeOfEntity(e.ID)] = e.Template.IsSet() && !e.Broken
	}
	return treeMarks(nodes, func(id string) (mark, bool) { return templateMark, placed[id] })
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
		mains[nodeOfEntity(e.ID)] = e.Main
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
		node := fluidui.TreeNode{ID: nodeOfEntity(e.ID), Parent: nodeOfEntity(e.Parent), Text: e.Name, Muted: e.Running || e.Hidden}
		switch {
		case e.Broken, e.Lacks:
			node.Icon = lucide.TriangleAlert
		case e.Template.IsSet():
			node.Icon = templateMark.icon
		}
		switch {
		case !e.Running:
			edited = append(edited, node)
		case e.Made:
			if !e.Parent.IsSet() {
				node.Parent = madeGroup + e.Name
				group(&made, madeGroup, "", "Made by scripts")
				i := group(&made, node.Parent, madeGroup, e.Name)
				counts[node.Parent]++
				made[i].Detail = strconv.Itoa(counts[node.Parent])
			}
			made = append(made, node)
		default:
			if !e.Parent.IsSet() {
				node.Parent = sceneGroup + string(e.Scene)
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
func (t *entityTree) reveal(id api.EntityID) error {
	parents := map[string]string{}
	for _, n := range treeNodes(t.entities) {
		parents[n.ID] = n.Parent
	}
	folded := false
	for parent := parents[nodeOfEntity(id)]; parent != ""; parent = parents[parent] {
		if !t.unfolded[parent] {
			t.unfolded[parent], folded = true, true
		}
	}
	if !folded {
		return nil
	}
	return t.show(t.entities)
}

func (t *entityTree) index(id api.EntityID) int {
	return slices.IndexFunc(t.entities, func(e session.Entity) bool { return e.ID == id })
}

// canEdit says if an entity is in the scene that is being edited.
func (t *entityTree) canEdit(id api.EntityID) bool {
	i := t.index(id)
	return i >= 0 && !t.entities[i].Running
}

// isPart says if an entity is in a placed template, and not the one at its top. The
// template decides where that is.
func (t *entityTree) isPart(id api.EntityID) bool {
	i := t.index(id)
	return i >= 0 && t.entities[i].Part
}

// choose selects an entity, or nothing.
func (t *entityTree) choose(id api.EntityID) {
	if t.view.Select(nodeOfEntity(id)) == nil {
		t.model.selected.Set(id)
	}
	if id.IsSet() {
		t.model.closeTable() // also if it was selected already
	}
}

func (t *entityTree) handlePointer(ui *fluidui.UI) {
	root := t.view.Root()
	root.OnPointer = func(event fluidui.PointerEvent) bool {
		bounds, _ := ui.Bounds(root.ID)
		node, _ := t.view.RowAt(bounds.X+event.X, bounds.Y+event.Y)
		id := t.entityOf(node)
		switch event.Phase {
		case fluidui.PointerPress:
			t.dragged, root.DragData = id, node
			root.Draggable = t.canEdit(id)
		case fluidui.PointerRelease:
			// Not on the press: that can be the start of a drag to a field of what is selected.
			if node == root.DragData {
				t.choose(id)
			}
		}
		return false
	}
	root.DragType, root.DropTypes, root.DropOnSelf = entityDrag, []string{entityDrag}, true
	root.CanDrop = func(event fluidui.DragEvent) bool {
		_, _, ok := t.place(t.dropAt(event))
		// With entities missing from the list, it is not clear where one would go.
		return ok && t.model.search.Get() == ""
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
			t.unfolded[nodeOfEntity(parent)] = true // or it would be out of sight
			t.choose(t.dragged)
			t.model.move(t.dragged, scene.Destination{Parent: parent, Before: before})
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
			if !e.Parent.IsSet() && !e.Running {
				id = nodeOfEntity(e.ID)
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
// comes before, which is none for the last place. It reports false if the
// entity cannot go there.
func (t *entityTree) place(drop fluidui.TreeDrop) (parent, before api.EntityID, ok bool) {
	on := t.entityOf(drop.ID)
	over := t.index(on)
	if !t.canEdit(on) || !t.canEdit(t.dragged) || t.isPart(t.dragged) {
		return api.NoEntity, api.NoEntity, false
	}
	for i := over; i >= 0; i = t.index(t.entities[i].Parent) {
		if t.entities[i].ID == t.dragged {
			return api.NoEntity, api.NoEntity, false // into itself
		}
	}
	parent = t.entities[over].Parent
	switch drop.Position {
	case fluidui.TreeDropInside:
		parent, before = on, api.NoEntity
	case fluidui.TreeDropBefore:
		if before = on; t.isPart(before) {
			before = t.next(over, parent) // what the scene adds comes after the parts
		}
	case fluidui.TreeDropAfter:
		// Right below an open parent is where its first child goes.
		if t.unfolded[drop.ID] && slices.ContainsFunc(t.entities, func(e session.Entity) bool { return e.Parent == on && e.ID != t.dragged && !e.Running }) {
			parent, over = on, -1
		}
		before = t.next(over, parent)
	default:
		return api.NoEntity, api.NoEntity, false
	}
	return parent, before, !t.isPart(parent)
}

// next returns the first entity after index i that has this parent, is not being dragged,
// and is not part of a placed template.
func (t *entityTree) next(i int, parent api.EntityID) api.EntityID {
	for _, e := range t.entities[i+1:] {
		if e.Parent == parent && e.ID != t.dragged && !e.Running && !e.Part {
			return e.ID
		}
	}
	return api.NoEntity
}

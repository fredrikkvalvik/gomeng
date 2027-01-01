package ui

import (
	"errors"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

type newKind int

const (
	nothingNew newKind = iota
	newScene
	newTemplate
	newGroup
)

// making is something new that has a row in the project already, where the user types its
// name.
type making struct {
	kind   newKind
	in3D   bool         // a scene begins with a camera, a sun and a ground
	copyOf paths.InGame // a scene begins as this one
	entity api.EntityID // a template is made of this one
	of     string       // the node that goes into the new group
	under  string       // the node that it is listed under; the heading if empty
}

const (
	newRow = "new:" // the ID of the node

	nameFieldID elementID = "new-name"
)

func (n making) heading() string {
	switch n.kind {
	case newTemplate:
		return templateNodes
	case newGroup:
		return headingOf(n.of)
	case nothingNew, newScene:
	}
	return sceneNodes
}

func (n making) mark() mark {
	switch n.kind {
	case newScene:
		return sceneMark
	case newTemplate:
		return templateMark
	case nothingNew, newGroup:
	}
	return mark{}
}

// withNewRow adds the row of something new, as the first one of those it is under.
func withNewRow(nodes []fluidui.TreeNode, n making) []fluidui.TreeNode {
	if n.kind == nothingNew {
		return nodes
	}
	nodes = slices.Clone(nodes)
	row := fluidui.TreeNode{ID: newRow, Parent: n.under, Text: " ", Icon: n.mark().icon}
	at := slices.IndexFunc(nodes, func(other fluidui.TreeNode) bool { return other.ID == n.under })
	if at < 0 {
		row.Parent = n.heading()
		if at = slices.IndexFunc(nodes, func(other fluidui.TreeNode) bool { return other.ID == row.Parent }); at < 0 {
			title := map[string]string{sceneNodes: "Scenes", templateNodes: "Templates"}[row.Parent]
			at = len(nodes)
			nodes = append(nodes, fluidui.TreeNode{ID: row.Parent, Text: title, Muted: true})
		}
	}
	nodes[at].Branch = true
	return slices.Insert(nodes, at+1, row)
}

func newProjectList(m *model) *projectList {
	return &projectList{
		m: m, folded: map[string]bool{}, dropped: fluidui.NewProperty(false),
		making: fluidui.NewProperty(making{}), name: fluidui.NewProperty(""),
	}
}

// begin shows the row for something new, with its name ready to type.
func (l *projectList) begin(n making) {
	m := l.m
	if !m.hasScene.Get() || !m.finishTyping() {
		return
	}
	m.finder.open.Set(false) // the row for it is in the project
	inside := m.inside.Get()
	m.clearSearch()
	m.showProject()
	l.back = inside
	if n.under == "" {
		n.under = n.heading()
	}
	for id := n.under; id != ""; id = l.node(id).Parent {
		delete(l.folded, id) // or the row would be out of sight
	}
	l.making.Set(n)
	m.typeIn(nameFieldID)
}

// makeTemplate makes a template of the selected entity.
func (m *model) makeTemplate(of thing) {
	if i := m.entityIndex(of.at.Entity); i >= 0 {
		m.list.name.Set(strings.ToLower(m.entities.Get()[i].Name))
		m.list.begin(making{kind: newTemplate, entity: of.at.Entity})
	}
}

// finish makes what the user has typed the name of. It returns false if that cannot be
// done, and the window says why. Without a name, nothing is made.
func (l *projectList) finish() bool {
	n, m := l.making.Get(), l.m
	name := strings.TrimSpace(l.name.Get())
	if n.kind == nothingNew {
		return true
	}
	if name == "" {
		l.end()
		return true
	}
	from := m.here()
	err := l.create(n, name)
	m.report(err)
	if err != nil {
		return false
	}
	l.end()
	if at := m.sceneFile.Get(); at != from.Scene {
		m.closeTable()
		m.outside.Set(false)
		m.cameFrom(from)
		m.focusLater(treeID)
	}
	return true
}

func (l *projectList) create(n making, name string) error {
	to := l.m.session()
	template := n.heading() == templateNodes
	under := ""
	if n.under != n.heading() {
		under = l.node(n.under).Text
	}
	var err error
	switch {
	case n.kind == newGroup:
		if slices.ContainsFunc(l.nodes, func(other fluidui.TreeNode) bool {
			return headingOf(other.ID) == n.heading() && other.Text == name
		}) {
			under = "" // it is there already, and stays where it is
		}
		err = to.PutUnder(template, l.node(n.of).Text, name)
	case template:
		var as api.TemplateRef
		if as, err = session.NewTemplateRef(name); err != nil {
			return err
		}
		name = as.String()
		if n.entity.IsSet() {
			err = to.MakeTemplate(n.entity, as)
		} else {
			err = to.NewTemplate(as)
		}
	default:
		var as api.SceneRef
		if as, err = session.NewSceneRef(name); err != nil {
			return err
		}
		name = as.String()
		if n.copyOf.IsSet() {
			err = to.CopyScene(n.copyOf, as)
		} else {
			err = to.NewScene(as, n.in3D)
		}
	}
	if err != nil || under == "" {
		return err
	}
	return to.PutUnder(template, name, under)
}

// end takes the row away, and goes back inside if the user was there.
func (l *projectList) end() {
	l.making.Set(making{})
	l.name.Set("")
	if l.back {
		l.back = false
		l.m.outside.Set(false)
		l.m.focusLater(treeID)
	} else {
		l.m.focusLater(projectListID)
	}
}

// nameField lies over the row of what is new.
func (l *projectList) nameField() fluidui.Element {
	row := fluidui.Computed(l.making, func(n making) string {
		if n.kind == nothingNew {
			return ""
		}
		return newRow
	})
	return rowNameField(nameFieldID, projectListID, &l.view, l.node, row, l.name, func() { l.finish() }, func() {
		l.m.report(nil)
		l.end()
	})
}

// rowNameField lies over a row of a tree, to type its name in: a tree of FluidUI has no such
// field. It shows while row has the ID of one.
func rowNameField(id, treeID elementID, view **fluidui.TreeView, node func(id string) fluidui.TreeNode, row fluidui.Ref[string], name *fluidui.Property[string], enter, escape func()) fluidui.Element {
	input := fluidui.Input().ID(string(id)).AccessibleName("Name").BindValue(name).Height(fluidui.Px(rowHeight)).
		Absolute(fluidui.Px(0), fluidui.Px(space), fluidui.Length{}, fluidui.Px(0)).
		BindVisible(fluidui.Computed(row, func(id string) bool { return id != "" }))
	input.Widget.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
		switch key {
		case fluidui.KeyEnter:
			enter()
		case fluidui.KeyEscape:
			escape()
		default:
			return false
		}
		return true
	}
	return input.WithBeforeLayout(func(ui *fluidui.UI, w *fluidui.Widget) {
		if row.Get() == "" {
			return
		}
		over := node(row.Get())
		bounds, ok := (*view).RowBounds(over.ID)
		list, shown := ui.Bounds(string(treeID))
		if !ok || !shown {
			return
		}
		depth := 0
		for id := over.Parent; id != ""; id = node(id).Parent {
			depth++
		}
		left := float64(depth)*listIndent + 24
		if over.Icon != 0 {
			left += markSize + 6
		}
		w.Flex.Top, w.Flex.Left = fluidui.Px(bounds.Y-list.Y), fluidui.Px(left)
	})
}

// typeIn gives the focus to a text field that shows with the next frame, with its text selected.
func (m *model) typeIn(id elementID) {
	if ui := m.ui.Load(); ui != nil {
		ui.Post(func() {
			if ui.Focus(string(id)) == nil {
				selectAll(ui, id)
			}
		})
	}
}

// register has the commands for what is in the list. Something new is listed under what the
// command is about.
func (l *projectList) register() {
	m := l.m
	group := command{id: groupCommand, label: "Put in a New Group", apart: true, stays: true, can: l.canGroup, do: l.newGroup}
	remove := deleteVerb.with(m.isOpen, m.deleteScene)
	remove.apart = true
	const startField, globalField api.FieldName = "Start", "Global" // of the settings
	start := command{id: startHereCommand, label: "Start with This Scene", apart: true, can: m.canHaveRole, do: m.giveRole(startField)}
	global := command{id: makeGlobalCommand, label: "Make Global", can: m.canHaveRole, do: m.giveRole(globalField)}
	twin := duplicateVerb.with(m.isOpen, l.newCopy)
	twin.labelOf, twin.stays = func(of thing) string { return "New Copy of " + string(filekind.NameOf(of.at.Scene)) }, true
	scene, template := addVerb.as("New Scene").with(m.isOpen, l.newScene(false)), addVerb.as("New Template").with(m.isOpen, l.newTemplate)
	scene.stays, template.stays = true, true
	scene3D := command{id: newScene3DCommand, label: "New Scene in 3D", stays: true, can: m.isOpen, do: l.newScene(true)}
	otherTemplate := command{id: newTemplateCommand, label: "New Template", stays: true, can: m.isOpen, do: l.newTemplate}

	m.commands.on(aScene, scene, scene3D, twin, start, global, group, m.usesCommand(), remove)
	m.commands.on(aTemplate, template, group, m.usesCommand(), remove)
	m.commands.on(aFile, m.usesCommand())
	m.commands.on(someScenes, scene, scene3D, group)
	m.commands.on(someTemplates, template, group)
	m.commands.on(theProject, scene, scene3D, otherTemplate)
}

// thing returns what a node is.
func (l *projectList) thing(node string) thing {
	if at, ok := placeOf(node); ok {
		return l.m.thingAt(at)
	}
	switch headingOf(node) {
	case sceneNodes:
		return thing{kind: someScenes, node: node}
	case templateNodes:
		return thing{kind: someTemplates, node: node}
	case dataNodes:
		return thing{kind: inert, node: node}
	}
	return thing{kind: theProject}
}

// nodeFor is the reverse of thing.
func nodeFor(of thing) string {
	if of.node != "" {
		return of.node
	}
	return nodeOf(of.at)
}

// under returns the node that something new is listed under. Nothing is under the global scene.
func (l *projectList) under(of thing) string {
	if of.kind == aScene && of.at.Scene == l.m.project.Get().global {
		return ""
	}
	return nodeFor(of)
}

func (l *projectList) newScene(in3D bool) func(of thing) {
	return func(of thing) { l.begin(making{kind: newScene, in3D: in3D, under: l.under(of)}) }
}

func (l *projectList) newTemplate(of thing) {
	l.begin(making{kind: newTemplate, under: l.under(of)})
}

func (l *projectList) newCopy(of thing) {
	l.begin(making{kind: newScene, copyOf: of.at.Scene, under: l.node(nodeFor(of)).Parent})
}

func (l *projectList) newGroup(of thing) {
	l.begin(making{kind: newGroup, of: nodeFor(of), under: l.node(nodeFor(of)).Parent})
}

func (l *projectList) canGroup(of thing) error {
	if err := l.m.isOpen(of); err != nil {
		return err
	}
	if l.m.search.Get() != "" {
		return errors.New("empty the search first")
	}
	if !l.canMove(nodeFor(of)) {
		return errors.New("this stays where it is")
	}
	return nil
}

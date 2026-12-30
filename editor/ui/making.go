package ui

import (
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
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
	in3D   bool   // a scene begins with a camera, a sun and a ground
	copyOf string // a scene begins as this one, by the name of its file
	entity string // a template is made of this one
	of     string // the node that goes into the new group
	under  string // the node that it is listed under; the heading if empty
}

const (
	newRow      = "new:" // the ID of the node
	nameFieldID = "new-name"
)

func (n making) heading() string {
	switch n.kind {
	case newTemplate:
		return templateNodes
	case newGroup:
		return headingOf(n.of)
	}
	return sceneNodes
}

func (n making) mark() mark {
	switch n.kind {
	case newScene:
		return sceneMark
	case newTemplate:
		return templateMark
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
	if ui := m.ui.Load(); ui != nil {
		ui.Post(func() {
			if ui.Focus(nameFieldID) == nil {
				selectAll(ui, nameFieldID)
			}
		})
	}
}

// makeTemplate makes a template of the selected entity.
func (m *model) makeTemplate() {
	id := m.selected.Get()
	i := slices.IndexFunc(m.entities.Get(), func(e session.Entity) bool { return e.ID == id && !e.Running })
	if i >= 0 {
		m.list.name.Set(strings.ToLower(m.entities.Get()[i].Name))
		m.list.begin(making{kind: newTemplate, entity: id})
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
	case n.entity != "":
		err = to.MakeTemplate(n.entity, name)
	case template:
		err = to.NewTemplate(name)
	case n.copyOf != "":
		err = to.CopyScene(n.copyOf, name)
	default:
		err = to.NewScene(name, n.in3D)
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
	input := fluidui.Input().ID(nameFieldID).AccessibleName("Name").BindValue(l.name).Height(fluidui.Px(rowHeight)).
		Absolute(fluidui.Px(0), fluidui.Px(space), fluidui.Length{}, fluidui.Px(0)).
		BindVisible(fluidui.Computed(l.making, func(n making) bool { return n.kind != nothingNew }))
	input.Widget.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
		switch key {
		case fluidui.KeyEnter:
			l.finish()
		case fluidui.KeyEscape:
			l.m.report(nil)
			l.end()
		default:
			return false
		}
		return true
	}
	return input.WithBeforeLayout(func(ui *fluidui.UI, w *fluidui.Widget) {
		row, ok := l.view.RowBounds(newRow)
		list, shown := ui.Bounds(projectListID)
		if !ok || !shown {
			return
		}
		depth := 0
		for id := l.node(newRow).Parent; id != ""; id = l.node(id).Parent {
			depth++
		}
		left := float64(depth)*listIndent + 24
		if l.node(newRow).Icon != 0 {
			left += markSize + 6
		}
		w.Flex.Top, w.Flex.Left = fluidui.Px(row.Y-list.Y), fluidui.Px(left)
	})
}

// The choices for something new.
const (
	choiceScene    = "scene"
	choiceScene3D  = "scene-3d"
	choiceCopy     = "copy"
	choiceTemplate = "template"
	choiceGroup    = "group"
	choiceDelete   = "delete"
)

var newOptions = []fluidui.SelectOption{
	{Value: choiceScene, Label: "New Scene"},
	{Value: choiceScene3D, Label: "New Scene in 3D"},
	{Value: choiceTemplate, Label: "New Template"},
}

// menuOptions is the menu of a row. What is made there is listed under it.
func (l *projectList) menuOptions() []fluidui.SelectOption {
	at, isFile := placeOf(l.clicked)
	var options []fluidui.SelectOption
	switch headingOf(l.clicked) {
	case sceneNodes:
		options = append(options, newOptions[0], newOptions[1])
		if isFile {
			options = append(options, fluidui.SelectOption{Value: choiceCopy, Label: "New Copy of " + plainTitle(at.Scene)})
		}
	case templateNodes:
		options = append(options, newOptions[2])
	case dataNodes:
		return nil
	default:
		return newOptions
	}
	if l.canMove(l.clicked) {
		options = append(options, fluidui.SelectOption{Kind: fluidui.MenuSeparator}, fluidui.SelectOption{Value: choiceGroup, Label: "Put in a New Group"})
	}
	if p := l.m.project.Get(); isFile {
		options = append(options, fluidui.SelectOption{Kind: fluidui.MenuSeparator},
			fluidui.SelectOption{Value: choiceDelete, Label: "Delete", Disabled: at.Scene == p.start || at.Scene == p.global})
	}
	return options
}

// act does what was picked in the menu of a row, or in the one of the plus.
func (l *projectList) act(choice string) {
	clicked := l.clicked
	l.clicked = ""
	under := clicked
	if under == sceneNodes+l.m.project.Get().global {
		under = ""
	}
	switch choice {
	case choiceScene, choiceScene3D:
		l.begin(making{kind: newScene, in3D: choice == choiceScene3D, under: under})
	case choiceCopy:
		at, _ := placeOf(clicked)
		l.begin(making{kind: newScene, copyOf: at.Scene, under: l.node(clicked).Parent})
	case choiceTemplate:
		l.begin(making{kind: newTemplate, under: under})
	case choiceGroup:
		l.begin(making{kind: newGroup, of: under, under: l.node(under).Parent})
	case choiceDelete:
		at, _ := placeOf(clicked)
		l.m.askToDelete(at.Scene)
	}
}

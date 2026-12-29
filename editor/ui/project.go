package ui

import (
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const (
	projectListID = "project-list"
	listIndent    = 14
)

// contents is what there is in a game: scenes, templates and tables of data.
type contents struct {
	scenes, templates, unsaved []string
	start, global              string // names of scenes
	tables                     []tableLine
}

type tableLine struct {
	name     string
	entries  int
	readOnly bool
}

func contentsOf(v session.View) contents {
	p := contents{scenes: v.Scenes, templates: v.Templates, unsaved: v.UnsavedScenes, start: v.StartScene, global: v.GlobalScene}
	for _, t := range v.Tables {
		p.tables = append(p.tables, tableLine{t.Name, len(t.Entries), t.ReadOnly != ""})
	}
	return p
}

// isTemplateFile says so of the name of a scene or template.
func isTemplateFile(name string) bool { return strings.HasPrefix(name, scene.TemplateDir) }

// plainTitle is the name of a scene or template where its icon says which of them it is.
func plainTitle(name string) string {
	return strings.TrimPrefix(session.SceneTitle(name), scene.TemplateDir+"/")
}

func (m *model) markOf(at session.Place) mark {
	p := m.project.Get()
	switch {
	case at.Table != "":
		return dataMark
	case isTemplateFile(at.Scene):
		return templateMark
	case at.Scene == p.global:
		return globalMark
	case at.Scene == p.start:
		return startMark
	}
	return sceneMark
}

// projectPane is the project, or what is inside the open scene or template.
func projectPane(m *model) fluidui.Element {
	outside := fluidui.Computed(m.inside, func(in bool) bool { return !in })
	add := fluidui.NewDropdownMenu("", fluidui.DropdownMenuProps{Variant: fluidui.Ghost, OnAction: func(choice string) {
		if choice == "template" {
			m.askForName(true)
		} else {
			m.newScene()
		}
	}}).ID("make").Icon("plus").AccessibleName("New").WithTooltip("New").Size(26, rowHeight).Options([]fluidui.SelectOption{
		{Value: "scene", Label: "New Scene…"},
		{Value: "template", Label: "New Template…"},
	}).BindEnabled(m.hasScene)
	icon := fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
		m.markOf(session.Place{Scene: m.sceneFile.Get()}).paint(r, bounds)
	}).Size(markSize, markSize).NoShrink()
	return fluidui.FlexColumn(
		fluidui.FlexRow(add).Padding(space).NoShrink().BindVisible(outside),
		fluidui.FlexColumn(
			fluidui.FlexRow(
				iconButton("outside", "arrow-left", "Show the project", m.showProject),
				icon,
				fluidui.Text("").ID("inside").BindText(fluidui.Computed(m.sceneFile, plainTitle)).Weight(600).Truncate().Grow(1),
			).Gap(space).Padding(space, space, 0, space).Align(fluidui.AlignCenter).NoShrink(),
			entityButtons(m),
		).NoShrink().BindVisible(m.inside),
		searchField(m),
		line(),
		fluidui.FlexColumn(tree(m)).Grow(1).Basis(fluidui.Px(0)).BindVisible(m.inside),
		fluidui.FlexColumn(m.list.element()).Grow(1).Basis(fluidui.Px(0)).BindVisible(outside),
	)
}

// showProject leaves the inside of a scene. That stays in the middle.
func (m *model) showProject() {
	m.panels.reveal(projectView)
	m.outside.Set(true)
	m.focusLater(projectListID)
}

// focusLater gives the focus to something that shows with the next frame.
func (m *model) focusLater(id string) {
	if ui := m.ui.Load(); ui != nil {
		ui.Post(func() { ui.RestoreFocus(id) }) // without a ring after a click
	}
}

// projectList is the list of everything in the game. It is for the UI thread only.
type projectList struct {
	m      *model
	view   *fluidui.TreeView
	nodes  []fluidui.TreeNode
	marks  map[string]treeMark
	folded map[string]bool // by the ID of the node
}

// The IDs of nodes begin with one of these, and the name of the file or table follows.
// Alone, it is the ID of the heading.
const (
	sceneNodes    = "scene:"
	templateNodes = "template:"
	dataNodes     = "data:"
)

func nodeOf(at session.Place) string {
	switch {
	case at.Table != "":
		return dataNodes + at.Table
	case at.Scene == "":
		return ""
	case isTemplateFile(at.Scene):
		return templateNodes + at.Scene
	}
	return sceneNodes + at.Scene
}

// placeOf is the reverse of nodeOf. It is false for a heading.
func placeOf(node string) (at session.Place, ok bool) {
	kind, name, _ := strings.Cut(node, ":")
	if name == "" {
		return at, false
	}
	if kind+":" == dataNodes {
		return session.Place{Table: name}, true
	}
	return session.Place{Scene: name}, true
}

func (l *projectList) element() fluidui.Element {
	m := l.m
	element := fluidui.NewTreeView(fluidui.TreeViewOptions{
		RowHeight: rowHeight, TextSize: 12, Indent: listIndent, ManualPress: true,
		OnActivate: l.open,
		OnExpand: func(change fluidui.TreeExpansion) {
			if m.search.Get() == "" {
				l.folded[change.ID] = !change.Expanded
			}
		},
	}).ID(projectListID).Into(&l.view).Grow(1)
	l.nodes = nil
	element = bind(element, fluidui.Computed2(m.project, m.search, projectNodes), fluidui.Target[[]fluidui.TreeNode]{
		Name: "project", OneWay: true,
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, nodes []fluidui.TreeNode) error { return l.show(nodes) },
	})
	element = bind(element, fluidui.Computed2(m.middle, m.sceneFile, inMiddle), fluidui.Target[session.Place]{
		Name: "open", OneWay: true,
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, _ session.Place) error { return l.selectOpen() },
	})
	return whenShown(element, func(ui *fluidui.UI, _ string) {
		inkIcons(ui, l.view, listIndent, func() map[string]treeMark { return l.marks })
		root := l.view.Root()
		root.OnPointer = func(event fluidui.PointerEvent) bool {
			if event.Phase == fluidui.PointerPress {
				bounds, _ := ui.Bounds(root.ID)
				if id, ok := l.view.RowAt(bounds.X+event.X, bounds.Y+event.Y); ok {
					l.open(id)
				}
			}
			return false
		}
	})
}

func (l *projectList) show(nodes []fluidui.TreeNode) error {
	if reflect.DeepEqual(nodes, l.nodes) {
		return nil // the view of the session is new several times a second
	}
	var open []string
	for _, n := range nodes {
		if n.Branch && (!l.folded[n.ID] || l.m.search.Get() != "") {
			open = append(open, n.ID)
		}
	}
	if err := l.view.SetTree(nodes, open); err != nil {
		return err
	}
	l.nodes = nodes
	l.marks = treeMarks(nodes, func(id string) (mark, bool) {
		at, ok := placeOf(id)
		return l.m.markOf(at), ok
	})
	return l.selectOpen()
}

// selectOpen marks what is in the middle.
func (l *projectList) selectOpen() error {
	id := nodeOf(inMiddle(l.m.middle.Get(), l.m.sceneFile.Get()))
	if !slices.ContainsFunc(l.nodes, func(n fluidui.TreeNode) bool { return n.ID == id }) {
		id = "" // a search can leave it out
	}
	return l.view.Select(id)
}

// open goes to what a node is, or folds a heading.
func (l *projectList) open(id string) {
	at, ok := placeOf(id)
	if !ok {
		l.folded[id] = !l.folded[id]
		l.m.report(l.view.SetExpanded(id, !l.folded[id]))
		return
	}
	l.m.visit(at)
	if l.m.inside.Get() {
		l.m.focusLater(treeID)
	}
}

// projectNodes returns the list. With a search, it has only the names that contain that.
func projectNodes(p contents, search string) []fluidui.TreeNode {
	var nodes []fluidui.TreeNode
	section := func(id, title string, inside []fluidui.TreeNode) {
		inside = slices.DeleteFunc(inside, func(n fluidui.TreeNode) bool {
			return !strings.Contains(strings.ToLower(n.Text), strings.ToLower(search))
		})
		if len(inside) == 0 {
			return
		}
		nodes = append(nodes, fluidui.TreeNode{ID: id, Text: title, Branch: true, Muted: true})
		for _, n := range inside {
			n.Parent = id
			nodes = append(nodes, n)
		}
	}
	file := func(kind, name, text string, m mark) fluidui.TreeNode {
		n := fluidui.TreeNode{ID: kind + name, Text: text, Icon: m.icon}
		if slices.Contains(p.unsaved, name) {
			n.Detail = "•"
		}
		return n
	}
	var scenes, templates, tables []fluidui.TreeNode
	for _, name := range p.scenes {
		switch title := session.SceneTitle(name); name {
		case p.global:
			scenes = slices.Insert(scenes, 0, file(sceneNodes, name, title, globalMark))
		case p.start:
			scenes = append(scenes, file(sceneNodes, name, title, startMark))
		default:
			scenes = append(scenes, file(sceneNodes, name, title, sceneMark))
		}
	}
	for _, name := range p.templates {
		templates = append(templates, file(templateNodes, name, plainTitle(name), templateMark))
	}
	for _, t := range p.tables {
		tables = append(tables, fluidui.TreeNode{ID: dataNodes + t.name, Text: t.name, Icon: dataMark.icon, Detail: strconv.Itoa(t.entries), Muted: t.readOnly})
	}
	section(sceneNodes, "Scenes", scenes)
	section(templateNodes, "Templates", templates)
	section(dataNodes, "Data", tables)
	return nodes
}

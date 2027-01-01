package ui

import (
	"cmp"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

const (
	projectListID elementID = "project-list"
	projectMenuID elementID = "project-menu"
	outsideID     elementID = "outside"
	enterID       elementID = "enter"

	projectDrag = "project" // what is dragged, for FluidUI
	listIndent  = 14
)

// contents is what there is in a game: scenes, templates and tables of data.
type contents struct {
	scenes, templates, unsaved []paths.InGame
	start, global              paths.InGame // of the scenes
	tables                     []tableLine
	hasSettings                bool
	names                      session.Names
}

// settingsTitle is what the user calls the settings of the game.
const settingsTitle = "Game settings"

type tableLine struct {
	name     api.TableName
	entries  int
	readOnly bool
}

func contentsOf(v session.View) contents {
	p := contents{scenes: v.Scenes, templates: v.Templates, unsaved: v.UnsavedScenes, start: v.StartScene, global: v.GlobalScene, names: v.Names}
	for _, t := range v.Tables {
		if t.Name == api.SettingsTable {
			p.hasSettings = true
			continue
		}
		p.tables = append(p.tables, tableLine{t.Name, len(t.Entries), t.ReadOnly != ""})
	}
	return p
}

// isTemplate says so of a scene or template.
func isTemplate(file paths.InGame) bool { return filekind.Of(file) == api.RefTemplate }

func (m *model) markOf(at session.Place) mark {
	p := m.project.Get()
	switch {
	case at.Table == api.SettingsTable:
		return settingsMark
	case at.Table.IsSet():
		return dataMark
	case isTemplate(at.Scene):
		return templateMark
	case at.Scene == p.global:
		return globalMark
	case at.Scene == p.start:
		return startMark
	}
	return sceneMark
}

// above returns the names that a scene or template is listed under, the closest one last.
func (p contents) above(file paths.InGame) (names []string) {
	under := p.names.Scenes
	if isTemplate(file) {
		under = p.names.Templates
	}
	for title := string(filekind.NameOf(file)); under[title] != "" && !goesInCircles(title, under); {
		title = under[title]
		names = append(names, title)
	}
	slices.Reverse(names)
	return names
}

// top returns the node that stays above the others: the global scene, or nothing.
func (p contents) top() string { return nodeOf(session.Place{Scene: p.global}) }

// projectPane is the project, or what is inside the open scene or template.
func projectPane(m *model) fluidui.Element {
	outside := fluidui.Computed(m.inside, func(in bool) bool { return !in })
	inProject := thing{kind: theProject}
	add := fluidui.NewDropdownMenu("", fluidui.DropdownMenuProps{Variant: fluidui.Ghost, OnAction: func(id string) { m.act(commandID(id), inProject) }}).
		ID("make").Icon(lucide.Plus.Name()).AccessibleName("New").WithTooltip("New").WithTooltipOptions(tips).Size(26, rowHeight).BindEnabled(m.hasScene).
		BindOptions(fluidui.Computed(m.hasScene, func(bool) []fluidui.SelectOption { return m.optionsOf(inProject) }))
	icon := fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
		m.markOf(session.Place{Scene: m.sceneFile.Get()}).paint(r, bounds)
	}).Size(markSize, markSize).NoShrink()
	return fluidui.FlexColumn(
		fluidui.FlexRow(add).Padding(space).NoShrink().BindVisible(outside),
		fluidui.FlexColumn(
			fluidui.FlexRow(
				iconButton(outsideID, lucide.ArrowLeft, "Show the project", m.showProject),
				icon,
				fluidui.Text("").ID("inside").BindText(fluidui.Computed(m.sceneFile, func(file paths.InGame) string { return string(filekind.NameOf(file)) })).Weight(600).Truncate().Grow(1),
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
func (m *model) focusLater(id elementID) {
	if ui := m.ui.Load(); ui != nil {
		ui.Post(func() { ui.RestoreFocus(string(id)) }) // without a ring after a click
	}
}

// projectList is the list of everything in the game. It is for the UI thread only.
type projectList struct {
	m      *model
	view   *fluidui.TreeView
	nodes  []fluidui.TreeNode
	marks  map[string]treeMark
	folded map[string]bool // by the ID of the node

	pressed string                  // the node under the pointer, while that can be a click or a drag
	dropped *fluidui.Property[bool] // never set: a binding is the way to hear of drags

	making *fluidui.Property[making]
	name   *fluidui.Property[string] // of what is being made
	back   bool                      // the user was inside a scene before that
}

// The IDs of nodes begin with one of these, and the file or the name of the table follows.
// Alone, it is the ID of the heading.
const (
	sceneNodes    = "scene:"
	templateNodes = "template:"
	dataNodes     = "data:"
	groupNodes    = "group:" // followed by one of the others
)

func nodeOf(at session.Place) string {
	switch {
	case at.Table.IsSet():
		return dataNodes + string(at.Table)
	case !at.Scene.IsSet():
		return ""
	case isTemplate(at.Scene):
		return templateNodes + string(at.Scene)
	}
	return sceneNodes + string(at.Scene)
}

// placeOf is the reverse of nodeOf. It is false for a heading or group.
func placeOf(node string) (at session.Place, ok bool) {
	kind, name, _ := strings.Cut(node, ":")
	if name == "" || kind+":" == groupNodes {
		return at, false
	}
	if kind+":" == dataNodes {
		return session.Place{Table: api.NewTableName(name)}, true
	}
	return session.Place{Scene: paths.NewInGame(name)}, true
}

func (l *projectList) element() fluidui.Element {
	m := l.m
	element := fluidui.NewTreeView(fluidui.TreeViewOptions{
		RowHeight: rowHeight, TextSize: 12, Indent: listIndent, ManualPress: true,
		OnActivate: l.enter,
		OnExpand: func(change fluidui.TreeExpansion) {
			if m.search.Get() == "" {
				l.folded[change.ID] = !change.Expanded
			}
		},
	}).ID(string(projectListID)).Into(&l.view).Grow(1)
	l.nodes = nil
	element = bind(element, fluidui.Computed2(fluidui.Computed2(m.project, m.search, projectNodes), l.making, withNewRow), fluidui.Target[[]fluidui.TreeNode]{
		Name: "project", OneWay: true,
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, nodes []fluidui.TreeNode) error { return l.show(nodes) },
	})
	element = bind(element, fluidui.Computed2(m.middle, m.sceneFile, inMiddle), fluidui.Target[session.Place]{
		Name: "open", OneWay: true,
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, _ session.Place) error { return l.selectOpen() },
	})
	element = bind(element, l.dropped, fluidui.Target[bool]{
		Name: "drag", Apply: func(*fluidui.UI, *fluidui.Widget, bool) error { return nil },
		Read: func(_ *fluidui.UI, _ *fluidui.Widget, event fluidui.Event) (bool, bool) {
			l.handleDrag(event)
			return false, false
		},
	})
	element = whenShown(element, func(ui *fluidui.UI, _ elementID) {
		inkIcons(ui, l.view, listIndent, func() map[string]treeMark { return l.marks })
		l.handlePointer(ui)
	})
	menu := m.commandMenu(projectMenuID, element, func(x, y float64) thing {
		node, _ := l.view.RowAt(x, y)
		return l.thing(node)
	})
	return l.withEnterButton(menu, l.nameField())
}

// enterButton is where the button at the end of a row is in the list, if all of that row is in view.
type enterButton struct {
	shown     bool
	left, top float64
}

// withEnterButton puts a button at the end of the row of the scene or template in the middle.
func (l *projectList) withEnterButton(list, nameField fluidui.Element) fluidui.Element {
	m := l.m
	place := fluidui.NewProperty(enterButton{})
	button := iconButton(enterID, lucide.ArrowRight, "Show its entities", func() { l.enter(nodeOf(session.Place{Scene: m.sceneFile.Get()})) }).
		Absolute(fluidui.Px(0), fluidui.Length{}, fluidui.Length{}, fluidui.Px(0)).
		BindVisible(fluidui.Computed(place, func(at enterButton) bool { return at.shown })).
		WithBeforeLayout(func(_ *fluidui.UI, w *fluidui.Widget) {
			at := place.Get()
			w.Flex.Left, w.Flex.Top = fluidui.Px(at.left), fluidui.Px(at.top)
		})
	button.Widget.PaintControl = paintEnter
	// The row can move without a new layout: the user scrolls, or folds something.
	return inFrames(fluidui.FlexColumn(list, button, nameField).Grow(1), func(ui *fluidui.UI) bool {
		var now enterButton
		if at := inMiddle(m.middle.Get(), m.sceneFile.Get()); !at.Table.IsSet() && l.making.Get().kind == nothingNew {
			row, ok := l.view.RowBounds(nodeOf(at))
			if view, _ := ui.Bounds(string(projectListID)); ok && row.Y >= view.Y && row.Y+row.H <= view.Y+view.H {
				painted, _ := ui.Bounds(string(projectListID + "::rows")) // leaves room for the scroll bar
				now = enterButton{shown: true, left: painted.X + painted.W - space - button.Widget.Bounds.W - view.X, top: row.Y - view.Y}
			}
		}
		if now == place.Get() {
			return false
		}
		place.Set(now)
		return true
	}, nil)
}

// paintEnter paints the button as a part of its row: an arrow without a box, which is faint until the
// pointer or the keyboard is on it.
func paintEnter(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
	ink := r.Theme.MutedForeground
	if s.Hovered || s.Focused {
		ink = r.Theme.Foreground
	}
	b := w.Bounds
	// A long name ends before the arrow: this is the color of a selected row, inside of its border.
	// Edges between two pixels would show.
	left, right := math.Ceil(b.X), math.Floor(b.X+b.W-3)
	behind := fluidui.Rect{X: left, Y: math.Ceil(b.Y + 3), W: right - left, H: b.H - 6}
	r.Fill(behind, 0, r.Theme.Background)
	r.Fill(behind, 0, r.Theme.Selected())
	// It fails only for an icon that does not exist.
	_ = r.DrawIcon(fluidui.Rect{X: b.X + (b.W-markSize)/2, Y: b.Y + (b.H-markSize)/2, W: markSize, H: markSize}, lucide.ArrowRight,
		fluidui.IconOptions{Color: ink, StrokeWidth: 1.75, AbsoluteStrokeWidth: true})
	return true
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
		if id == newRow {
			m := l.making.Get().mark()
			return m, m.icon != 0
		}
		at, ok := placeOf(id)
		return l.m.markOf(at), ok
	})
	return l.selectOpen()
}

// selectOpen marks what is in the middle.
func (l *projectList) selectOpen() error {
	if l.making.Get().kind != nothingNew {
		return l.view.Select(newRow) // which brings it into view
	}
	id := nodeOf(inMiddle(l.m.middle.Get(), l.m.sceneFile.Get()))
	if !slices.ContainsFunc(l.nodes, func(n fluidui.TreeNode) bool { return n.ID == id }) {
		id = "" // a search can leave it out
	}
	return l.view.Select(id)
}

func (l *projectList) handlePointer(ui *fluidui.UI) {
	root := l.view.Root()
	at := func(event fluidui.PointerEvent) string { return pressedRow(ui, l.view, l.nodes, event) }
	root.OnPointer = func(event fluidui.PointerEvent) bool {
		switch event.Phase {
		case fluidui.PointerPress:
			l.pressed = at(event)
			root.Draggable = l.canMove(l.pressed)
		case fluidui.PointerRelease:
			if id := l.pressed; id != "" && id == at(event) {
				l.pressed = ""
				if _, ok := placeOf(id); ok && l.m.clicks.isDouble(id) {
					l.enter(id)
				} else {
					l.open(id)
				}
			}
		}
		return false // it may be the start of a drag
	}
	root.DragType, root.DropTypes, root.DropOnSelf = projectDrag, []string{projectDrag}, true
	root.CanDrop = func(event fluidui.DragEvent) bool { _, ok := l.dropAt(event); return ok }
	root.DragPaint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		r.Button(bounds, l.node(l.pressed).Text, fluidui.Outline, fluidui.State{})
	}
}

// pressedRow returns the ID of the node in a tree that a press or a release is on, or nothing.
func pressedRow(ui *fluidui.UI, view *fluidui.TreeView, nodes []fluidui.TreeNode, event fluidui.PointerEvent) string {
	bounds, _ := ui.Bounds(view.Root().ID)
	id, ok := view.RowAt(bounds.X+event.X, bounds.Y+event.Y)
	if !ok {
		return ""
	}
	n, depth := nodeWith(nodes, id), 0
	if !n.Branch && !slices.ContainsFunc(nodes, func(other fluidui.TreeNode) bool { return other.Parent == id }) {
		return id
	}
	for parent := n.Parent; parent != ""; parent = nodeWith(nodes, parent).Parent {
		depth++
	}
	if event.X < float64(depth)*listIndent+28 {
		return "" // the arrow, which the tree handles
	}
	return id
}

func (l *projectList) node(id string) fluidui.TreeNode { return nodeWith(l.nodes, id) }

// canMove says if a node can go under another name: a scene, a template, or a group of
// those. The global scene stays on top. With a search, it is not clear where things are.
func (l *projectList) canMove(id string) bool {
	kind := headingOf(id)
	return id != kind && (kind == sceneNodes || kind == templateNodes) && id != l.m.project.Get().top() && l.m.search.Get() == ""
}

// headingOf returns the ID of the heading that a node belongs to.
func headingOf(id string) string {
	kind, _, _ := strings.Cut(strings.TrimPrefix(id, groupNodes), ":")
	return kind + ":"
}

// dropAt returns the node that what is dragged would be listed under. Below all rows, that
// is the heading.
func (l *projectList) dropAt(drag fluidui.DragEvent) (under string, ok bool) {
	under, ok = l.view.RowAt(drag.X, drag.Y)
	if !ok {
		under = headingOf(l.pressed)
	}
	if headingOf(under) != headingOf(l.pressed) || under == l.m.project.Get().top() {
		return "", false
	}
	for id := under; id != ""; id = l.node(id).Parent {
		if id == l.pressed {
			return "", false // into itself
		}
	}
	return under, true
}

func (l *projectList) handleDrag(event fluidui.Event) {
	drag, _ := event.Value.(fluidui.DragEvent)
	switch event.Type {
	case fluidui.DragEnter, fluidui.DragOver:
		if under, ok := l.dropAt(drag); ok {
			l.view.SetDrop(fluidui.TreeDrop{ID: under, Position: fluidui.TreeDropInside})
		} else {
			l.view.SetDrop(fluidui.TreeDrop{})
		}
	case fluidui.Drop:
		if under, ok := l.dropAt(drag); ok {
			l.putUnder(l.pressed, under)
		}
	case fluidui.DragLeave, fluidui.DragEnd:
		l.view.SetDrop(fluidui.TreeDrop{})
	}
}

// putUnder lists a node under another, or on top if that is the heading.
func (l *projectList) putUnder(id, under string) {
	name := ""
	if under != headingOf(under) {
		name = l.node(under).Text
	}
	delete(l.folded, under) // or it would be out of sight
	l.m.report(l.m.session().PutUnder(headingOf(id) == templateNodes, l.node(id).Text, name))
}

// open shows what a node is in the middle, and stays in the list. It folds a heading.
func (l *projectList) open(id string) {
	at, ok := placeOf(id)
	if !ok {
		l.folded[id] = !l.folded[id]
		l.m.report(l.view.SetExpanded(id, !l.folded[id]))
		return
	}
	from := l.m.here()
	l.m.outside.Set(true) // it is not while a table is in the middle
	if l.m.bring(at) {
		l.m.cameFrom(from)
	}
}

// enter goes to what a node is, and to the entities of a scene. It folds a heading.
func (l *projectList) enter(id string) {
	at, ok := placeOf(id)
	if !ok {
		l.open(id)
		return
	}
	l.m.visit(at)
	if l.m.inside.Get() {
		l.m.focusLater(treeID)
	}
}

// projectNodes returns the list. With a search, it has only the names that this finds,
// and what those are under.
func projectNodes(p contents, search string) []fluidui.TreeNode {
	node := func(file paths.InGame, m mark) fluidui.TreeNode {
		n := fluidui.TreeNode{ID: nodeOf(session.Place{Scene: file}), Text: string(filekind.NameOf(file)), Icon: m.icon}
		if slices.Contains(p.unsaved, file) {
			n.Detail = "•"
		}
		return n
	}
	var settings, scenes, templates, tables []fluidui.TreeNode
	if p.hasSettings {
		settings = []fluidui.TreeNode{{ID: nodeOf(gameSettings), Text: settingsTitle, Icon: settingsMark.icon}}
	}
	for _, file := range p.scenes {
		var m mark
		switch file {
		case p.global:
			m = globalMark
		case p.start:
			m = startMark
		default:
			m = sceneMark
		}
		scenes = append(scenes, node(file, m))
	}
	for _, file := range p.templates {
		templates = append(templates, node(file, templateMark))
	}
	for _, t := range p.tables {
		tables = append(tables, fluidui.TreeNode{ID: nodeOf(session.Place{Table: t.name}), Text: string(t.name), Icon: dataMark.icon, Detail: strconv.Itoa(t.entries), Muted: t.readOnly})
	}
	nodes := slices.Concat(
		settings,
		section(sceneNodes, "Scenes", p.top(), scenes, p.names.Scenes),
		section(templateNodes, "Templates", "", templates, p.names.Templates),
		section(dataNodes, "Data", "", tables, nil))
	return matching(nodes, search, func(id string) bool { _, ok := placeOf(id); return !ok })
}

// section returns a heading and what is under it, in order. under says by its name what a
// node is listed under. first is the node on top.
func section(heading, title, first string, nodes []fluidui.TreeNode, under map[string]string) []fluidui.TreeNode {
	if len(nodes) == 0 {
		return nil
	}
	ids := map[string]string{} // by name
	for _, n := range nodes {
		ids[n.Text] = n.ID
	}
	// More names can turn up on the way: those that only group others.
	for i := 0; i < len(nodes); i++ {
		name := under[nodes[i].Text]
		if name == "" || goesInCircles(nodes[i].Text, under) {
			nodes[i].Parent = heading
			continue
		}
		if ids[name] == "" {
			ids[name] = groupNodes + heading + name
			nodes = append(nodes, fluidui.TreeNode{ID: ids[name], Text: name, Muted: true})
		}
		nodes[i].Parent = ids[name]
	}
	slices.SortStableFunc(nodes, func(a, b fluidui.TreeNode) int {
		if (a.ID == first) != (b.ID == first) {
			if a.ID == first {
				return -1
			}
			return 1
		}
		return compareNames(a.Text, b.Text)
	})
	parents := map[string]bool{}
	for _, n := range nodes {
		parents[n.Parent] = true
	}
	for i := range nodes {
		nodes[i].Branch = parents[nodes[i].ID]
	}
	return append([]fluidui.TreeNode{{ID: heading, Text: title, Branch: true, Muted: true}}, nodes...)
}

// goesInCircles says if a name is in the end under itself. Two people can cause that, each
// with one change.
func goesInCircles(name string, under map[string]string) bool {
	at := name
	for range len(under) {
		if at = under[at]; at == name {
			return true
		}
	}
	return false
}

// compareNames sorts names as people do: capitals do not matter, and 2 comes before 10.
func compareNames(a, b string) int {
	x, y := strings.ToLower(a), strings.ToLower(b)
	for x != "" && y != "" {
		n, m := digits(x), digits(y)
		if n == 0 || m == 0 {
			if x[0] != y[0] {
				return cmp.Compare(x[0], y[0])
			}
			x, y = x[1:], y[1:]
			continue
		}
		number, other := strings.TrimLeft(x[:n], "0"), strings.TrimLeft(y[:m], "0")
		if by := cmp.Or(cmp.Compare(len(number), len(other)), cmp.Compare(number, other)); by != 0 {
			return by
		}
		x, y = x[n:], y[m:]
	}
	return cmp.Or(cmp.Compare(len(x), len(y)), cmp.Compare(a, b))
}

// digits returns how many a text begins with.
func digits(text string) int { return len(text) - len(strings.TrimLeft(text, "0123456789")) }

package ui

import (
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// panelView is something that a panel can show. It is made again for every panel that it
// goes to, so what must stay is in the model.
type panelView struct {
	name, title string                   // the first one is for the settings
	controls    func() []fluidui.Element // next to the title; can be nil
	content     func(*fluidui.UI) fluidui.Element
	home        string // the panel where it opens when it is in none
}

// The names of the views that are always there. A table of data has its own name after
// tableViews.
const (
	projectView   = "project"
	inspectorView = "inspector"
	filesView     = "files"
	previewView   = "preview"
	logView       = "log"
	tableViews    = "data/"
)

// The panels are around what is open, which is in the middle.
const (
	leftPanel   = "left"
	rightPanel  = "right"
	bottomPanel = "bottom"
)

var panelNames = []string{leftPanel, rightPanel, bottomPanel}

const (
	panesID  = "panes"  // the panels at the sides, and what is between them
	centreID = "centre" // the middle and the panel below it
	middleID = "middle"

	inspectorPartsID = "inspector-parts" // the preview and the fields below it
	previewPaneID    = "preview-pane"
	inspectorID      = "inspector"
)

// edgesOf are what has edges to drag.
var edgesOf = []string{panesID, centreID, inspectorPartsID}

// firstLayout is what the window looks like until the user changes it.
var firstLayout = session.Layout{
	Left:   session.Panel{View: projectView, Size: 17},
	Right:  session.Panel{View: inspectorView, Size: 31},
	Bottom: session.Panel{View: filesView, Size: 30},

	Preview: 30,
}

// panels are what is around the middle. Which view is where is a setting.
type panels struct {
	m      *model
	layout *fluidui.Property[session.Layout]
	keep   func(session.Layout) // remembers it
	reset  func() session.Layout
	share  func(session.Layout) error
	views  fluidui.Ref[[]panelView] // all there are
	tables map[string]*dataTable    // those that a panel shows, by their name; for the UI thread only
}

func newPanels(m *model) *panels {
	return &panels{
		m: m, layout: fluidui.NewProperty(firstLayout), tables: map[string]*dataTable{},
		keep:  func(session.Layout) {},
		reset: func() session.Layout { return firstLayout },
		share: func(session.Layout) error { return nil },
		views: fluidui.Computed(m.tables, func(tables []session.Table) []panelView { return viewsFor(m, tables) }),
	}
}

// viewsFor returns every view that a panel can show in a game with these tables.
func viewsFor(m *model, tables []session.Table) []panelView {
	views := []panelView{
		{name: projectView, title: "Project", home: leftPanel, content: func(*fluidui.UI) fluidui.Element { return projectPane(m) }},
		{name: inspectorView, title: "Inspector", home: rightPanel, content: func(*fluidui.UI) fluidui.Element {
			return m.shownEntry.above(inspector(m))
		}},
		{name: previewView, title: "Preview", home: bottomPanel, content: func(*fluidui.UI) fluidui.Element { return m.shownEntry.element(m.shownEntry.large) }},
		{name: filesView, title: "Files", home: bottomPanel, controls: func() []fluidui.Element { return filesControls(m) }, content: func(*fluidui.UI) fluidui.Element { return filesPane(m) }},
		{name: logView, title: "Log", home: bottomPanel, controls: func() []fluidui.Element { return logControls(m) }, content: func(*fluidui.UI) fluidui.Element { return logList(m) }},
	}
	for _, t := range tables {
		views = append(views, tableViewOf(m, t.Name))
	}
	return views
}

// tableViewOf shows one table, which is not in the middle then.
func tableViewOf(m *model, name string) panelView {
	var t *dataTable
	return panelView{
		name: tableViews + name, title: name, home: bottomPanel,
		controls: func() []fluidui.Element {
			t = newDataTable(m, gridID+"/"+name, fluidui.NewProperty(name))
			m.panels.tables[name] = t
			return t.controls("table/" + name)
		},
		content: func(*fluidui.UI) fluidui.Element { return t.element() },
	}
}

// panelIn returns one of the panels of a layout, by its name.
func panelIn(l *session.Layout, name string) *session.Panel {
	switch name {
	case leftPanel:
		return &l.Left
	case rightPanel:
		return &l.Right
	}
	return &l.Bottom
}

// change makes a new layout of the one there is, and remembers it.
func (p *panels) change(how func(*session.Layout)) {
	l := p.layout.Get()
	how(&l)
	if l != p.layout.Get() {
		p.set(l)
		p.keep(l)
	}
}

// set shows a layout. What a panel showed of a table is not what the user looks at after
// that is gone.
func (p *panels) set(l session.Layout) {
	p.layout.Set(l)
	m := p.m
	if name := m.table.Get(); name != "" && name != m.middle.Get() && p.whereIs(tableViews+name) == "" {
		m.lookAt(m.middle.Get(), m.data.entry.Get())
	}
}

// whereIs returns the panel that has a view, or nothing. It can be hidden.
func (p *panels) whereIs(view string) string {
	l := p.layout.Get()
	for _, name := range panelNames {
		if panelIn(&l, name).View == view {
			return name
		}
	}
	return ""
}

func (p *panels) shows(view string) bool {
	l, at := p.layout.Get(), p.whereIs(view)
	return at != "" && !panelIn(&l, at).Hidden
}

// choose puts a view in a panel. If another one has it, they swap, because a view is only in
// one place.
func (p *panels) choose(panel, view string) {
	if table, ok := strings.CutPrefix(view, tableViews); ok && p.m.middle.Get() == table {
		p.m.closeTable()
	}
	from := p.whereIs(view)
	p.change(func(l *session.Layout) {
		to := panelIn(l, panel)
		if from != "" {
			panelIn(l, from).View = to.View
		}
		to.View = view
	})
}

// reveal makes sure that a view can be seen.
func (p *panels) reveal(view string) {
	at := p.whereIs(view)
	if at == "" {
		i := slices.IndexFunc(p.views.Get(), func(v panelView) bool { return v.name == view })
		if i < 0 {
			return
		}
		at = p.views.Get()[i].home
		p.choose(at, view)
	}
	p.change(func(l *session.Layout) { panelIn(l, at).Hidden = false })
}

// toggleView shows a view, or hides the panel that shows it.
func (p *panels) toggleView(view string) {
	if p.shows(view) {
		p.toggle(p.whereIs(view))
	} else {
		p.reveal(view)
	}
}

func (p *panels) toggle(panel string) {
	p.change(func(l *session.Layout) { panelIn(l, panel).Hidden = !panelIn(l, panel).Hidden })
}

// element shows the panels around the middle.
func (p *panels) element(middle fluidui.Element) fluidui.Element {
	side := fluidui.ResizablePanelOptions{MinSize: 10, MaxSize: 60}
	centre := fluidui.NewResizable(fluidui.ResizableProps{
		Options:  fluidui.ResizableOptions{Vertical: true, Panels: map[string]fluidui.ResizablePanelOptions{middleID: {MinSize: 15}, bottomPanel: {MinSize: 10}}},
		OnCommit: p.resized,
	}, middle.ID(middleID), p.panel(bottomPanel)).ID(centreID)
	all := fluidui.NewResizable(fluidui.ResizableProps{
		Options:  fluidui.ResizableOptions{Panels: map[string]fluidui.ResizablePanelOptions{leftPanel: side, centreID: {MinSize: 20}, rightPanel: side}},
		OnCommit: p.resized,
	}, p.panel(leftPanel), centre, p.panel(rightPanel)).ID(panesID)
	all.Widget.OnStep = func(ui *fluidui.UI, _ *fluidui.Widget) bool {
		p.letEdgesPass(ui)
		return false
	}
	shown := map[string]string{} // what each panel has now
	all = bind(all, fluidui.Computed2(p.layout, p.views, inPanels), fluidui.Target[[3]string]{
		Name: "views", OneWay: true,
		Apply: func(ui *fluidui.UI, _ *fluidui.Widget, wanted [3]string) error { return p.fill(ui, shown, wanted) },
	})
	return bind(all, p.layout, fluidui.Target[session.Layout]{
		Name: "sizes", OneWay: true,
		Apply: func(ui *fluidui.UI, _ *fluidui.Widget, _ session.Layout) error {
			ui.Post(func() { p.resize(ui) }) // the panels that are hidden now have to be so first
			return nil
		},
	})
}

// letEdgesPass makes what is around an edge ignore the pointer while that is dragged.
// Otherwise a surface below the pointer, such as the scene, takes the drag and its release.
func (p *panels) letEdgesPass(ui *fluidui.UI) {
	has := "" // the panel that the edge is in, if it is in one
	if strings.HasPrefix(ui.Focused(), inspectorPartsID) {
		has = p.whereIs(inspectorView)
	}
	for _, name := range append([]string{middleID, previewPaneID, inspectorID}, panelNames...) {
		if w, ok := ui.Lookup(name); ok {
			w.Inert = name != has && dragsEdge(ui)
		}
	}
}

// dragsEdge reports whether the pointer drags an edge between panels. FluidUI does not tell,
// but a press gives the edge the focus, and the pointer stays over it until the release.
func dragsEdge(ui *fluidui.UI) bool {
	edge := ui.Focused()
	return edge == ui.Hovered() && slices.ContainsFunc(edgesOf, func(id string) bool { return strings.HasPrefix(edge, id+"::handle:") })
}

func (p *panels) panel(name string) fluidui.Element {
	return fluidui.FlexColumn().ID(name).BindVisible(fluidui.Computed(p.layout, func(l session.Layout) bool { return !panelIn(&l, name).Hidden }))
}

// noView is for a panel whose view is not there, such as a table that the game no longer has.
const noView = "none"

// inPanels returns what each panel should have: nothing if it is hidden.
func inPanels(l session.Layout, views []panelView) (shown [3]string) {
	for i, name := range panelNames {
		at := panelIn(&l, name)
		switch {
		case at.Hidden:
		case slices.ContainsFunc(views, func(v panelView) bool { return v.name == at.View }):
			shown[i] = at.View
		default:
			shown[i] = noView
		}
	}
	return shown
}

// fill gives the panels their views. All that must go goes first, because a view that moves
// has the same IDs in its new place.
func (p *panels) fill(ui *fluidui.UI, shown map[string]string, wanted [3]string) error {
	part := func(panel string) string { return panel + "/view" }
	for i, panel := range panelNames {
		if shown[panel] == wanted[i] || shown[panel] == "" {
			continue
		}
		if err := ui.Remove(part(panel)); err != nil {
			return err
		}
		delete(p.tables, strings.TrimPrefix(shown[panel], tableViews))
		shown[panel] = ""
	}
	for i, panel := range panelNames {
		if shown[panel] == wanted[i] {
			continue
		}
		v := panelView{title: "Choose a View"}
		if at := slices.IndexFunc(p.views.Get(), func(v panelView) bool { return v.name == wanted[i] }); at >= 0 {
			v = p.views.Get()[at]
		}
		shown[panel] = wanted[i]
		if err := ui.AddChildTree(panel, p.view(ui, panel, v).ID(part(panel)).AccessibleName(v.title)); err != nil {
			return err
		}
	}
	return nil
}

// view is a view below its title, which is the menu for choosing another.
func (p *panels) view(ui *fluidui.UI, panel string, v panelView) fluidui.Element {
	menu := fluidui.NewDropdownMenu(v.title, fluidui.DropdownMenuProps{Variant: fluidui.Ghost, OnAction: func(view string) {
		ui.Post(func() { p.choose(panel, view) }) // which takes this menu away
	}}).ID(panel + "/menu").Icon("chevron-down").Height(fluidui.Px(rowHeight)).BindOptions(fluidui.Computed(p.views, viewChoices))
	head := []fluidui.Element{menu, fluidui.FlexRow().Grow(1)}
	if v.controls != nil {
		head = append(head, v.controls()...)
	}
	head = append(head, iconButton(panel+"/hide", "x", "Hide this panel", func() { ui.Post(func() { p.toggle(panel) }) }))
	parts := []fluidui.Element{
		fluidui.FlexRow(head...).Gap(space).Padding(0, space).Align(fluidui.AlignCenter).Height(fluidui.Px(rowHeight + 2*space)).NoShrink(),
		line(),
	}
	if v.content != nil {
		parts = append(parts, fluidui.FlexColumn(v.content(ui).Grow(1).Basis(fluidui.Px(0)).Width(fluidui.Percent(100))).Grow(1).Basis(fluidui.Px(0)).Width(fluidui.Percent(100)))
	}
	return fluidui.FlexColumn(parts...).Grow(1).Width(fluidui.Percent(100))
}

func viewChoices(views []panelView) (options []fluidui.SelectOption) {
	for i, v := range views {
		if strings.HasPrefix(v.name, tableViews) && !strings.HasPrefix(views[i-1].name, tableViews) {
			options = append(options, fluidui.SelectOption{Kind: fluidui.MenuSeparator})
		}
		options = append(options, fluidui.SelectOption{Value: v.name, Label: v.title})
	}
	return options
}

// resize gives the panels the sizes of the layout. The middle has the rest.
func (p *panels) resize(ui *fluidui.UI) {
	l := p.layout.Get()
	apply := func(group, rest string, panels ...string) {
		sizes, left := map[string]float64{}, 100.
		for _, name := range panels {
			if at := panelIn(&l, name); !at.Hidden {
				sizes[name] = at.Size
				left -= at.Size
			}
		}
		sizes[rest] = max(left, 1)
		p.m.report(ui.SetResizableLayout(group, sizes))
	}
	apply(panesID, centreID, leftPanel, rightPanel)
	apply(centreID, middleID, bottomPanel)
	if w, ok := ui.Lookup(previewPaneID); ok && !w.Hidden {
		p.m.report(ui.SetResizableLayout(inspectorPartsID, map[string]float64{previewPaneID: l.Preview, inspectorID: 100 - l.Preview}))
	}
}

// resized takes over what the user has dragged.
func (p *panels) resized(sizes []fluidui.ResizablePanelSize) {
	if ui := p.m.ui.Load(); dragsEdge(ui) {
		ui.Blur() // the drag is over
		p.letEdgesPass(ui)
	}
	p.change(func(l *session.Layout) {
		for _, s := range sizes {
			size := float64(int(s.Size*10+0.5)) / 10
			switch {
			case slices.Contains(panelNames, s.ID):
				panelIn(l, s.ID).Size = size
			case s.ID == previewPaneID:
				l.Preview = size
			}
		}
	})
}

// panelButtons show and hide the panels.
func panelButtons(m *model) fluidui.Element {
	button := func(name, title string) fluidui.Element {
		return iconButton("toggle-"+name, "panel-"+name, title, func() { m.panels.toggle(name) })
	}
	return fluidui.FlexRow(button(leftPanel, "Left panel"), button(bottomPanel, "Bottom panel"), button(rightPanel, "Right panel")).
		Gap(space).NoShrink().BindVisible(m.hasProject)
}

var panelActions = []action{
	{id: "left-panel", label: "Left Panel", key: "1", do: func(m *model) { m.panels.toggle(leftPanel) }},
	{id: "bottom-panel", label: "Bottom Panel", key: "2", do: func(m *model) { m.panels.toggle(bottomPanel) }},
	{id: "right-panel", label: "Right Panel", key: "3", do: func(m *model) { m.panels.toggle(rightPanel) }},
	{id: "reset-panels", label: "Reset the Panels", do: func(m *model) { m.panels.set(m.panels.reset()) }},
	{id: "share-panels", label: "Use These Panels for the Project", do: func(m *model) { m.report(m.panels.share(m.panels.layout.Get())) }},
}

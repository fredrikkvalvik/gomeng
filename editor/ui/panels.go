package ui

import (
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
)

// panelView is something that a panel can show. It is made again for every panel that it
// goes to, so what must stay is in the workbench.
type panelView struct {
	name     settings.ViewName // for the settings
	title    string
	controls func() []fluidui.Element // next to the title; can be nil
	content  func(*fluidui.UI) fluidui.Element
	gone     func() // called when no panel has it any more; can be nil
	// home is the panel where it opens when it is in none. Without one, addPanel gives it
	// the next, and it can be there from the start.
	home panelName
}

// tableViews is what the names of the views for tables of data begin with. The table follows.
const tableViews = "data/"

// panelName says which panel is meant. It is also the ID of its element.
type panelName string

// The panels are around what is open, which is in the middle.
const (
	noPanel     panelName = ""
	leftPanel   panelName = "left"
	rightPanel  panelName = "right"
	bottomPanel panelName = "bottom"
)

var panelNames = [3]panelName{leftPanel, rightPanel, bottomPanel}

const (
	panesID  elementID = "panes"  // the panels at the sides, and what is between them
	centreID elementID = "centre" // the middle and the panel below it
	middleID elementID = "middle"

	inspectorPartsID elementID = "inspector-parts" // the preview and the fields below it
	previewPaneID    elementID = "preview-pane"
	inspectorID      elementID = "inspector"
)

// edgesOf are what has edges to drag.
var edgesOf = []elementID{panesID, centreID, inspectorPartsID}

// panels are what is around the middle. Which view is where is a setting.
type panels struct {
	m      *workbench
	layout *fluidui.Property[settings.Layout]
	keep   func(settings.Layout) // remembers it
	reset  func() settings.Layout
	share  func(settings.Layout) error
	views  fluidui.Ref[[]panelView] // all there are

	fixed []panelView // those from addPanel
	next  int         // the place of the next one without a home
	first settings.Layout

	changed  func()                       // after another layout; can be nil
	choosing func(view settings.ViewName) // before the user puts a view in a panel; can be nil
}

func newPanels(m *workbench) *panels {
	p := &panels{
		m:     m,
		keep:  func(settings.Layout) {},
		share: func(settings.Layout) error { return nil },
		first: settings.Layout{
			Left:   settings.Panel{Size: settings.StartLayout.Left.Size, Hidden: true},
			Right:  settings.Panel{Size: settings.StartLayout.Right.Size, Hidden: true},
			Bottom: settings.Panel{Size: settings.StartLayout.Bottom.Size, Hidden: true},

			Preview: settings.StartLayout.Preview,
		},
	}
	p.reset = func() settings.Layout { return p.first }
	p.layout = fluidui.NewProperty(p.first)
	p.also(fluidui.NewProperty([]panelView(nil)))
	return p
}

// follow shows the layout that the settings have, and keeps them up to date.
func (p *panels) follow(kept settings.KeptLayout) {
	p.keep, p.reset, p.share = kept.Keep, kept.Reset, kept.Share
	p.set(kept.Get())
}

// add is addPanel of the workbench.
func (p *panels) add(v panelView) {
	if v.home == noPanel {
		v.home = panelNames[p.next%len(panelNames)]
		p.next++
		if at := panelIn(&p.first, v.home); !at.View.IsSet() {
			at.View, at.Hidden = v.name, false
			p.layout.Set(p.first)
		}
	}
	p.fixed = append(p.fixed, v)
}

// also adds views that come and go, after the others.
func (p *panels) also(more fluidui.Ref[[]panelView]) {
	p.views = fluidui.Computed(more, func(more []panelView) []panelView { return slices.Concat(p.fixed, more) })
}

// panelIn returns one of the panels of a layout, by its name.
func panelIn(l *settings.Layout, name panelName) *settings.Panel {
	switch name {
	case leftPanel:
		return &l.Left
	case rightPanel:
		return &l.Right
	default:
		return &l.Bottom
	}
}

// change makes a new layout of the one there is, and remembers it.
func (p *panels) change(how func(*settings.Layout)) {
	l := p.layout.Get()
	how(&l)
	if l != p.layout.Get() {
		p.set(l)
		p.keep(l)
	}
}

// set shows a layout.
func (p *panels) set(l settings.Layout) {
	p.layout.Set(l)
	if p.changed != nil {
		p.changed()
	}
}

// whereIs returns the panel that has a view, or noPanel. It can be hidden.
func (p *panels) whereIs(view settings.ViewName) panelName {
	l := p.layout.Get()
	for _, name := range panelNames {
		if panelIn(&l, name).View == view {
			return name
		}
	}
	return noPanel
}

func (p *panels) shows(view settings.ViewName) bool {
	l, at := p.layout.Get(), p.whereIs(view)
	return at != noPanel && !panelIn(&l, at).Hidden
}

// choose puts a view in a panel. If another one has it, they swap, because a view is only in
// one place.
func (p *panels) choose(panel panelName, view settings.ViewName) {
	if p.choosing != nil {
		p.choosing(view)
	}
	from := p.whereIs(view)
	p.change(func(l *settings.Layout) {
		to := panelIn(l, panel)
		if from != noPanel {
			panelIn(l, from).View = to.View
		}
		to.View = view
	})
}

// reveal makes sure that a view can be seen.
func (p *panels) reveal(view settings.ViewName) {
	at := p.whereIs(view)
	if at == noPanel {
		i := slices.IndexFunc(p.views.Get(), func(v panelView) bool { return v.name == view })
		if i < 0 {
			return
		}
		at = p.views.Get()[i].home
		p.choose(at, view)
	}
	p.change(func(l *settings.Layout) { panelIn(l, at).Hidden = false })
}

// toggleView shows a view, or hides the panel that shows it.
func (p *panels) toggleView(view settings.ViewName) {
	if p.shows(view) {
		p.toggle(p.whereIs(view))
	} else {
		p.reveal(view)
	}
}

func (p *panels) toggle(panel panelName) {
	p.change(func(l *settings.Layout) { panelIn(l, panel).Hidden = !panelIn(l, panel).Hidden })
}

// element shows the panels around the middle.
func (p *panels) element(middle fluidui.Element) fluidui.Element {
	side := fluidui.ResizablePanelOptions{MinSize: 10, MaxSize: 60}
	centre := fluidui.NewResizable(fluidui.ResizableProps{
		Options:  fluidui.ResizableOptions{Vertical: true, Panels: map[string]fluidui.ResizablePanelOptions{string(middleID): {MinSize: 15}, string(bottomPanel): {MinSize: 10}}},
		OnCommit: p.resized,
	}, middle.ID(string(middleID)), p.panel(bottomPanel)).ID(string(centreID))
	all := fluidui.NewResizable(fluidui.ResizableProps{
		Options:  fluidui.ResizableOptions{Panels: map[string]fluidui.ResizablePanelOptions{string(leftPanel): side, string(centreID): {MinSize: 20}, string(rightPanel): side}},
		OnCommit: p.resized,
	}, p.panel(leftPanel), centre, p.panel(rightPanel)).ID(string(panesID))
	all = inFrames(all, func(ui *fluidui.UI) bool {
		p.letEdgesPass(ui)
		return false
	}, nil)
	shown := map[panelName]panelView{} // what each panel has now
	all = bind(all, fluidui.Computed2(p.layout, p.views, inPanels), fluidui.Target[[3]settings.ViewName]{
		Name: "views", OneWay: true,
		Apply: func(ui *fluidui.UI, _ *fluidui.Widget, wanted [3]settings.ViewName) error {
			return p.fill(ui, shown, wanted)
		},
	})
	return bind(all, p.layout, fluidui.Target[settings.Layout]{
		Name: "sizes", OneWay: true,
		Apply: func(ui *fluidui.UI, _ *fluidui.Widget, _ settings.Layout) error {
			ui.Post(func() { p.resize(ui) }) // the panels that are hidden now have to be so first
			return nil
		},
	})
}

// letEdgesPass makes what is around an edge ignore the pointer while that is dragged.
// Otherwise a surface below the pointer, such as the scene, takes the drag and its release.
func (p *panels) letEdgesPass(ui *fluidui.UI) {
	has := noPanel // the one that the edge is in, if it is in one
	if focusedIn(ui).isIn(inspectorPartsID) {
		has = p.whereIs(settings.InspectorView)
	}
	ids := []elementID{middleID, previewPaneID, inspectorID}
	for _, panel := range panelNames {
		ids = append(ids, elementID(panel))
	}
	for _, id := range ids {
		if w, ok := ui.Lookup(string(id)); ok {
			w.Inert = id != elementID(has) && dragsEdge(ui)
		}
	}
}

// dragsEdge reports whether the pointer drags an edge between panels. FluidUI does not tell,
// but a press gives the edge the focus, and the pointer stays over it until the release.
func dragsEdge(ui *fluidui.UI) bool {
	edge := focusedIn(ui)
	return edge == elementID(ui.Hovered()) && slices.ContainsFunc(edgesOf, func(id elementID) bool { return edge.isIn(id + "::handle:") })
}

func (p *panels) panel(name panelName) fluidui.Element {
	return fluidui.FlexColumn().ID(string(name)).BindVisible(fluidui.Computed(p.layout, func(l settings.Layout) bool { return !panelIn(&l, name).Hidden }))
}

// goneView is for a panel whose view is not there, such as a table that the game no longer has.
const goneView settings.ViewName = "none"

// inPanels returns what each panel should have: nothing if it is hidden.
func inPanels(l settings.Layout, views []panelView) (shown [3]settings.ViewName) {
	for i, name := range panelNames {
		at := panelIn(&l, name)
		switch {
		case at.Hidden:
		case slices.ContainsFunc(views, func(v panelView) bool { return v.name == at.View }):
			shown[i] = at.View
		default:
			shown[i] = goneView
		}
	}
	return shown
}

// fill gives the panels their views. All that must go goes first, because a view that moves
// has the same IDs in its new place.
func (p *panels) fill(ui *fluidui.UI, shown map[panelName]panelView, wanted [3]settings.ViewName) error {
	part := func(panel panelName) string { return string(panel) + "/view" }
	for i, panel := range panelNames {
		if shown[panel].name == wanted[i] || !shown[panel].name.IsSet() {
			continue
		}
		if err := ui.Remove(part(panel)); err != nil {
			return err
		}
		if gone := shown[panel].gone; gone != nil {
			gone()
		}
		shown[panel] = panelView{}
	}
	for i, panel := range panelNames {
		if shown[panel].name == wanted[i] {
			continue
		}
		v := p.named(wanted[i])
		shown[panel] = v
		if err := ui.AddChildTree(string(panel), p.view(ui, panel, v).ID(part(panel)).AccessibleName(v.title)); err != nil {
			return err
		}
	}
	return nil
}

// named returns the view with a name, or one with nothing in it.
func (p *panels) named(name settings.ViewName) panelView {
	views := p.views.Get()
	if at := slices.IndexFunc(views, func(v panelView) bool { return v.name == name }); at >= 0 {
		return views[at]
	}
	return panelView{name: name, title: "Choose a View"}
}

// view is a view below its title, which is the menu for choosing another.
func (p *panels) view(ui *fluidui.UI, panel panelName, v panelView) fluidui.Element {
	menu := fluidui.NewDropdownMenu(v.title, fluidui.DropdownMenuProps{Variant: fluidui.Ghost, OnAction: func(view string) {
		ui.Post(func() { p.choose(panel, settings.NewViewName(view)) }) // which takes this menu away
	}}).ID(string(panel) + "/menu").Icon(lucide.ChevronDown.Name()).Height(fluidui.Px(rowHeight)).BindOptions(fluidui.Computed(p.views, viewChoices))
	head := []fluidui.Element{menu, fluidui.FlexRow().Grow(1)}
	if v.controls != nil {
		head = append(head, v.controls()...)
	}
	head = append(head, iconButton(elementID(panel)+"/hide", lucide.X, "Hide this panel", func() { ui.Post(func() { p.toggle(panel) }) }))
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
	isTable := func(v panelView) bool { return strings.HasPrefix(string(v.name), tableViews) }
	for i, v := range views {
		if isTable(v) && !isTable(views[i-1]) {
			options = append(options, fluidui.SelectOption{Kind: fluidui.MenuSeparator})
		}
		options = append(options, fluidui.SelectOption{Value: string(v.name), Label: v.title})
	}
	return options
}

// resize gives the panels the sizes of the layout. The middle has the rest.
func (p *panels) resize(ui *fluidui.UI) {
	l := p.layout.Get()
	apply := func(group, rest elementID, panels ...panelName) {
		sizes, left := map[string]float64{}, 100.
		for _, name := range panels {
			if at := panelIn(&l, name); !at.Hidden {
				sizes[string(name)] = at.Size
				left -= at.Size
			}
		}
		sizes[string(rest)] = max(left, 1)
		p.m.report(ui.SetResizableLayout(string(group), sizes))
	}
	apply(panesID, centreID, leftPanel, rightPanel)
	apply(centreID, middleID, bottomPanel)
	if w, ok := ui.Lookup(string(previewPaneID)); ok && !w.Hidden {
		p.m.report(ui.SetResizableLayout(string(inspectorPartsID), map[string]float64{string(previewPaneID): l.Preview, string(inspectorID): 100 - l.Preview}))
	}
}

// resized takes over what the user has dragged.
func (p *panels) resized(sizes []fluidui.ResizablePanelSize) {
	if ui := p.m.ui.Load(); dragsEdge(ui) {
		ui.Blur() // the drag is over
		p.letEdgesPass(ui)
	}
	p.change(func(l *settings.Layout) {
		for _, s := range sizes {
			size := float64(int(s.Size*10+0.5)) / 10
			if panel := panelName(s.ID); slices.Contains(panelNames[:], panel) {
				panelIn(l, panel).Size = size
			} else if s.ID == string(previewPaneID) {
				l.Preview = size
			}
		}
	})
}

// panelButtons show and hide the panels.
func panelButtons(m *workbench) fluidui.Element {
	button := func(name panelName, icon lucide.Icon, title string) fluidui.Element {
		return iconButton("toggle-"+elementID(name), icon, title, func() { m.panels.toggle(name) })
	}
	return fluidui.FlexRow(
		button(leftPanel, lucide.PanelLeft, "Left panel"),
		button(bottomPanel, lucide.PanelBottom, "Bottom panel"),
		button(rightPanel, lucide.PanelRight, "Right panel"),
	).Gap(space).NoShrink().BindVisible(m.hasProject)
}

// panelCommands are the same for every workbench.
func panelCommands(m *workbench) []command {
	return []command{
		{id: leftPanelCommand, label: "Left Panel", keys: mainKey("1"), do: just(func() { m.panels.toggle(leftPanel) })},
		{id: bottomPanelCommand, label: "Bottom Panel", keys: mainKey("2"), do: just(func() { m.panels.toggle(bottomPanel) })},
		{id: rightPanelCommand, label: "Right Panel", keys: mainKey("3"), do: just(func() { m.panels.toggle(rightPanel) })},
		{id: resetPanelsCommand, label: "Reset the Panels", do: just(func() { m.panels.set(m.panels.reset()) })},
	}
}

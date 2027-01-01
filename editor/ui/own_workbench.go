package ui

import (
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// This file has what the workbench of an entry shows if the game has one of its own for that, see script.RegisterWorkbench. Its panels and modes are one tool, which stays open.

const (
	modesID  elementID = "modes"
	modeRows elementID = "mode-rows" // what the mode in use shows on the surface

	modeWidth = 230    // of that
	ownPanels = "own/" // what the names of its panels begin with, for the settings
	ownWidth  = 25     // how wide the panels at the sides are at first
)

// registerOwn gives the window the panels of a workbench of the game, and then those that
// every one has. Without a preview, the Inspector is in the middle.
func (w *entryWorkbench) registerOwn(m *model, name string) {
	files := newFileBrowser(w.workbench, filesID, w.assets, func(a asset) {
		if a.kind.What == api.RefSound {
			w.listen(a)
			return
		}
		m.toFront()
		m.ui.Load().Post(func() { m.openCard(a) })
	})
	files.drags = true
	always := []panelView{
		{name: settings.FilesView, title: "Files", controls: func() []fluidui.Element { return filesControls(files) }, content: func(*fluidui.UI) fluidui.Element { return filesPane(files) }},
		{name: settings.LogView, title: "Log", controls: func() []fluidui.Element { return logControls(m) }, content: func(*fluidui.UI) fluidui.Element { return logList(m) }},
	}
	if w.shownEntry.inMiddle {
		always = append([]panelView{w.inspectorPanel()}, always...)
	}
	// The game can get other panels while the window is open.
	w.panels.also(fluidui.Computed(w.tables, func(tables []session.Table) (views []panelView) {
		if own := tableIn(tables, w.of.Table).Workbench; own != nil {
			for _, name := range own.Panels {
				views = append(views, w.ownPanel(name))
			}
		}
		views = append(views, always...)
		for i := range views {
			views[i].home = panelNames[i%len(panelNames)]
		}
		return views
	}))
	first := &w.panels.first
	first.Left.Size, first.Right.Size = ownWidth, ownWidth
	views := w.panels.views.Get()
	for _, v := range views[:min(len(views), len(panelNames))] {
		at := panelIn(first, v.home)
		// The Inspector has the same fields as the panels of the game, if there are any.
		at.View, at.Hidden = v.name, v.name == settings.InspectorView && strings.HasPrefix(string(views[0].name), ownPanels)
	}
	w.panels.follow(m.settingsOf(m.dir.Get()).LayoutOf(name, *first))
}

func (m *workbench) ownPanel(name string) panelView {
	return panelView{name: settings.NewViewName(ownPanels + name), title: name, content: func(*fluidui.UI) fluidui.Element {
		m.mu.Lock()
		rows := m.ownRows(name)
		m.mu.Unlock()
		return rowsArea(m, elementID(ownPanels+name), rows)
	}}
}

// ownRows returns the rows of a panel that the game has. Call it with mu held.
func (m *workbench) ownRows(name string) *fluidui.Property[[]row] {
	if m.own[name] == nil {
		m.own[name] = fluidui.NewProperty([]row(nil))
	}
	return m.own[name]
}

// showOwnPanels updates the panels that the game has for the entry of the window. Call it
// with mu held.
func (m *workbench) showOwnPanels() {
	t := m.tableNamed(m.of.Table)
	at := data.EntryIndex(t.Entries, m.of.Key)
	if t.Workbench == nil || at < 0 || whyReadOnly(t, m.of.Key) != "" {
		return
	}
	on, _ := m.entryTarget(m.of)
	name := on.toolName(t.Workbench.ToolType)
	box := m.tools.named(name)
	if box == nil {
		// Another name comes with new code.
		m.tools.open = slices.DeleteFunc(m.tools.open, func(o *toolbox) bool { return o.stays })
		box = newToolbox(name, true)
		m.tools.open = append(m.tools.open, box)
	}
	box.mode = modeOf(t.Workbench, m.mode.Get())
	if !m.askTool(box, t.Workbench.ID, on) {
		return
	}
	for _, panel := range append([]string{""}, t.Workbench.Panels...) {
		var controls []api.ToolControl
		for _, c := range box.look.Controls {
			if c.Panel == panel {
				controls = append(controls, c)
			}
		}
		f := &form{m: m}
		f.addControls(on.place+"/"+elementID(ownPanels+panel)+"/", box, controls, on)
		m.ownRows(panel).Set(f.rows)
	}
}

// followCommands takes over the commands of the game's workbench. It returns true if they are
// others than before. One whose shortcut is taken goes without, and the log says so once.
func (w *entryWorkbench) followCommands() bool {
	var types []api.CommandType
	if own := w.tableNamed(w.of.Table).Workbench; own != nil {
		types = own.Commands
	}
	var commands []command
	var refused []string
	needed := slices.Concat(ofTextFields, ofSystems)
	for _, c := range w.commands.about(wholeWindow) {
		if c.menu != ownMenu {
			needed = append(needed, c.keys)
		}
	}
	for _, t := range types {
		c := command{id: ownCommands + commandID(t.Name), label: t.Name, do: just(func() { w.useCommand(t.Name) })}
		if t.Shortcut.Key != "" {
			c.keys = mainKey(fluidui.Key(strings.ToLower(t.Shortcut.Key)))
			c.keys.shift = t.Shortcut.Shift
		}
		if c.keys.key != "" && slices.Contains(needed, c.keys) {
			refused = append(refused, "The command "+t.Name+" has no shortcut, because the editor needs "+w.nameOf(c.keys))
			c.keys = shortcut{}
		}
		commands = append(commands, c)
	}
	same := slices.EqualFunc(w.menuItemsIn(ownMenu), commands, func(c, d command) bool { return c.label == d.label && c.keys == d.keys })
	w.commands.replace(ownMenu, commands)
	w.mu.Lock()
	news := slices.DeleteFunc(refused, func(s string) bool { return slices.Contains(w.refused, s) })
	w.refused = append(w.refused, news...)
	w.mu.Unlock()
	for _, text := range news {
		w.note(text)
	}
	return !same
}

// useCommand lets the game do one of its commands. What the user types is finished first, and the
// field loses the focus, because it can be about something else after that.
func (m *workbench) useCommand(name string) {
	if !m.finishTyping() || m.dragging() {
		return
	}
	m.focusSurface()
	m.mu.Lock()
	at := slices.IndexFunc(m.tools.open, func(box *toolbox) bool { return box.stays })
	var box *toolbox
	if at >= 0 {
		box = m.tools.open[at]
	}
	m.mu.Unlock()
	if box != nil { // or else the entry cannot be changed
		m.actTool(box, api.ToolAct{Kind: api.ToolCommand, ID: api.NewControlID(name)}, false)
	}
}

// focusSurface makes the keys be for what is on the surface, if the window has one.
func (m *workbench) focusSurface() {
	if v := m.surface.view(); v != nil {
		m.ui.Load().RestoreFocus(string(v.id))
	}
}

// dragging says if the user is in the middle of a gesture on a surface.
func (m *workbench) dragging() bool {
	return slices.ContainsFunc(m.surfaces, func(p *gripped) bool {
		return p.held != nil || p.drawing.stroke != nil || p.drawing.box != nil
	})
}

// modeOf returns the mode of a workbench that is in use: the one that was chosen, or the first.
func modeOf(b *api.WorkbenchType, chosen string) string {
	if b == nil || len(b.Modes) == 0 {
		return ""
	}
	if slices.Contains(b.Modes, chosen) {
		return chosen
	}
	return b.Modes[0]
}

// modesElement has the modes of the workbench, and what the one in use shows.
func (m *workbench) modesElement(surface *viewControls) fluidui.Element {
	// The game can get other modes while the window is open. It is one text, because lists always
	// count as different.
	modes := fluidui.Computed(m.tables, func(tables []session.Table) string {
		if own := tableIn(tables, m.of.Table).Workbench; own != nil {
			return strings.Join(own.Modes, "\n")
		}
		return ""
	})
	const buttonsID = string(modesID + "/buttons")
	buttons := func(names string) fluidui.Element {
		var all []fluidui.Element
		for name := range strings.SplitSeq(names, "\n") {
			id := modesID + "/" + elementID(name)
			button := func(id elementID, variant fluidui.Variant, when bool) fluidui.Element {
				return fluidui.Button(name).ID(string(id)).Variant(variant).Height(fluidui.Px(rowHeight)).
					OnClick(func() {
						m.mode.Set(name)
						m.ui.Load().RestoreFocus(string(surface.id)) // so that the keys are for what the mode shows
					}).
					BindVisible(fluidui.Computed2(m.tables, m.mode, func(tables []session.Table, chosen string) bool {
						return (modeOf(tableIn(tables, m.of.Table).Workbench, chosen) == name) == when
					}))
			}
			all = append(all, button(id, fluidui.Ghost, false), button(id+"/now", fluidui.Secondary, true))
		}
		return fluidui.FlexRow(all...).ID(buttonsID)
	}
	bar := bind(surface.onPicture(modesID).AccessibleName("Modes"), modes, fluidui.Target[string]{
		Name: "modes", OneWay: true,
		Apply: func(ui *fluidui.UI, bar *fluidui.Widget, names string) error {
			if _, exists := ui.Lookup(buttonsID); exists {
				if err := ui.Remove(buttonsID); err != nil {
					return err
				}
			}
			return ui.AddChildTree(bar.ID, buttons(names))
		},
	})
	m.mu.Lock()
	rows := m.ownRows("")
	m.mu.Unlock()
	some := fluidui.Computed(rows, func(rows []row) bool { return len(rows) > 0 })
	controls := withRows(m, surface.onPicture(modeRows).Width(fluidui.Px(modeWidth)).Padding(space, 0), modeRows, rows).BindVisible(some)
	return fluidui.FlexColumn(
		bar.BindVisible(fluidui.Computed(modes, func(names string) bool { return names != "" })), controls,
	).Gap(space).Align(fluidui.AlignEnd)
}

// hasElsewhere says if other rows than these have a field.
func (m *workbench) hasElsewhere(f *field, rows *fluidui.Property[[]row]) bool {
	if m.colors.hasField(f) {
		return true
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var has func(in *fluidui.Property[[]row]) bool
	has = func(in *fluidui.Property[[]row]) bool {
		return in != rows && slices.ContainsFunc(in.Get(), func(r row) bool {
			l := m.lists[r.key]
			return m.fields[r.key] == f || l != nil && has(l.below)
		})
	}
	for _, own := range m.own {
		if has(own) {
			return true
		}
	}
	return has(m.rows)
}

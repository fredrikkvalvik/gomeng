package ui

import (
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// This file has what the workbench of an entry shows if the game has one of its own for that, see script.RegisterWorkbench. Its panels and modes are one tool, which stays open.

const (
	modesID     = "modes"
	modeButtons = modesID + "/buttons"
	modeRows    = "mode-rows" // what the mode in use shows on the surface
	modeWidth   = 230         // of that
	ownPanels   = "own/"      // what the names of its panels begin with, for the settings
	ownWidth    = 25          // how wide the panels at the sides are at first
)

// registerOwn gives the window the panels of a workbench of the game, and then those that
// every one has. Without a preview, the Inspector is in the middle.
func (w *entryWorkbench) registerOwn(m *model, name string) {
	files := newFileBrowser(w.workbench, "files", func(file session.File) {
		if file.Kind == api.FileSound {
			w.listen(file)
			return
		}
		m.toFront()
		m.ui.Load().Post(func() { m.openCard(file) })
	})
	files.drags = true
	always := []panelView{
		{name: filesView, title: "Files", controls: func() []fluidui.Element { return filesControls(files) }, content: func(*fluidui.UI) fluidui.Element { return filesPane(files) }},
		{name: logView, title: "Log", controls: func() []fluidui.Element { return logControls(m) }, content: func(*fluidui.UI) fluidui.Element { return logList(m) }},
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
		at.View, at.Hidden = v.name, false
	}
	w.panels.follow(session.SettingsOf(m.dir.Get()).LayoutOf(name, *first))
}

func (m *workbench) ownPanel(name string) panelView {
	return panelView{name: ownPanels + name, title: name, content: func(*fluidui.UI) fluidui.Element {
		m.mu.Lock()
		rows := m.ownRows(name)
		m.mu.Unlock()
		return rowsArea(m, ownPanels+name, rows)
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
	at := entryIndex(t, m.of.Key)
	if t.Workbench == nil || at < 0 || whyReadOnly(t, m.of.Key) != "" {
		return
	}
	on, _ := m.entryTarget(m.of)
	name := on.toolName(t.Workbench.ToolType)
	box := m.tools.named(name)
	if box == nil {
		// Another name comes with new code.
		m.tools.open = slices.DeleteFunc(m.tools.open, func(o *toolbox) bool { return o.stays })
		box = &toolbox{name: name, stays: true}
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
		f.addControls(on.place+"/"+ownPanels+panel+"/", box, controls, on)
		m.ownRows(panel).Set(f.rows)
	}
}

// taken are the keys that systems and text fields use together with the one for shortcuts. They
// are the same for all systems, so that a game has the same shortcuts on each.
var taken = []command{
	{key: "x"}, {key: "c"}, {key: "v"}, {key: "a"}, {key: "y"}, // for texts
	{key: "h"}, {key: "m"}, {key: "q"}, {key: "w"}, // for windows
	{key: "q", shift: true}, {key: "3", shift: true}, {key: "4", shift: true}, {key: "5", shift: true}, // of macOS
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
	others := append(w.editorCommands(), taken...)
	for _, t := range types {
		c := command{id: "own/" + t.Name, label: t.Name, key: fluidui.Key(strings.ToLower(t.Shortcut.Key)), shift: t.Shortcut.Shift}
		c.do = func() { w.useCommand(t.Name) }
		if slices.ContainsFunc(others, func(other command) bool { return !other.lists && other.sameKeys(c) }) {
			keys := w.mainKeyName() + t.Shortcut.Key
			if c.shift {
				keys = "Shift+" + keys
			}
			refused = append(refused, "The command "+t.Name+" has no shortcut, because the editor needs "+keys)
			c.key = ""
		}
		commands = append(commands, c)
	}
	w.mu.Lock()
	same := slices.EqualFunc(w.gameCommands, commands, func(c, d command) bool {
		return c.label == d.label && (c.key == "" && d.key == "" || c.sameKeys(d))
	})
	news := slices.DeleteFunc(refused, func(s string) bool { return slices.Contains(w.refused, s) })
	w.gameCommands, w.refused = commands, append(w.refused, news...)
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
	if v := m.surface.view(); v != nil {
		m.ui.Load().RestoreFocus(v.id)
	}
	m.mu.Lock()
	at := slices.IndexFunc(m.tools.open, func(box *toolbox) bool { return box.stays })
	var box *toolbox
	if at >= 0 {
		box = m.tools.open[at]
	}
	m.mu.Unlock()
	if box != nil { // or else the entry cannot be changed
		m.actTool(box, api.ToolAct{Kind: api.ToolCommand, ID: name}, false)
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
	buttons := func(names string) fluidui.Element {
		var all []fluidui.Element
		for name := range strings.SplitSeq(names, "\n") {
			button := func(id string, variant fluidui.Variant, when bool) fluidui.Element {
				return fluidui.Button(name).ID(modesID + "/" + name + id).Variant(variant).Height(fluidui.Px(rowHeight)).
					OnClick(func() {
						m.mode.Set(name)
						m.ui.Load().RestoreFocus(surface.id) // so that the keys are for what the mode shows
					}).
					BindVisible(fluidui.Computed2(m.tables, m.mode, func(tables []session.Table, chosen string) bool {
						return (modeOf(tableIn(tables, m.of.Table).Workbench, chosen) == name) == when
					}))
			}
			all = append(all, button("", fluidui.Ghost, false), button("/now", fluidui.Secondary, true))
		}
		return fluidui.FlexRow(all...).ID(modeButtons)
	}
	bar := bind(surface.onPicture(modesID).AccessibleName("Modes"), modes, fluidui.Target[string]{
		Name: "modes", OneWay: true,
		Apply: func(ui *fluidui.UI, bar *fluidui.Widget, names string) error {
			if _, exists := ui.Lookup(modeButtons); exists {
				if err := ui.Remove(modeButtons); err != nil {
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

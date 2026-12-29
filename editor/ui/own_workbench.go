package ui

import (
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// This file has what the window of an entry shows if the game has a workbench of its own for
// that, see script.RegisterWorkbench. Its panels are one tool, which stays open.

const (
	ownPanels = "own/" // what the names of its panels begin with, for the settings
	ownWidth  = 25     // how wide the panels at the sides are at first
)

// registerOwn gives the window the panels of a workbench of the game, and then those that
// every one has.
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
		{name: inspectorView, title: "Fields", content: func(*fluidui.UI) fluidui.Element { return inspector(w.workbench) }},
		{name: filesView, title: "Files", controls: func() []fluidui.Element { return filesControls(files) }, content: func(*fluidui.UI) fluidui.Element { return filesPane(files) }},
		{name: logView, title: "Log", controls: func() []fluidui.Element { return logControls(m) }, content: func(*fluidui.UI) fluidui.Element { return logList(m) }},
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
	for _, v := range w.panels.views.Get()[:len(panelNames)] {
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
	on := m.toolsOn(t, at)
	name := on.name(t.Workbench.ToolType)
	box := m.tools.named(name)
	if box == nil {
		// Another name comes with new code.
		m.tools.open = slices.DeleteFunc(m.tools.open, func(o *toolbox) bool { return o.stays })
		box = &toolbox{name: name, stays: true}
		m.tools.open = append(m.tools.open, box)
	}
	if !m.askTool(box, t.Workbench.ID, on) {
		return
	}
	for _, panel := range t.Workbench.Panels {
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

// hasElsewhere says if other rows than these have a field.
func (m *workbench) hasElsewhere(f *field, rows *fluidui.Property[[]row]) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	has := func(in *fluidui.Property[[]row]) bool {
		return in != rows && slices.ContainsFunc(in.Get(), func(r row) bool { return m.fields[r.key] == f })
	}
	for _, own := range m.own {
		if has(own) {
			return true
		}
	}
	return has(m.rows)
}

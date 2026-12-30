package ui

import (
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// This file makes the main workbench: the one for the scene. It registers what it has with the
// same building blocks as any other window: a surface, panels and commands.

func (m *model) register() {
	m.setSurface(surface{element: m.middleElement, view: m.middleView, list: treeID})

	// The first three are there from the start: left, right and at the bottom.
	m.addPanel(panelView{name: projectView, title: "Project", content: func(*fluidui.UI) fluidui.Element { return projectPane(m) }})
	m.addPanel(panelView{name: inspectorView, title: "Inspector", content: func(*fluidui.UI) fluidui.Element { return m.shownEntry.above(inspector(m.workbench)) }})
	m.addPanel(panelView{name: previewView, title: "Preview", home: bottomPanel, content: func(*fluidui.UI) fluidui.Element { return m.shownEntry.element(m.shownEntry.large) }})
	m.addPanel(panelView{name: filesView, title: "Files", controls: func() []fluidui.Element { return filesControls(m.browser) }, content: func(*fluidui.UI) fluidui.Element { return filesPane(m.browser) }})
	m.addPanel(panelView{name: logView, title: "Log", home: bottomPanel, controls: func() []fluidui.Element { return logControls(m) }, content: func(*fluidui.UI) fluidui.Element { return logList(m) }})
	m.panels.also(fluidui.Computed(m.tables, func(tables []session.Table) (views []panelView) {
		for _, t := range tables {
			views = append(views, m.tableView(t.Name))
		}
		return views
	}))
	m.panels.changed, m.panels.choosing = m.leaveTable, m.takeFromMiddle

	m.addCommands(fileMenu,
		command{id: "new-project", label: "New Project…", do: m.askForProject},
		command{id: "open", label: "Open Project…", key: fluidui.KeyO, do: m.pickProject},
		command{id: "new-scene", label: "New Scene", do: func() { m.list.begin(making{kind: newScene}) }},
		command{id: "new-template", label: "New Template", do: func() { m.list.begin(making{kind: newTemplate}) }},
		command{id: "save", label: "Save", key: fluidui.KeyS, do: func() { m.save() }},
		command{id: "export", label: "Export…", do: m.export},
		command{id: "settings", label: "Settings…", key: ",", do: m.showSettings},
	)
	m.addCommands(editMenu, editCommands(m.workbench)...)
	m.addCommands(viewMenu, slices.Concat([]command{
		{id: "back", label: "Back", key: fluidui.KeyLeft, alt: true, do: m.goBack},
		{id: "forward", label: "Forward", key: fluidui.KeyRight, alt: true, do: m.goForward},
		{id: "go-to", label: "Go to Anything…", key: "p", do: m.finder.start},
		{id: "find", label: "Search the List", key: "f", do: m.findEntity},
	}, viewCommands(m.workbench))...)
	m.addCommands(panelMenu, append(panelCommands(m.workbench),
		command{id: "share-panels", label: "Use These Panels for the Project", do: func() { m.report(m.panels.share(m.panels.layout.Get())) }})...)
	// These are for entries after a click in a table, except Add Child and Make Template.
	m.addCommands(entityMenu,
		command{id: "add", label: "Add", key: fluidui.KeyN, do: m.inTableOrScene(m.addEntry, m.addEntity)},
		command{id: "add-child", label: "Add Child", key: fluidui.KeyN, shift: true, do: m.inTableOrScene(nothing, m.addChild)},
		command{id: "duplicate", label: "Duplicate", key: fluidui.KeyD, do: m.inTableOrScene(m.duplicateEntry, m.duplicate)},
		command{id: "delete", label: "Delete", do: m.inTableOrScene(m.removeEntry, m.remove)},
		command{id: "make-template", label: "Make Template", do: m.inTableOrScene(nothing, m.makeTemplate)},
	)
	m.addCommands(entryMenu,
		command{id: "rename", label: "Rename", do: m.renameSelected},
		command{id: "move-up", label: "Move Up", do: func() { m.moveEntry(-1) }},
		command{id: "move-down", label: "Move Down", do: func() { m.moveEntry(1) }},
	)

	m.dialogs = append(m.dialogs, m.leaving, m.conflict, m.renaming, m.copying, m.clearing, m.deleting, m.exporting.open, m.creating.open, m.code.open, m.finder.open)
	m.keyDown, m.keyUp = m.keyInScene, m.takeBackFocus
	m.grids = func() []*entryGrid {
		all := []*entryGrid{m.data.entryGrid, m.sheets.entryGrid}
		for _, d := range m.panelTables {
			all = append(all, d.entryGrid)
		}
		return all
	}
	m.visit, m.workbench.rename, m.others, m.try = m.goAndRemember, m.renameEntry, m.showEntity, m.tryOnEntity
	m.drawn = map[rowKind]func(row) fluidui.Element{
		headerRow:   func(r row) fluidui.Element { return componentHeader(m, r) },
		paletteRow:  func(r row) fluidui.Element { return paletteElement(m, r) },
		templateRow: func(r row) fluidui.Element { return templateElement(m, r) },
		addRow:      func(r row) fluidui.Element { return addComponentElement(m, r) },
	}
}

// element is the main window.
func (m *model) element() fluidui.Element {
	return m.workbench.element(
		[]fluidui.Element{toolbar(m), line(), startPage(m)},
		[]fluidui.Element{line(), statusBar(m)},
		dialogs(m),
	)
}

// middleElement is what is between the panels: the scene, or a table and the sheet that is
// selected in it.
func (m *model) middleElement() fluidui.Element {
	return fluidui.FlexColumn(
		pathBar(m),
		fluidui.FlexColumn(m.panel.element()).Grow(1).Width(fluidui.Percent(100)).BindVisible(m.sceneInMiddle),
		tableInMiddle(m),
		m.sheets.element(),
	)
}

// middleView is nil while a table without a picture is there.
func (m *model) middleView() *viewControls {
	switch {
	case m.sceneInMiddle.Get():
		return m.panel.controls
	case m.sheet.Get().key != "":
		return m.sheets.controls
	}
	return nil
}

// tableView shows one table in a panel, which is not in the middle then.
func (m *model) tableView(name string) panelView {
	var t *dataTable
	return panelView{
		name: tableViews + name, title: name, home: bottomPanel,
		controls: func() []fluidui.Element {
			t = newDataTable(m, gridID+"/"+name, fluidui.NewProperty(name))
			m.panelTables[name] = t
			return t.controls("table/" + name)
		},
		content: func(*fluidui.UI) fluidui.Element { return t.element() },
		gone:    func() { delete(m.panelTables, name) },
	}
}

// leaveTable is for when the panels have changed. What one showed of a table is not what the
// user looks at after that is gone.
func (m *model) leaveTable() {
	if name := m.table.Get(); name != "" && name != m.middle.Get() && m.panels.whereIs(tableViews+name) == "" {
		m.lookAt(m.middle.Get(), m.data.entry.Get())
	}
}

// takeFromMiddle is for when the user puts something in a panel. It cannot be in both.
func (m *model) takeFromMiddle(view string) {
	if table, ok := strings.CutPrefix(view, tableViews); ok && m.middle.Get() == table {
		m.closeTable()
	}
}

// keyInScene is for the keys that mean something in the scene, its list, and tables.
func (m *model) keyInScene(ui *fluidui.UI, key fluidui.Key, modifiers fluidui.Modifiers) bool {
	at := ui.Focused()
	switch key {
	case fluidui.KeyF:
		if at != treeID || !m.panel.controls.key(key, modifiers) {
			return false
		}
		// The letter comes as text too, and the list would go to a name with it. So the
		// scene has the focus until the key is up.
		m.lentFocus = ui.Focus(sceneID) == nil
		return true
	case fluidui.KeyEscape:
		if !m.inside.Get() || m.search.Get() != "" || at != treeID && at != searchID {
			return false
		}
		if _, dragging := ui.DragState(); dragging {
			return false
		}
		m.showProject()
		return true
	case fluidui.KeyBackspace, fluidui.KeyDelete:
		if at == treeID || at == sceneID {
			if at != sceneID || !m.panel.deleteMarks() {
				m.remove()
			}
			return true
		}
		if g := m.grid(); g != nil && at == g.rowsID() {
			m.removeEntry()
			return true
		}
	}
	return false
}

// takeBackFocus gives the focus back to the list after F.
func (m *model) takeBackFocus(ui *fluidui.UI, key fluidui.Key) {
	if key != fluidui.KeyF || !m.lentFocus {
		return
	}
	m.lentFocus = false
	if ui.Focused() == sceneID {
		_ = ui.Focus(treeID)
	}
}

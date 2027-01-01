package ui

import (
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// This file makes the main workbench: the one for the scene. It registers what it has with the
// same building blocks as any other window: a surface, panels and commands.

func (m *model) register() {
	m.setSurface(surface{element: m.middleElement, view: m.middleView, list: treeID})

	// The first three are there from the start: left, right and at the bottom.
	m.addPanel(panelView{name: settings.ProjectView, title: "Project", content: func(*fluidui.UI) fluidui.Element { return projectPane(m) }})
	m.addPanel(panelView{name: settings.InspectorView, title: "Inspector", content: func(*fluidui.UI) fluidui.Element { return m.shownEntry.above(inspector(m.workbench)) }})
	m.addPanel(panelView{name: settings.PreviewView, title: "Preview", home: bottomPanel, content: func(*fluidui.UI) fluidui.Element { return m.shownEntry.element(m.shownEntry.large) }})
	m.addPanel(panelView{name: settings.FilesView, title: "Files", controls: func() []fluidui.Element { return filesControls(m.browser) }, content: func(*fluidui.UI) fluidui.Element { return filesPane(m.browser) }})
	m.addPanel(panelView{name: settings.LogView, title: "Log", home: bottomPanel, controls: func() []fluidui.Element { return logControls(m) }, content: func(*fluidui.UI) fluidui.Element { return logList(m) }})
	m.panels.also(fluidui.Computed(m.tables, func(tables []session.Table) (views []panelView) {
		for _, t := range tables {
			if t.Name != api.SettingsTable {
				views = append(views, m.tableView(t.Name))
			}
		}
		return views
	}))
	m.panels.changed, m.panels.choosing = m.leaveTable, m.takeFromMiddle

	m.addCommands(fileMenu,
		command{id: newProjectCommand, label: "New Project…", stays: true, do: just(m.askForProject)},
		command{id: openCommand, label: "Open Project…", keys: mainKey(fluidui.KeyO), do: just(m.pickProject)},
		command{id: newSceneCommand, label: "New Scene", stays: true, can: m.isOpen, do: m.list.newScene(false)},
		command{id: newTemplateCommand, label: "New Template", stays: true, can: m.isOpen, do: m.list.newTemplate},
		command{id: saveCommand, label: "Save", keys: mainKey(fluidui.KeyS), do: just(func() { m.save() })},
		command{id: exportCommand, label: "Export…", do: just(m.export)},
		command{id: settingsCommand, label: "Settings…", keys: mainKey(","), do: just(m.showSettings)},
	)
	m.addCommands(editMenu, editCommands(m.workbench)...)
	m.addCommands(viewMenu, slices.Concat([]command{
		{id: backCommand, label: "Back", keys: mainKey(fluidui.KeyLeft).withAlt(), do: just(m.goBack)},
		{id: forwardCommand, label: "Forward", keys: mainKey(fluidui.KeyRight).withAlt(), do: just(m.goForward)},
		{id: goToAnythingCommand, label: "Go to Anything…", keys: mainKey("p"), do: just(m.finder.start)},
		{id: findCommand, label: "Search the List", keys: mainKey("f"), do: just(m.findEntity)},
	}, viewCommands(m.workbench))...)
	m.addCommands(overlayMenu, m.overlayCommands(nil)...) // followOverlays adds those of the game
	m.addCommands(panelMenu, append(panelCommands(m.workbench),
		command{id: sharePanelsCommand, label: "Use These Panels for the Project", do: just(func() { m.report(m.panels.share(m.panels.layout.Get())) })})...)

	m.commands.on(anEntity,
		addVerb.with(m.isOpen, m.addEntity),
		command{id: addChildCommand, label: "Add Child", keys: mainKey(fluidui.KeyN).withShift(), can: m.canEditEntity, do: m.addChild},
		duplicateVerb.with(m.canEditEntity, m.duplicateEntity),
		deleteVerb.with(m.canEditEntity, m.removeEntity),
		renameVerb.with(m.canEditEntity, m.tree.typeName).takes(m.renameEntity),
		command{id: makeTemplateCommand, label: "Make Template", stays: true, can: m.canEditEntity, do: m.makeTemplate},
		m.usesCommand(),
	)
	m.commands.on(anEntry,
		addVerb.with(m.canAddEntry, m.addEntry),
		duplicateVerb.with(m.canEditEntry, m.duplicateEntry),
		deleteVerb.with(m.canEditEntry, m.removeEntry),
		renameVerb.with(m.canEditEntry, m.typeKey).takes(func(of thing, key string) error { return m.renameEntry(of.at.DataID, api.NewEntryKey(key)) }),
		moveUpVerb.with(m.canEditEntry, m.moveEntry(-1)),
		moveDownVerb.with(m.canEditEntry, m.moveEntry(1)),
		command{id: workbenchCommand, label: "Open Workbench", keys: mainKey("e"), apart: true, can: m.isEntry, do: func(of thing) { m.openWorkbench(of.at) }},
	)
	m.commands.on(aTable, addVerb.with(m.canAddEntry, m.addEntry))
	m.rowCommands()
	m.list.register()
	m.thingMenus = []thingMenu{{entityMenu, anEntity}, {entryMenu, anEntry}}
	m.focusedThing, m.selectedThing = m.thingWithFocus, m.lookedAt
	m.performOver = func(is func(command) bool) bool { return m.finder.open.Get() && m.finder.perform(is) }

	m.dialogs = append(m.dialogs, m.questions.open()...)
	m.dialogs = append(m.dialogs, m.exporting.open, m.creating.open, m.code.open, m.finder.open, m.adding.open)
	m.keyDown, m.keyUp = m.keyInScene, m.takeBackFocus
	m.grids = func() []*entryGrid {
		all := []*entryGrid{m.data.entryGrid, m.sheets.entryGrid}
		for _, d := range m.panelTables {
			all = append(all, d.entryGrid)
		}
		return all
	}
	m.visit, m.workbench.rename, m.others, m.try = m.goAndRemember, m.renameEntry, m.showEntity, m.tryOnEntity
	m.onHeader = func(header row) bool { return header.entity.IsSet() && m.handle(header.component) }
	m.focused = m.handleFocused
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

const (
	playID  elementID = "play"
	pauseID elementID = "pause"
	stopID  elementID = "stop"
	runID   elementID = "run"
)

func toolbar(m *model) fluidui.Element {
	return fluidui.FlexRow(append([]fluidui.Element{
		iconButton(playID, lucide.Play, "Play", m.play).BindVisible(m.canPlay).BindEnabled(m.running),
		iconButton(pauseID, lucide.Pause, "Pause", m.pause).BindVisible(m.playing),
		iconButton(stopID, lucide.Square, "Stop", m.stop).BindEnabled(m.running),
		iconButton(runID, lucide.RotateCw, "Run the game again", m.run).BindVisible(m.stopped),
		overlaySwitch(m),
	}, slices.Concat(viewSwitch(m), snapControls(m))...)...).Gap(space).Padding(space).Align(fluidui.AlignCenter).NoShrink().BindVisible(m.hasProject)
}

func statusBar(m *model) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Text("").ID("status").BindText(m.status).Muted().FontSize(11).Grow(1),
		fluidui.Button("").ID("log-button").BindText(m.logTitle).Variant(fluidui.Ghost).Height(fluidui.Px(rowHeight)).OnClick(func() { m.panels.toggleView(settings.LogView) }).BindVisible(m.hasProject),
		panelButtons(m.workbench),
	).Padding(0, space, 0, 2*space).Align(fluidui.AlignCenter).NoShrink()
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
	case m.sheets.open.Get().key.IsSet():
		return m.sheets.controls
	}
	return nil
}

// tableView shows one table in a panel, which is not in the middle then.
func (m *model) tableView(table api.TableName) panelView {
	var t *dataTable
	title := string(table)
	return panelView{
		name: viewOfTable(table), title: title, home: bottomPanel,
		controls: func() []fluidui.Element {
			t = newDataTable(m, gridID+"/"+elementID(title), fluidui.NewProperty(table))
			m.panelTables[table] = t
			return t.controls(tableButtonsID + "/" + elementID(title))
		},
		content: func(*fluidui.UI) fluidui.Element { return t.element() },
		gone:    func() { delete(m.panelTables, table) },
	}
}

// viewOfTable returns the name of the view that shows a table in a panel.
func viewOfTable(table api.TableName) settings.ViewName {
	return settings.NewViewName(tableViews + string(table))
}

// leaveTable is for when the panels have changed. What one showed of a table is not what the
// user looks at after that is gone.
func (m *model) leaveTable() {
	if table := m.table.Get(); table.IsSet() && table != m.middle.Get() && m.panels.whereIs(viewOfTable(table)) == noPanel {
		m.lookAt(api.DataID{Table: m.middle.Get(), Key: m.data.entry.Get()})
	}
}

// takeFromMiddle is for when the user puts something in a panel. It cannot be in both.
func (m *model) takeFromMiddle(view settings.ViewName) {
	if view == viewOfTable(m.middle.Get()) {
		m.closeTable()
	}
}

// thingWithFocus returns what is selected in the scene or in one of the lists of the project, if
// it has the focus.
func (m *model) thingWithFocus(id elementID) (thing, bool) {
	switch id {
	case treeID, sceneID:
		return m.entity(m.selected.Get()), true
	case projectListID:
		return m.list.thing(m.list.view.State().Selected), true
	default:
		return thing{}, false
	}
}

// lookedAt returns what the inspector shows: what was clicked last.
func (m *model) lookedAt() thing {
	if m.hasTable.Get() {
		return m.entryOf(api.DataID{Table: m.table.Get(), Key: m.entry.Get()})
	}
	return m.entity(m.selected.Get())
}

// keyInScene is for the keys that mean something in the scene and its list, but are no commands.
func (m *model) keyInScene(ui *fluidui.UI, key fluidui.Key, modifiers fluidui.Modifiers) bool {
	at := focusedIn(ui)
	switch key {
	case fluidui.KeyF:
		if at != treeID || !m.panel.controls.key(key, modifiers) {
			return false
		}
		// The letter comes as text too, and the list would go to a name with it. So the
		// scene has the focus until the key is up.
		m.lentFocus = ui.Focus(string(sceneID)) == nil
		return true
	case fluidui.KeyEscape:
		if _, dragging := ui.DragState(); dragging || !m.inside.Get() || m.active != nil || m.typingInCell() {
			return false
		}
		if m.search.Get() == "" && m.handleTransform() {
			return true
		}
		if m.search.Get() != "" || at != treeID && at != searchID {
			return false
		}
		m.showProject()
		return true
	}
	return false
}

// takeBackFocus gives the focus back to the list after F.
func (m *model) takeBackFocus(ui *fluidui.UI, key fluidui.Key) {
	if key != fluidui.KeyF || !m.lentFocus {
		return
	}
	m.lentFocus = false
	if focusedIn(ui) == sceneID {
		_ = ui.Focus(string(treeID))
	}
}

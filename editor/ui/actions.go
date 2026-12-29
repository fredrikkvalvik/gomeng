package ui

import (
	"errors"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// action is something the user can do from a menu or with a shortcut.
type action struct {
	id, label string
	// key works together with Cmd, or Ctrl on other systems.
	key   fluidui.Key
	shift bool
	alt   bool
	do    func(*model)
}

// The actions in the menu bar. Those for entities are in the tree's menu too, and
// those for entries in the table's.
var (
	fileActions = []action{
		{id: "new-project", label: "New Project…", do: (*model).askForProject},
		{id: "open", label: "Open Project…", key: fluidui.KeyO, do: (*model).pickProject},
		{id: "new-scene", label: "New Scene", do: func(m *model) { m.list.begin(making{kind: newScene}) }},
		{id: "new-template", label: "New Template", do: func(m *model) { m.list.begin(making{kind: newTemplate}) }},
		{id: "save", label: "Save", key: fluidui.KeyS, do: func(m *model) { m.save() }},
		{id: "export", label: "Export…", do: (*model).export},
		{id: "settings", label: "Settings…", key: ",", do: (*model).showSettings},
	}
	editActions = []action{
		{id: "undo", label: "Undo", key: fluidui.KeyZ, do: func(m *model) { m.travel(fluidui.EditUndo, m.session().Undo) }},
		{id: "redo", label: "Redo", key: fluidui.KeyZ, shift: true, do: func(m *model) { m.travel(fluidui.EditRedo, m.session().Redo) }},
	}
	viewActions = []action{
		{id: "back", label: "Back", key: fluidui.KeyLeft, alt: true, do: (*model).goBack},
		{id: "forward", label: "Forward", key: fluidui.KeyRight, alt: true, do: (*model).goForward},
		{id: "go-to", label: "Go to Anything…", key: "p", do: func(m *model) { m.finder.start() }},
		{id: "find", label: "Search the List", key: "f", do: (*model).findEntity},
		{id: "show-selection", label: "Show the Selection (F)", do: inView(func(v *viewControls) { v.of.showSelected() })},
		{id: "show-all", label: "Show Everything (Shift+F)", do: inView(func(v *viewControls) { v.of.showAll() })},
		{id: "center", label: "Fit in the Window", key: "0", do: inView((*viewControls).back)},
	}
	// These are for entries after a click in a table, except Add Child and Make
	// Template.
	entityActions = []action{
		{id: "add", label: "Add", key: fluidui.KeyN, do: inTableOrScene((*model).addEntry, (*model).addEntity)},
		{id: "add-child", label: "Add Child", key: fluidui.KeyN, shift: true, do: inTableOrScene(nothing, (*model).addChild)},
		{id: "duplicate", label: "Duplicate", key: fluidui.KeyD, do: inTableOrScene((*model).duplicateEntry, (*model).duplicate)},
		{id: "delete", label: "Delete", do: inTableOrScene((*model).removeEntry, (*model).remove)},
		{id: "make-template", label: "Make Template", do: inTableOrScene(nothing, (*model).makeTemplate)},
	}
	entryActions = []action{
		{id: "rename", label: "Rename", do: (*model).renameSelected},
		{id: "move-up", label: "Move Up", do: func(m *model) { m.moveEntry(-1) }},
		{id: "move-down", label: "Move Down", do: func(m *model) { m.moveEntry(1) }},
	}
)

func nothing(*model) {}

// inTableOrScene makes one action of two.
func inTableOrScene(inTable, inScene func(*model)) func(*model) {
	return func(m *model) {
		if m.hasTable.Get() {
			inTable(m)
		} else {
			inScene(m)
		}
	}
}

func (a action) shortcut() string {
	if a.key == "" {
		return ""
	}
	keys := "CmdOrCtrl+"
	if a.shift {
		keys += "Shift+"
	}
	if a.alt {
		keys += "OptionOrAlt+"
	}
	return keys + string(a.key)
}

// menuBar is the application's menu. On macOS it gets shortcuts before the
// window does; elsewhere, and in tests, shortcutPressed handles them.
func menuBar(m *model) *application.Menu {
	menu := application.NewMenu()
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}
	add := func(menu *application.Menu, actions []action) {
		for _, a := range actions {
			item := menu.Add(a.label).OnClick(func(*application.Context) { m.fromMenuBar(a) })
			if a.shortcut() != "" {
				item.SetAccelerator(a.shortcut())
			}
		}
	}
	file := menu.AddSubmenu("File")
	add(file, fileActions)
	recent := file.AddSubmenu("Open Recent")
	for _, dir := range m.recent.Get() {
		recent.Add(projectName(dir)).OnClick(func(*application.Context) {
			if !m.asking() {
				m.openProject(dir)
			}
		})
	}
	edit := menu.AddSubmenu("Edit")
	add(edit, editActions)
	edit.AddSeparator()
	for _, role := range []application.Role{application.Cut, application.Copy, application.Paste, application.SelectAll} {
		edit.AddRole(role)
	}
	view := menu.AddSubmenu("View")
	add(view, viewActions)
	view.AddSeparator()
	add(view, panelActions)
	add(menu.AddSubmenu("Entity"), entityActions)
	add(menu.AddSubmenu("Data"), entryActions)
	menu.AddRole(application.WindowMenu)
	return menu
}

// fromMenuBar does an action on the UI thread, which the menu bar is not on.
func (m *model) fromMenuBar(a action) {
	if ui := m.ui.Load(); ui != nil {
		ui.Post(func() {
			if !m.asking() {
				m.perform(a)
			}
		})
	}
}

// perform does an action. What is for entries is for those of the list that has the
// focus, if one has.
func (m *model) perform(a action) {
	if g := m.focusedList(); g != nil && slices.Contains([]string{"add", "duplicate", "delete", "move-up", "move-down"}, a.id) {
		g.act(a.id)
		return
	}
	a.do(m)
}

// focusedList returns the grid with the focus if it is not one of a whole table:
// the animations of a sheet, or a list of references.
func (m *model) focusedList() *entryGrid {
	focused := m.ui.Load().Focused()
	if focused == m.sheets.rowsID() {
		return m.sheets.entryGrid
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, l := range m.refs {
		if focused == l.rowsID() {
			return l.entryGrid
		}
	}
	return nil
}

// shortcutPressed does the action that belongs to a key, if there is one.
func (m *model) shortcutPressed(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	command, other := modifiers.Control, modifiers.Meta
	if runtime.GOOS == "darwin" {
		command, other = other, command
	}
	if m.passKeys || !command || other {
		return false
	}
	for _, actions := range [][]action{fileActions, editActions, viewActions, panelActions, entityActions} {
		for _, a := range actions {
			if a.key == key && a.shift == modifiers.Shift && a.alt == modifiers.Alt {
				m.perform(a)
				return true
			}
		}
	}
	return false
}

// menuOptions is the menu of the tree. On an entity it has all its actions.
func (m *model) menuOptions(onEntity bool) []fluidui.SelectOption {
	var options []fluidui.SelectOption
	for _, a := range entityActions {
		disabled := !m.hasScene.Get() || !onEntity && a.id != "add"
		options = append(options, fluidui.SelectOption{Value: a.id, Label: a.label, Disabled: disabled})
	}
	return options
}

// entryMenu is the menu of the open table.
func (m *model) entryMenu() []fluidui.SelectOption {
	var options []fluidui.SelectOption
	for _, a := range slices.Concat(entityActions, entryActions) {
		if a.id == "add-child" || a.id == "make-template" {
			continue // not for entries
		}
		disabled := !m.hasEntry.Get()
		if a.id == "add" {
			disabled = m.opened.Get().ReadOnly != ""
		}
		options = append(options, fluidui.SelectOption{Value: a.id, Label: a.label, Disabled: disabled})
	}
	return options
}

// act does what was picked in the menu of the tree or of the table.
func (m *model) act(id string) {
	for _, a := range slices.Concat(viewActions, entityActions, entryActions) {
		if a.id == id {
			a.do(m)
		}
	}
}

// openTable shows a table in the panel that has it, or else where the scene is. What was
// wrong in another one is forgotten.
func (m *model) openTable(name string) {
	key := m.entry.Get()
	if d := m.panels.tables[name]; d != nil {
		key = d.entry.Get()
	}
	m.openEntry(name, key)
}

// openEntry is openTable for one of its entries, or the first if that is not there.
func (m *model) openEntry(name, key string) {
	if m.table.Get() != name {
		m.report(nil)
	}
	t := m.tableNamed(name)
	if entryIndex(t, key) < 0 && len(t.Entries) > 0 {
		key = t.Entries[0].Key
	}
	if view := tableViews + name; m.panels.whereIs(view) != "" {
		m.panels.reveal(view)
	} else {
		m.middle.Set(name)
		m.panel.rest()
	}
	m.lookAt(name, key)
}

// closeTable shows the scene again, without what was wrong in the table.
func (m *model) closeTable() {
	if m.table.Get() != "" || m.middle.Get() != "" {
		m.report(nil)
		m.table.Set("")
		m.middle.Set("")
	}
}

// travel goes back or forward in the text field with the focus, if the user has
// changed something there, and otherwise in what the session has. It shows where
// that is.
func (m *model) travel(inText fluidui.EditCommand, inSession func() (session.Place, bool)) {
	ui := m.ui.Load()
	typing := m.active != nil || m.typingInCell()
	if target := ui.CurrentEditTarget(); typing && target.Supports(inText) {
		// FluidUI does this by pressing the shortcut's keys again.
		m.passKeys = true
		_, _ = ui.DispatchEditCommand(target, inText) // it fails only if the field is gone
		m.passKeys = false
		return
	}
	m.report(nil)
	if at, ok := inSession(); ok {
		m.visit(at)
	}
}

func (m *model) addEntity() { m.selectNew(m.session().Add(session.New{Place: m.panel.middleSpot()})) }

func (m *model) addChild() {
	if m.hasEntity.Get() {
		m.selectNew(m.session().Add(session.New{Parent: m.selected.Get()}))
	}
}

func (m *model) duplicate() {
	if m.hasEntity.Get() {
		m.selectNew(m.session().Duplicate(m.selected.Get()))
	}
}

func (m *model) selectNew(id string, err error) {
	m.report(err)
	if err == nil {
		m.clearSearch() // it could leave the new entity out
		m.selected.Set(id)
	}
}

func (m *model) remove() {
	if m.hasEntity.Get() {
		_ = m.edit(scene.RemoveEntity{Entity: m.selected.Get()}) // edit shows the error
	}
}

func (m *model) move(entity, parent, before string) {
	m.report(m.session().Move(entity, parent, before))
}

// typingInCell says if a cell of a table is being edited.
func (m *model) typingInCell() bool {
	if m.data.typing() || m.sheets.typing() {
		return true
	}
	for _, d := range m.panels.tables {
		if d.typing() {
			return true
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, l := range m.refs {
		if l.typing() {
			return true
		}
	}
	return false
}

func (m *model) addEntry() { m.selectNewEntry(m.session().AddEntry(m.table.Get())) }

func (m *model) duplicateEntry() {
	if !m.hasEntry.Get() {
		return
	}
	table, key := m.table.Get(), m.entry.Get()
	parts, err := m.session().PartsOf(table, key)
	if err != nil {
		m.report(err)
		return
	}
	copied := func(withParts bool) func() {
		return func() { m.selectNewEntry(m.session().DuplicateEntry(table, key, withParts)) }
	}
	if len(parts) == 0 {
		copied(false)()
		return
	}
	lines := make([]string, len(parts))
	for i, p := range parts {
		lines[i] = p.Table + " " + p.Key
	}
	m.question.Set("Only " + key + " uses " + enumerate(lines) + ". If the copy shares them, a change to them counts for both.")
	m.share = copied(false)
	m.ask(m.copying, copied(true))
}

func (m *model) selectNewEntry(key string, err error) {
	m.report(err)
	if err == nil {
		m.entry.Set(key)
	}
}

// removeEntry deletes the selected entry, and selects the one after it, or the last.
func (m *model) removeEntry() {
	if !m.hasEntry.Get() {
		return
	}
	t, key := m.opened.Get(), m.entry.Get()
	at := entryIndex(t, key)
	if m.editData(data.Remove{Table: t.Name, Key: key}) != nil {
		return
	}
	if left := slices.Delete(slices.Clone(t.Entries), at, at+1); len(left) > 0 {
		m.entry.Set(left[min(at, len(left)-1)].Key)
	}
}

// moveEntry moves the selected entry up or down.
func (m *model) moveEntry(by int) {
	if !m.hasEntry.Get() {
		return
	}
	if g := m.grid(); g != nil && !g.mayMove() {
		return
	}
	t, key := m.opened.Get(), m.entry.Get()
	if to := entryIndex(t, key) + by; to >= 0 && to < len(t.Entries) {
		_ = m.editData(data.Move{Table: t.Name, Key: key, To: to}) // it shows the error
	}
}

// renameSelected lets the user type another key for the selected entry.
func (m *model) renameSelected() {
	if g := m.grid(); m.hasEntry.Get() && g != nil && g.grid != nil {
		m.report(g.grid.EditCell(m.entry.Get(), keyColumn))
	}
}

// The choices for a new component: a type, or a script by name.
const scriptChoice = "Script: "

func componentChoices(scripts []string) []fluidui.SelectOption {
	var options []fluidui.SelectOption
	for _, name := range scene.ComponentNames() {
		if name != "Script" {
			options = append(options, fluidui.SelectOption{Value: name, Label: name})
		}
	}
	for _, name := range scripts {
		options = append(options, fluidui.SelectOption{Value: scriptChoice + name, Label: scriptChoice + name})
	}
	return options
}

// addComponent puts a new component after the others of the selected entity.
func (m *model) addComponent(choice string) {
	m.mu.Lock()
	state := m.state
	m.mu.Unlock()
	if state == nil {
		return
	}
	component := scene.ComponentData{Type: choice}
	if name, isScript := strings.CutPrefix(choice, scriptChoice); isScript {
		component = scene.ComponentData{Type: "Script", Fields: []api.Field{{Name: "Name", Value: api.Value{Kind: api.KindString, String: name}}}}
	}
	at := len(state.Components)
	in3D := slices.ContainsFunc(state.Components, func(c protocol.ComponentState) bool { return c.Type == "Transform3D" })
	if scene.NeedsSpace(choice) && !in3D {
		if m.edit(scene.AddComponent{Entity: state.ID, Index: at, Component: scene.ComponentData{Type: "Transform3D"}}) != nil {
			return
		}
		at++
	}
	_ = m.edit(scene.AddComponent{Entity: state.ID, Index: at, Component: component}) // edit shows the error
}

// save writes everything that has changed, and first counts what the user is
// typing. It reports false if that failed or needs a decision.
func (m *model) save() bool {
	if !m.finishTyping() {
		return false
	}
	m.goesOn = false
	err := m.session().Save(false)
	if errors.Is(err, session.ErrChangedOnDisk) {
		m.conflict.Set(true)
		return false
	}
	m.report(err)
	return err == nil
}

// enumerate puts names in a sentence. A dialog has no room for very many, and it has
// no lines of its own for them.
func enumerate(names []string) string {
	const most = 8
	if more := len(names) - most; more > 1 {
		names = append(slices.Clone(names[:most]), strconv.Itoa(more)+" more")
	}
	last := len(names) - 1
	if last == 0 {
		return names[0]
	}
	return strings.Join(names[:last], "; ") + " and " + names[last]
}

// asking says if a dialog waits for an answer.
func (m *model) asking() bool {
	return m.leaving.Get() || m.conflict.Get() || m.renaming.Get() || m.copying.Get() || m.clearing.Get() || m.exporting.open.Get() || m.creating.open.Get() || m.picker.open.Get() || m.code.open.Get() || m.finder.open.Get()
}

// mayLeave says if the editor can close now. If not, it asks the user, and the
// answer closes it.
func (m *model) mayLeave() bool {
	if m.left.Load() || !m.unsaved.Get() && !m.inField.Load() && !m.typingInCell() {
		return true
	}
	// What is being typed only counts on the UI thread, and may be the only edit.
	m.ui.Load().Post(func() { m.afterSaving(m.leave) })
	return false
}

// finishTyping makes the edit that the user is typing. It returns false if the text does
// not fit, and the window says why.
func (m *model) finishTyping() bool {
	if m.active != nil && !m.active.commitText(m.activeInput) {
		return false
	}
	if !m.list.finish() {
		return false
	}
	if m.typingInCell() {
		m.ui.Load().Blur()
	}
	return !m.typingInCell()
}

// openScene opens a scene or template, by the name of its file. It returns false if that
// cannot be done now, and the window says why.
func (m *model) openScene(name string) bool {
	if !m.finishTyping() {
		return false
	}
	err := m.session().OpenScene(name)
	m.report(err)
	return err == nil
}

// afterSaving does something that would lose unsaved edits. If there are any, the user
// decides about them first.
func (m *model) afterSaving(next func()) {
	if !m.finishTyping() {
		return
	}
	if m.unsaved.Get() {
		m.askToSave(next)
		return
	}
	next()
}

func (m *model) askToSave(next func()) { m.ask(m.leaving, next) }

// ask opens a question. The answer can be to do what is next.
func (m *model) ask(question *fluidui.Property[bool], next func()) {
	m.mu.Lock()
	m.next = next
	m.mu.Unlock()
	question.Set(true)
}

// goOn does what ask was waiting to do.
func (m *model) goOn() {
	m.mu.Lock()
	next := m.next
	m.mu.Unlock()
	next()
}

func (m *model) leave() {
	m.left.Store(true)
	m.quit()
}

// dialogs are the questions the window can ask.
func dialogs(m *model) []fluidui.Element {
	question := func(id, title, text string, open *fluidui.Property[bool], answers ...fluidui.Element) fluidui.Element {
		cancel := fluidui.Button("Cancel").ID(id + "-cancel").Variant(fluidui.Outline).CloseTarget(id)
		row := []fluidui.Element{cancel}
		for _, answer := range answers {
			row = append(row, answer.CloseTarget(id))
		}
		return fluidui.AlertDialog(fluidui.FlexRow(row...).Gap(2 * space).Justify(fluidui.JustifyEnd)).
			ID(id).Title(title).Description(text).CancelID(id + "-cancel").BindOpen(open)
	}
	return []fluidui.Element{
		exportDialog(m),
		newProjectDialog(m),
		filePickerDialog(m),
		settingsDialog(m),
		finderDialog(m),
		question("leaving", "Save your edits?", "Some of them are not saved yet, and would be lost.", m.leaving,
			fluidui.Button("Don't save").ID("leaving-discard").Variant(fluidui.Destructive).OnClick(m.goOn),
			fluidui.Button("Save").ID("leaving-save").OnClick(func() {
				if m.save() {
					m.goOn()
				} else {
					m.goesOn = m.conflict.Get()
				}
			})),
		question("conflict", "Files have changed on disk", "Something else has changed what you have edited too. Loading a file ends your edits to it. Edits to other files stay.", m.conflict,
			fluidui.Button("Load from disk").ID("conflict-load").Variant(fluidui.Destructive).OnClick(func() { m.report(m.session().Revert()) }),
			fluidui.Button("Keep my edits").ID("conflict-replace").OnClick(func() {
				err := m.session().Save(true)
				if m.report(err); err == nil && m.goesOn {
					m.goOn()
				}
			})),
		question("renaming", "Rename everywhere?", "", m.renaming,
			fluidui.Button("Rename").ID("renaming-go").OnClick(m.goOn)).BindDescription(m.question),
		question("copying", "Copy what belongs to it too?", "", m.copying,
			fluidui.Button("Share").ID("copying-share").Variant(fluidui.Outline).OnClick(func() { m.share() }),
			fluidui.Button("Copy too").ID("copying-go").OnClick(m.goOn)).BindDescription(m.question),
		question("clearing", "Clear the build cache?", "", m.clearing,
			fluidui.Button("Clear").ID("clearing-go").Variant(fluidui.Destructive).OnClick(m.goOn)).BindDescription(m.question),
	}
}

package ui

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// command is something the user can do from a menu or with a shortcut.
type command struct {
	id, label string
	// key works together with Cmd, or Ctrl on other systems.
	key   fluidui.Key
	shift bool
	alt   bool
	do    func()
	// lists says that it does nothing unless a list of references has the focus, so its shortcut
	// is free for something else.
	lists bool
}

func (c command) sameKeys(other command) bool {
	return c.key != "" && c.key == other.key && c.shift == other.shift && c.alt == other.alt
}

// The menus that a workbench can have commands in. Those for entities are in the tree's menu
// too, and those for entries in the table's. The panels are at the end of the menu View.
const (
	fileMenu   = "File"
	editMenu   = "Edit"
	viewMenu   = "View"
	panelMenu  = "Panels"
	entityMenu = "Entity"
	entryMenu  = "Data"
)

// editCommands are the same for every workbench. What they take back is not.
func editCommands(m *workbench) []command {
	return []command{
		{id: "undo", label: "Undo", key: fluidui.KeyZ, do: func() { m.travel(fluidui.EditUndo, m.session().Undo) }},
		{id: "redo", label: "Redo", key: fluidui.KeyZ, shift: true, do: func() { m.travel(fluidui.EditRedo, m.session().Redo) }},
	}
}

// viewCommands are for the view that the user looks at: that of the surface, or the preview.
func viewCommands(m *workbench) []command {
	return []command{
		{id: "show-selection", label: "Show the Selection (F)", do: m.inView(func(v *viewControls) { v.of.showSelected() })},
		{id: "show-all", label: "Show Everything (Shift+F)", do: m.inView(func(v *viewControls) { v.of.showAll() })},
		{id: "center", label: "Fit in the Window", key: "0", do: m.inView((*viewControls).back)},
	}
}

func nothing() {}

// inTableOrScene makes one command of two.
func (m *model) inTableOrScene(inTable, inScene func()) func() {
	return func() {
		if m.hasTable.Get() {
			inTable()
		} else {
			inScene()
		}
	}
}

// commandsIn returns the commands that a workbench has in a menu.
func (m *workbench) commandsIn(name string) (commands []command) {
	for _, of := range m.menus {
		if of.name == name {
			commands = append(commands, of.commands...)
		}
	}
	return commands
}

// allCommands returns those of all menus, with those of the game at the end.
func (m *workbench) allCommands() []command { return append(m.editorCommands(), m.ofGame()...) }

// findCommand returns the first command that is meant. One that is only for lists comes after all
// others, because perform finds it if such a list has the focus.
func (m *workbench) findCommand(meant func(command) bool) (command, bool) {
	all := m.allCommands()
	at := slices.IndexFunc(all, func(c command) bool { return !c.lists && meant(c) })
	if at < 0 {
		at = slices.IndexFunc(all, meant)
	}
	if at < 0 {
		return command{}, false
	}
	return all[at], true
}

func (m *workbench) editorCommands() (commands []command) {
	for _, of := range m.menus {
		commands = append(commands, of.commands...)
	}
	return commands
}

// ofGame returns the commands of the game's own workbench.
func (m *workbench) ofGame() []command {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.gameCommands
}

func (c command) shortcut() string {
	if c.key == "" {
		return ""
	}
	keys := "CmdOrCtrl+"
	if c.shift {
		keys += "Shift+"
	}
	if c.alt {
		keys += "OptionOrAlt+"
	}
	return keys + string(c.key)
}

// menuBar is the application's menu while a window has the focus. On macOS it gets shortcuts
// before the window does; elsewhere, and in tests, shortcutPressed handles them. Only the main
// window opens recent projects.
func menuBar(m *workbench, main *model) *application.Menu {
	menu := application.NewMenu()
	if m.system == macOS {
		menu.AddRole(application.AppMenu)
	}
	own := m.ofGame()
	add := func(menu *application.Menu, commands []command) {
		for _, c := range commands {
			item := menu.Add(c.label).OnClick(func(*application.Context) { m.fromMenuBar(c) })
			// The system would choose between two with the same keys. perform does it for lists.
			taken := c.lists && slices.ContainsFunc(own, c.sameKeys)
			if c.shortcut() != "" && !taken {
				item.SetAccelerator(c.shortcut())
			}
		}
	}
	file := menu.AddSubmenu("File")
	add(file, m.commandsIn(fileMenu))
	if m == main.workbench {
		recent := file.AddSubmenu("Open Recent")
		for _, dir := range m.recent.Get() {
			recent.Add(projectName(dir)).OnClick(func(*application.Context) {
				if !m.asking() {
					main.openProject(dir)
				}
			})
		}
	}
	edit := menu.AddSubmenu("Edit")
	add(edit, m.commandsIn(editMenu))
	edit.AddSeparator()
	for _, role := range []application.Role{application.Cut, application.Copy, application.Paste, application.SelectAll} {
		edit.AddRole(role)
	}
	view := menu.AddSubmenu("View")
	add(view, m.commandsIn(viewMenu))
	view.AddSeparator()
	add(view, m.commandsIn(panelMenu))
	for _, name := range []string{entityMenu, entryMenu} {
		if commands := m.commandsIn(name); len(commands) > 0 {
			add(menu.AddSubmenu(name), commands)
		}
	}
	if len(own) > 0 {
		add(menu.AddSubmenu(m.tableNamed(m.of.Table).Workbench.Name), own)
	}
	menu.AddRole(application.WindowMenu)
	return menu
}

// fromMenuBar does a command on the UI thread, which the menu bar is not on.
func (m *workbench) fromMenuBar(c command) {
	if ui := m.ui.Load(); ui != nil {
		ui.Post(func() {
			if !m.asking() {
				m.perform(c)
			}
		})
	}
}

// perform does a command. What is for entries is for those of the list that has the
// focus, if one has. Such a list also gets the keys that the game has for something else.
func (m *workbench) perform(c command) {
	if all := m.editorCommands(); m.focusedList() != nil {
		if i := slices.IndexFunc(all, func(other command) bool { return other.lists && other.sameKeys(c) }); i >= 0 {
			c = all[i]
		}
	}
	if g := m.focusedList(); g != nil && slices.Contains([]string{"add", "duplicate", "delete", "move-up", "move-down"}, c.id) {
		g.act(c.id)
		return
	}
	if c.do != nil { // or it is only for lists
		c.do()
	}
}

// focusedList returns the grid with the focus if it is not one of a whole table:
// the animations of a sheet, or a list of references.
func (m *workbench) focusedList() *entryGrid {
	focused := m.ui.Load().Focused()
	for _, g := range m.grids() {
		if !g.whole && focused == g.rowsID() {
			return g
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, l := range m.lists {
		if focused == l.rowsID() {
			return l.entryGrid
		}
	}
	return nil
}

// shortcutPressed does the command that belongs to a key, if there is one.
func (m *workbench) shortcutPressed(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	main, other := modifiers.Control, modifiers.Meta
	if m.system == macOS {
		main, other = other, main
	}
	if m.passKeys || !main || other {
		return false
	}
	c, ok := m.findCommand(command{key: key, shift: modifiers.Shift, alt: modifiers.Alt}.sameKeys)
	if ok {
		m.perform(c)
	}
	return ok
}

// menuOptions is the menu of the tree. On an entity it has all its commands.
func (m *model) menuOptions(onEntity bool) []fluidui.SelectOption {
	var options []fluidui.SelectOption
	for _, c := range m.commandsIn(entityMenu) {
		disabled := !m.hasScene.Get() || !onEntity && c.id != "add"
		options = append(options, fluidui.SelectOption{Value: c.id, Label: c.label, Disabled: disabled})
	}
	return options
}

// entryOptions is the menu of the open table.
func (m *model) entryOptions() []fluidui.SelectOption {
	var options []fluidui.SelectOption
	for _, c := range slices.Concat(m.commandsIn(entityMenu), m.commandsIn(entryMenu)) {
		if c.id == "add-child" || c.id == "make-template" {
			continue // not for entries
		}
		disabled := !m.hasEntry.Get()
		if c.id == "add" {
			disabled = m.opened.Get().ReadOnly != ""
		}
		options = append(options, fluidui.SelectOption{Value: c.id, Label: c.label, Disabled: disabled})
	}
	return options
}

// act does what was picked in the menu of the tree or of the table.
func (m *model) act(id string) {
	for _, c := range slices.Concat(m.commandsIn(viewMenu), m.commandsIn(entityMenu), m.commandsIn(entryMenu)) {
		if c.id == id {
			c.do()
		}
	}
}

// openTable shows a table in the panel that has it, or else where the scene is. What was
// wrong in another one is forgotten.
func (m *model) openTable(name string) {
	key := m.entry.Get()
	if d := m.panelTables[name]; d != nil {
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
func (m *workbench) travel(inText fluidui.EditCommand, inSession func() (session.Place, bool)) {
	ui := m.ui.Load()
	typing := m.active != nil || m.typingInCell()
	if target := ui.CurrentEditTarget(); typing && target.Supports(inText) {
		// FluidUI does this by pressing the shortcut's keys again.
		m.passKeys = true
		_, _ = ui.DispatchEditCommand(target, inText) // it fails only if the field is gone
		m.passKeys = false
		return
	}
	if m.dropGestures() {
		return // that was the newest thing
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

// The choices for a new component: a type, a script by name, or a script that is to be made.
const (
	scriptChoice    = "Script: "
	newScriptChoice = "new script"
)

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
	return append(options, fluidui.SelectOption{Value: newScriptChoice, Label: "New Script…"})
}

// addComponent puts a new component after the others of the selected entity.
func (m *model) addComponent(choice string) {
	m.mu.Lock()
	state := m.state
	m.mu.Unlock()
	if state == nil {
		return
	}
	if choice == newScriptChoice {
		m.newScript.begin(state.ID)
		return
	}
	component := scene.ComponentData{Type: choice}
	if name, isScript := strings.CutPrefix(choice, scriptChoice); isScript {
		component = session.ScriptComponent(name)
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
	if !m.finishAllTyping() {
		return false
	}
	m.goesOn = false
	err := m.session().Save(false)
	if err != nil {
		m.toFront() // which asks or says what is wrong
	}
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

// mayLeave says if the editor can close now, and closes the other windows. If not, it asks the
// user, and the answer closes it.
func (m *model) mayLeave() bool {
	typing := slices.ContainsFunc(m.workbenches(), func(w *workbench) bool { return w.inField.Load() || w.typingInCell() })
	if m.left.Load() || !m.unsaved.Get() && !typing {
		m.closeWindows()
		return true
	}
	// What is being typed only counts on the UI thread, and may be the only edit.
	m.ui.Load().Post(func() {
		m.toFront()
		m.afterSaving(m.leave)
	})
	return false
}

// finishTyping is that of every workbench, and also for the name of something new in the list.
func (m *model) finishTyping() bool { return m.workbench.finishTyping() && m.list.finish() }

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

// askToDelete is about a scene or template, by the name of its file.
func (m *model) askToDelete(name string) {
	if !m.finishTyping() {
		return
	}
	inCode, err := m.session().UsesInCode(plainTitle(name))
	if m.report(err); err != nil {
		return
	}
	question := "This deletes " + plainTitle(name) + ", and cannot be undone."
	if len(inCode) > 0 {
		var lines []string
		for _, line := range inCode {
			lines = append(lines, line.String())
		}
		question += " The code has \"" + plainTitle(name) + "\" in " + enumerate(lines) + "."
	}
	m.question.Set(question)
	m.ask(m.deleting, func() { m.report(m.session().DeleteScene(name)) })
}

// afterSaving does something that would lose unsaved edits. If there are any, the user
// decides about them first.
func (m *model) afterSaving(next func()) {
	if !m.finishAllTyping() {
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
		question("deleting", "Delete the file?", "", m.deleting,
			fluidui.Button("Delete").ID("deleting-go").Variant(fluidui.Destructive).OnClick(m.goOn)).BindDescription(m.question),
	}
}

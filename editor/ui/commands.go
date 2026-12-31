package ui

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// command is something the user can do. It is registered once, for the kind of thing that it is
// about. Menus, shortcuts and buttons come from that.
type command struct {
	id, label string                // the ID stays the same
	labelOf   func(of thing) string // in place of the label, if it depends on the thing
	menu      string                // of the menu bar, for one that is about the whole window
	keys      shortcut
	do        func(of thing)
	named     func(of thing, name string) error // see takes
	can       func(of thing) error              // says why it cannot be done now; nil if it always can
	is        func() bool                       // for one that turns something on or off: if it is on
	apart     bool                              // a line comes before it in menus
	stays     bool                              // Undo does not take it back, so it asks for something first
}

// verb is what can be done to many kinds of things.
type verb struct {
	id, label string
	keys      shortcut
}

var (
	addVerb       = verb{"add", "Add", mainKey(fluidui.KeyN)}
	duplicateVerb = verb{"duplicate", "Duplicate", mainKey(fluidui.KeyD)}
	deleteVerb    = verb{"delete", "Delete", plainKey(fluidui.KeyBackspace)}
	renameVerb    = verb{"rename", "Rename", mainKey("r")}
	moveUpVerb    = verb{id: "move-up", label: "Move Up"}
	moveDownVerb  = verb{id: "move-down", label: "Move Down"}
)

// as gives a verb the name that it has for one kind of thing.
func (v verb) as(label string) verb { v.label = label; return v }

func (v verb) with(can func(of thing) error, do func(of thing)) command {
	return command{id: v.id, label: v.label, keys: v.keys, can: can, do: do}
}

// takes is for a command that needs a name: do lets the user type it, and named has it.
func (c command) takes(named func(of thing, name string) error) command { c.named = named; return c }

// just is for a command that is about nothing in particular.
func just(do func()) func(thing) { return func(thing) { do() } }

// commands has all commands of a window.
type commands struct {
	mu sync.Mutex // the game can get others at any time
	by map[kind][]command
}

// on registers commands for a kind of thing. Their order is that of all menus.
func (c *commands) on(k kind, all ...command) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.by[k] = append(c.by[k], all...)
}

// about returns those for a kind of thing.
func (c *commands) about(k kind) []command {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.by[k])
}

// replace puts others in place of the window's commands in a menu.
func (c *commands) replace(menu string, all []command) {
	c.mu.Lock()
	defer c.mu.Unlock()
	kept := slices.DeleteFunc(slices.Clone(c.by[wholeWindow]), func(c command) bool { return c.menu == menu })
	c.by[wholeWindow] = append(kept, in(menu, all)...)
}

// in puts commands in a menu of the menu bar.
func in(menu string, all []command) []command {
	for i := range all {
		all[i].menu = menu
	}
	return all
}

// The menus of the menu bar. The overlays and the panels are at the end of the menu View, and the
// menu of the game's own workbench has the name of that.
const (
	fileMenu    = "File"
	editMenu    = "Edit"
	viewMenu    = "View"
	overlayMenu = "Overlays"
	panelMenu   = "Panels"
	entityMenu  = "Entity"
	entryMenu   = "Data"
	ownMenu     = "own"
)

// thingMenu is a menu of the menu bar with the commands for a kind of thing, except those that
// an earlier one has already.
type thingMenu struct {
	name string
	of   kind
}

// editCommands are the same for every workbench. What they take back is not.
func editCommands(m *workbench) []command {
	return []command{
		{id: "undo", label: "Undo", keys: mainKey(fluidui.KeyZ), do: just(func() { m.travel(fluidui.EditUndo, m.session().Undo) })},
		{id: "redo", label: "Redo", keys: mainKey(fluidui.KeyZ).withShift(), do: just(func() { m.travel(fluidui.EditRedo, m.session().Redo) })},
	}
}

// addChildID is the command that adds an entity below another.
const addChildID = "add-child"

// goToID is the command that shows what a row refers to.
const goToID = "go"

// fitKeys are those of the command for how a view was at first.
var fitKeys = mainKey("0")

// viewCommands are for the view that the user looks at: that of the surface, or the preview.
func viewCommands(m *workbench) []command {
	return []command{
		{id: "show-selection", label: "Show the Selection (F)", do: just(m.inView(func(v *viewControls) { v.of.showSelected() }))},
		{id: "show-all", label: "Show Everything (Shift+F)", do: just(m.inView(func(v *viewControls) { v.of.showAll() }))},
		{id: "center", label: "Fit in the Window", keys: fitKeys, do: just(m.inView((*viewControls).back))},
	}
}

// rowCommands are for the rows of lists and of the inspector, the same for every workbench.
func (m *workbench) rowCommands() {
	of := func(remove verb) []command {
		return []command{
			addVerb.with(canAddRow, func(of thing) { of.list.add() }),
			duplicateVerb.with(canEditRow, func(of thing) { of.list.duplicate(of.key) }),
			remove.with(canEditRow, func(of thing) { of.list.remove(of.key) }),
			moveUpVerb.with(canEditRow, func(of thing) { of.list.move(of.key, -1) }),
			moveDownVerb.with(canEditRow, func(of thing) { of.list.move(of.key, 1) }),
		}
	}
	m.commands.on(aRow, of(deleteVerb)...)
	references := of(deleteVerb.as("Take off the List")) // the entry stays
	references[0].apart = true
	m.commands.on(aReference, command{id: goToID, label: "Go to It", can: isRow, do: func(of thing) { m.follow(of.at) }})
	m.commands.on(aReference, references...)
	m.commands.on(aField, command{id: "clear", label: "Clear", can: hasValue, do: func(of thing) { of.field.clear() }})
}

// menuItemsIn returns what a menu of the menu bar has.
func (m *workbench) menuItemsIn(name string) (items []command) {
	for _, c := range m.commands.about(wholeWindow) {
		if c.menu == name {
			items = append(items, c)
		}
	}
	before := map[string]bool{}
	for _, menu := range m.thingMenus {
		for _, c := range m.commands.about(menu.of) {
			if menu.name == name && !before[c.id] {
				items = append(items, c)
			}
			before[c.id] = true
		}
	}
	return items
}

// menuItems returns what all menus of the menu bar have.
func (m *workbench) menuItems() (items []command) {
	for _, name := range []string{fileMenu, editMenu, viewMenu, overlayMenu, panelMenu, ownMenu, entityMenu, entryMenu} {
		items = append(items, m.menuItemsIn(name)...)
	}
	return items
}

// menuBar is the application's menu while a window has the focus. On macOS it gets shortcuts
// before the window does; elsewhere, and in tests, pressed handles them. Only the main
// window opens recent projects.
func menuBar(m *workbench, main *model) *application.Menu {
	menu := application.NewMenu()
	if m.system == macOS {
		menu.AddRole(application.AppMenu)
	}
	own := m.menuItemsIn(ownMenu)
	add := func(menu *application.Menu, items []command) {
		for _, c := range items {
			if c.apart {
				menu.AddSeparator()
			}
			var item *application.MenuItem
			if c.is != nil {
				item = menu.AddCheckbox(c.label, c.is())
			} else {
				item = menu.Add(c.label)
			}
			item.OnClick(func(*application.Context) { m.fromMenuBar(c) })
			// The system would choose between two with the same keys. meant does that.
			taken := c.menu != ownMenu && slices.ContainsFunc(own, func(o command) bool { return o.keys == c.keys })
			if keys := c.keys.accelerator(); keys != "" && !taken {
				item.SetAccelerator(keys)
			}
		}
	}
	file := menu.AddSubmenu("File")
	add(file, m.menuItemsIn(fileMenu))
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
	add(edit, m.menuItemsIn(editMenu))
	edit.AddSeparator()
	for _, role := range []application.Role{application.Cut, application.Copy, application.Paste, application.SelectAll} {
		edit.AddRole(role)
	}
	view := menu.AddSubmenu("View")
	add(view, m.menuItemsIn(viewMenu))
	if overlays := m.menuItemsIn(overlayMenu); len(overlays) > 0 {
		view.AddSeparator()
		add(view.AddSubmenu(overlayMenu), overlays)
	}
	view.AddSeparator()
	add(view, m.menuItemsIn(panelMenu))
	for _, of := range m.thingMenus {
		add(menu.AddSubmenu(of.name), m.menuItemsIn(of.name))
	}
	if len(own) > 0 {
		add(menu.AddSubmenu(m.tableNamed(m.of.Table).Workbench.Name), own)
	}
	menu.AddRole(application.WindowMenu)
	return menu
}

// fromMenuBar does what an item of the menu bar is for, on the UI thread, which the menu bar is
// not on. On macOS it cannot be told apart from the shortcut of the item.
func (m *workbench) fromMenuBar(item command) {
	if ui := m.ui.Load(); ui != nil {
		ui.Post(func() {
			switch {
			case m.performOver != nil && m.performOver(item.isMeant):
			case !m.asking():
				m.performItem(item, m.inQuestion())
			}
		})
	}
}

// performItem does what an item of the menu bar means for a thing.
func (m *workbench) performItem(item command, of thing) {
	if c, of, ok := m.meant(of, item.isMeant); ok {
		m.perform(c, of)
	}
}

// isMeant says if another command is what an item of the menu bar stands for.
func (item command) isMeant(c command) bool {
	return c.id == item.id || item.keys.key != "" && c.keys == item.keys
}

// meant finds a command and what it is about. One for the thing comes before one for the whole
// window, also before one of the game's workbench.
func (m *workbench) meant(of thing, is func(command) bool) (command, thing, bool) {
	for _, about := range []thing{of, {}} {
		all := m.commands.about(about.kind)
		if i := slices.IndexFunc(all, is); i >= 0 {
			return all[i], about, true
		}
	}
	return command{}, thing{}, false
}

// perform does a command, or shows why it cannot be done.
func (m *workbench) perform(c command, of thing) {
	if err := c.check(of); err != nil {
		m.report(err)
		return
	}
	c.do(of)
}

func (c command) check(of thing) error {
	if c.can == nil {
		return nil
	}
	return c.can(of)
}

func (c command) labelFor(of thing) string {
	if c.labelOf != nil {
		return c.labelOf(of)
	}
	return c.label
}

// find returns the command with an ID for a thing.
func (m *workbench) find(id string, of thing) (command, bool) {
	all := m.commands.about(of.kind)
	i := slices.IndexFunc(all, func(c command) bool { return c.id == id })
	if i < 0 {
		return command{}, false
	}
	return all[i], true
}

// inFocus returns what a list or surface with the focus is about, or false if none has it.
func (m *workbench) inFocus() (thing, bool) {
	focused := m.ui.Load().Focused()
	if g := m.gridWith(focused); g != nil {
		return g.about(g.entry.Get()), true
	}
	return m.focusedThing(focused)
}

// inQuestion returns what commands are about: what has the focus, or else what is selected.
func (m *workbench) inQuestion() thing {
	if of, ok := m.inFocus(); ok {
		return of
	}
	return m.selectedThing()
}

// gridWith returns the grid whose rows have an ID, or nil.
func (m *workbench) gridWith(rowsID string) *entryGrid {
	for _, g := range m.grids() {
		if g.rowsID() == rowsID {
			return g
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, l := range m.lists {
		if l.rowsID() == rowsID {
			return l.entryGrid
		}
	}
	return nil
}

// pressed does the command that belongs to a key, if there is one.
func (m *workbench) pressed(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	keys, ok := m.shortcutOf(key, modifiers)
	if !ok || m.passKeys {
		return false
	}
	of, focused := m.inFocus()
	if !focused {
		if !keys.main {
			return false // it is for a text, or a button
		}
		of = m.selectedThing()
	}
	c, of, ok := m.meant(of, func(c command) bool { return c.keys == keys })
	if ok {
		m.perform(c, of)
	}
	return ok
}

// commandMenu puts the menu for a right click around an element. at returns what is at a point
// in the window.
func (m *workbench) commandMenu(id string, element fluidui.Element, at func(x, y float64) thing) fluidui.Element {
	var of thing
	menu := fluidui.NewContextMenu(fluidui.ContextMenuProps{OnAction: func(id string) { m.act(id, of) }}, element).ID(id).Grow(1)
	menu.Widget.OptionsAt = func(x, y float64) []fluidui.SelectOption {
		of = at(x, y)
		options := m.optionsOf(of)
		if len(options) == 0 {
			ui := m.ui.Load()
			ui.Post(ui.CloseSelect) // or there would be an empty box
		}
		return options
	}
	return menu
}

// optionsOf returns the menu of a thing.
func (m *workbench) optionsOf(of thing) (options []fluidui.SelectOption) {
	for _, c := range m.commands.about(of.kind) {
		if c.apart {
			options = append(options, fluidui.SelectOption{Kind: fluidui.MenuSeparator})
		}
		options = append(options, fluidui.SelectOption{Value: c.id, Label: c.labelFor(of), Shortcut: m.nameOf(c.keys), Disabled: c.check(of) != nil})
	}
	return options
}

// act does the command with an ID to a thing, for menus and buttons.
func (m *workbench) act(id string, of thing) {
	if c, ok := m.find(id, of); ok {
		m.perform(c, of)
	}
}

// buttonsFor returns what makes the buttons above a list. They are about the row that is
// selected there, and grey while their command cannot be done.
func buttonsFor[T any](m *workbench, list fluidui.Ref[T], selected fluidui.Ref[string], about func(key string) thing) func(id, icon, name, command string) fluidui.Element {
	return func(id, icon, name, command string) fluidui.Element {
		return iconButton(id, icon, name, func() { m.act(command, about(selected.Get())) }).
			BindEnabled(fluidui.Computed2(list, selected, func(_ T, key string) bool {
				of := about(key)
				c, ok := m.find(command, of)
				return ok && c.check(of) == nil
			}))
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
	switch view := tableViews + name; {
	case name == api.SettingsTable: // the inspector shows all of it
		m.panels.reveal(inspectorView)
	case m.panels.whereIs(view) != "":
		m.panels.reveal(view)
	default:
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

func (m *model) addEntity(thing) {
	m.selectNew(m.session().Add(session.New{Place: m.panel.middleSpot()}))
}

func (m *model) addChild(of thing) {
	m.selectNew(m.session().Add(session.New{Parent: of.at.Entity}))
}

func (m *model) duplicateEntity(of thing) {
	m.selectNew(m.session().Duplicate(of.at.Entity))
}

func (m *model) selectNew(id string, err error) {
	m.report(err)
	if err == nil {
		m.clearSearch() // it could leave the new entity out
		m.selected.Set(id)
	}
}

func (m *model) removeEntity(of thing) {
	_ = m.edit(scene.RemoveEntity{Entity: of.at.Entity}) // edit shows the error
}

func (m *model) renameEntity(of thing, name string) error {
	return m.edit(scene.Rename{Entity: of.at.Entity, Name: name})
}

func (m *model) move(entity, parent, before string) {
	m.report(m.session().Move(entity, parent, before))
}

func (m *model) addEntry(of thing) {
	key, err := m.session().AddEntry(of.at.Table)
	m.selectNewEntry(of.at.Table, key, err)
}

func (m *model) duplicateEntry(of thing) {
	table, key := of.at.Table, of.at.Key
	parts, err := m.session().PartsOf(table, key)
	if err != nil {
		m.report(err)
		return
	}
	copied := func(withParts bool) func() {
		return func() {
			twin, err := m.session().DuplicateEntry(table, key, withParts)
			m.selectNewEntry(table, twin, err)
		}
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

func (m *model) selectNewEntry(table, key string, err error) {
	m.report(err)
	if err != nil {
		return
	}
	if m.table.Get() != table {
		m.visit(session.Place{Table: table})
	}
	m.entry.Set(key)
}

// removeEntry deletes an entry. Where it is selected, the one after it is then, or the last.
func (m *model) removeEntry(of thing) {
	t := m.tableNamed(of.at.Table)
	at := entryIndex(t, of.at.Key)
	if m.editData(data.Remove{Table: t.Name, Key: of.at.Key}) != nil {
		return
	}
	left := slices.Delete(slices.Clone(t.Entries), at, at+1)
	if len(left) == 0 {
		return
	}
	next := left[min(at, len(left)-1)].Key
	if d := m.showing(t.Name); d != nil && d.entry.Get() == of.at.Key {
		d.entry.Set(next)
	}
	if m.table.Get() == t.Name && m.entry.Get() == of.at.Key {
		m.entry.Set(next)
	}
}

// moveEntry returns what moves an entry up or down.
func (m *model) moveEntry(by int) func(of thing) {
	return func(of thing) {
		if d := m.showing(of.at.Table); d != nil && !d.mayMove() {
			return
		}
		t := m.tableNamed(of.at.Table)
		if to := entryIndex(t, of.at.Key) + by; to >= 0 && to < len(t.Entries) {
			_ = m.editData(data.Move{Table: t.Name, Key: of.at.Key, To: to}) // it shows the error
		}
	}
}

// typeKey lets the user type another key for an entry, in its table.
func (m *model) typeKey(of thing) {
	m.visit(of.at) // the table can be closed
	m.ui.Load().Post(func() {
		if d := m.showing(of.at.Table); d != nil && d.grid != nil {
			m.report(d.grid.EditCell(of.at.Key, keyColumn))
		}
	})
}

// The choices for a new component: a type, a script by name, or a script that is to be made.
const (
	scriptChoice    = "Script: "
	newScriptChoice = "new script"
)

func componentChoices(components, scripts []string) []fluidui.SelectOption {
	var options []fluidui.SelectOption
	for _, name := range components {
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
	if m.left.Load() || !m.unsaved.Get() && !typing && m.tree.renaming.Get() == "" {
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

// finishTyping is that of every workbench, and also for the names that are typed in the lists.
func (m *model) finishTyping() bool {
	m.tree.finish()
	return m.workbench.finishTyping() && m.list.finish()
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

// deleteScene is about a scene or template. The session refuses if something uses it.
func (m *model) deleteScene(of thing) {
	if m.finishTyping() {
		m.report(m.session().DeleteScene(of.at.Scene))
	}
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

// ask opens a question. The answer can be to do what is next. An open finder is back after it.
func (m *model) ask(question *fluidui.Property[bool], next func()) {
	m.mu.Lock()
	m.next = next
	m.mu.Unlock()
	if m.finder.open.Get() {
		m.finder.stepAside(question)
		return
	}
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
	}
}

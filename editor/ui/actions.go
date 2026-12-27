package ui

import (
	"errors"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// action is something the user can do from a menu or with a shortcut.
type action struct {
	id, label string
	// key works together with Cmd, or Ctrl on other systems.
	key   fluidui.Key
	shift bool
	do    func(*model)
}

// The actions in the menu bar. Those for entities are in the tree's menu too.
var (
	fileActions = []action{
		{id: "open", label: "Open Project…", key: fluidui.KeyO, do: (*model).pickProject},
		{id: "new-scene", label: "New Scene…", do: (*model).newScene},
		{id: "new-template", label: "New Template…", do: func(m *model) { m.askForName(true) }},
		{id: "save", label: "Save", key: fluidui.KeyS, do: func(m *model) { m.save() }},
	}
	editActions = []action{
		{id: "undo", label: "Undo", key: fluidui.KeyZ, do: func(m *model) { m.travel(fluidui.EditUndo, m.session().Undo) }},
		{id: "redo", label: "Redo", key: fluidui.KeyZ, shift: true, do: func(m *model) { m.travel(fluidui.EditRedo, m.session().Redo) }},
	}
	viewActions = []action{
		{id: "center", label: "Go Back to the Game's Screen", key: "0", do: func(m *model) { m.panel.panTo(api.Vec2{}) }},
	}
	entityActions = []action{
		{id: "add", label: "Add Entity", key: fluidui.KeyN, do: (*model).addEntity},
		{id: "add-child", label: "Add Child", key: fluidui.KeyN, shift: true, do: (*model).addChild},
		{id: "duplicate", label: "Duplicate", key: fluidui.KeyD, do: (*model).duplicate},
		{id: "delete", label: "Delete", do: (*model).remove},
	}
)

func (a action) shortcut() string {
	if a.key == "" {
		return ""
	}
	if a.shift {
		return "CmdOrCtrl+Shift+" + string(a.key)
	}
	return "CmdOrCtrl+" + string(a.key)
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
	add(menu.AddSubmenu("View"), viewActions)
	add(menu.AddSubmenu("Entity"), entityActions)
	menu.AddRole(application.WindowMenu)
	return menu
}

// fromMenuBar does an action on the UI thread, which the menu bar is not on.
func (m *model) fromMenuBar(a action) {
	if ui := m.ui.Load(); ui != nil {
		ui.Post(func() {
			if !m.asking() {
				a.do(m)
			}
		})
	}
}

// shortcutPressed does the action that belongs to a key, if there is one.
func (m *model) shortcutPressed(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	command, other := modifiers.Control, modifiers.Meta
	if runtime.GOOS == "darwin" {
		command, other = other, command
	}
	if m.passKeys || !command || other || modifiers.Alt {
		return false
	}
	for _, actions := range [][]action{fileActions, editActions, viewActions, entityActions} {
		for _, a := range actions {
			if a.key == key && a.shift == modifiers.Shift {
				a.do(m)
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

// act does what was picked in the tree's menu.
func (m *model) act(id string) {
	for _, a := range entityActions {
		if a.id == id {
			a.do(m)
		}
	}
}

// travel goes back or forward in the text field with the focus, if the user has
// changed something there, and otherwise in the scene.
func (m *model) travel(inText fluidui.EditCommand, inSession func() (session.Place, bool)) {
	ui := m.ui.Load()
	if target := ui.CurrentEditTarget(); m.active != nil && target.Supports(inText) {
		// FluidUI does this by pressing the shortcut's keys again.
		m.passKeys = true
		_, _ = ui.DispatchEditCommand(target, inText) // it fails only if the field is gone
		m.passKeys = false
		return
	}
	m.report(nil)
	inSession()
}

func (m *model) addEntity() { m.selectNew(m.session().Add("")) }

func (m *model) addChild() {
	if m.hasEntity.Get() {
		m.selectNew(m.session().Add(m.selected.Get()))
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
	data := scene.ComponentData{Type: choice}
	if name, isScript := strings.CutPrefix(choice, scriptChoice); isScript {
		data = scene.ComponentData{Type: "Script", Fields: []api.Field{{Name: "Name", Value: api.Value{Kind: api.KindString, String: name}}}}
	}
	_ = m.edit(scene.AddComponent{Entity: state.ID, Index: len(state.Components), Component: data}) // edit shows the error
}

// save writes everything that has changed, and first counts what the user is
// typing. It reports false if that failed or needs a decision.
func (m *model) save() bool {
	if m.active != nil {
		m.active.commitText(m.activeInput)
	}
	err := m.session().Save(false)
	if errors.Is(err, session.ErrChangedOnDisk) {
		m.conflict.Set(true)
		return false
	}
	m.report(err)
	return err == nil
}

// asking says if a dialog waits for an answer.
func (m *model) asking() bool { return m.leaving.Get() || m.conflict.Get() || m.naming.Get() }

// mayLeave says if the editor can close now. If not, it asks the user, and the
// answer closes it.
func (m *model) mayLeave() bool {
	if m.left.Load() || !m.unsaved.Get() {
		return true
	}
	m.askToSave(m.leave)
	return false
}

// afterSaving does something that would lose edits. If they are unsaved, the user
// decides about them first.
func (m *model) afterSaving(unsaved *fluidui.Property[bool], next func()) {
	if unsaved.Get() {
		m.askToSave(next)
		return
	}
	next()
}

func (m *model) askToSave(next func()) {
	m.mu.Lock()
	m.next = next
	m.mu.Unlock()
	m.leaving.Set(true)
}

// goOn does what askToSave was waiting to do.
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
		newSceneDialog(m),
		question("leaving", "Save your edits?", "Some of them are not saved yet, and would be lost.", m.leaving,
			fluidui.Button("Don't save").ID("leaving-discard").Variant(fluidui.Destructive).OnClick(m.goOn),
			fluidui.Button("Save").ID("leaving-save").OnClick(func() {
				if m.save() {
					m.goOn()
				}
			})),
		question("conflict", "Files have changed on disk", "Something else has changed what you have edited too. Loading a file ends your edits to it. Edits to other files stay.", m.conflict,
			fluidui.Button("Load from disk").ID("conflict-load").Variant(fluidui.Destructive).OnClick(func() { m.report(m.session().Revert()) }),
			fluidui.Button("Keep my edits").ID("conflict-replace").OnClick(func() { m.report(m.session().Save(true)) })),
	}
}

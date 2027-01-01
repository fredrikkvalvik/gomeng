package ui

import (
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/project"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// work is what every workbench does to a session. An edit counts only for what it owns.
type work interface {
	ShowPreview(show protocol.ShowPreview)
	UseTool(at session.ToolPlace, call api.ToolCall, try bool, answered func(answer api.ToolAnswer, problem string))
	TouchPreview(at []api.Vec2, through bool, touched func(places []api.Vec3))
	EditData(at session.Place, edits ...data.Edit) error
	AddPart(owner api.DataID, path api.FieldPath) (key api.EntryKey, err error)
	Nudge(do func())
	Undo() (at session.Place, ok bool)
	Redo() (at session.Place, ok bool)
	Uses() ([]session.Use, error)
}

// workbench is a window of the editor, for working on one thing: a surface in the middle,
// panels around it, and commands in the menu bar. What it is for registers those with
// setSurface, addPanel and addCommands, so nothing in here knows what that is. The rest is what
// every window has: an inspector, a preview, tools, and the text field that the user is in.
type workbench struct {
	*shared
	on atomic.Pointer[work] // see session
	of session.Place        // the entry that the window is for; empty for the main one

	ui    atomic.Pointer[fluidui.UI] // nil until the window shows
	title *fluidui.Property[string]

	surface    surface
	panels     *panels
	commands   commands
	listeners  []listener          // see listen
	thingMenus []thingMenu         // of the menu bar
	refused    []string            // what the log says about shortcuts of the game's own workbench
	dialogs    []fluidui.Ref[bool] // which of them are open
	// What a window can have more of, or nil.
	keyDown func(ui *fluidui.UI, key fluidui.Key, modifiers fluidui.Modifiers) bool // true if the key was for it
	keyUp   func(ui *fluidui.UI, key fluidui.Key)
	grids   func() []*entryGrid // besides those in the inspector
	// performOver does a command in a list that lies over the window, if one is open and has it.
	performOver func(is func(command) bool) bool
	// focusedThing returns what something with the focus is about, by its ID, besides grids.
	focusedThing  func(id elementID) (thing, bool)
	selectedThing func() thing // what commands are about if nothing with the focus says so

	mistake *fluidui.Property[string] // what is wrong with what the user typed
	trouble *fluidui.Property[string] // what is wrong with the scripts, the files or an edit
	noGame  fluidui.Ref[string]       // why there is no game, unless the window says that elsewhere

	// The text field with the focus, for the UI thread only.
	mistyped    bool // the mistake is about a text from before, see goOn
	active      *field
	activeInput int
	inField     atomic.Bool     // active is set; for other threads
	tabbed      bool            // the last key was Tab
	trying      bool            // edits are only shown; see tryOut
	dragged     *numberDrag     // the number that the user drags, or nil; see holdNumber
	covering    *fluidui.Widget // lies over the whole window
	density     float64         // how many pixels of the display there are for each point, for the UI thread only
	passKeys    bool            // shortcuts are for the text field now
	clicks      clicks
	toggled     bool          // the last click on a header has folded or unfolded it
	holding     *viewControls // the view that Space is held for, or nil

	tables   *fluidui.Property[[]session.Table]
	comments *fluidui.Property[project.Comments] // as in a View
	// What the inspector shows: an entry of a table, unless table is empty.
	table    *fluidui.Property[api.TableName]
	entry    *fluidui.Property[api.EntryKey]
	opened   fluidui.Ref[session.Table] // that table, without a name if there is none
	hasTable fluidui.Ref[bool]
	preview  fluidui.Ref[session.Place] // the selected entry, if the game can show it by itself, or else what the window is for
	rows     *fluidui.Property[[]row]

	mode *fluidui.Property[string] // that the user has chosen, see modeOf

	shownEntry   *previewPanel
	surfaces     []*gripped           // all that can have marks of tools
	assets       fluidui.Ref[[]asset] // all of the game
	picker       *assetPicker
	spritePicker *spritePicker
	colors       *colorPicker
	sprites      *spritePictures

	visit     func(at session.Place)                                 // goes where something is
	rename    func(id api.DataID, to api.EntryKey) error             // nil if entries keep their key here
	elsewhere func(table api.TableName, field api.FieldName) bool    // the window has an editor of its own for a field of the selected entry; nil if it never has
	onHeader  func(header row) bool                                  // hears a click on a header, and says if that has chosen something; can be nil
	focused   func(id elementID)                                     // hears what gets the focus; can be nil
	others    func() []row                                           // what the inspector shows while no table is open; called with mu held
	drawn     map[rowKind]func(row) fluidui.Element                  // the rows that only this window has
	try       func(box *toolbox, ask toolAsked, changed []api.Field) // shows what a tool would do to something that is no entry

	mu    sync.Mutex // guards the fields below
	types api.Types
	// components and told are as in a View.
	components *scene.Catalogue
	told       bool
	folded     map[foldName]bool       // for all there is
	fields     map[elementID]*field    // by row key; kept, because old rows may still show
	lists      map[elementID]*itemList // by row key too
	found      usesFound
	tools      toolboxes
	own        map[string]*fluidui.Property[[]row] // of the panels that the game has for the window, by name, and of its mode without one
	tablesOf   *session.Table                      // the first one of the newest view, to see if there are others
}

// surface is the large area in the middle of a workbench.
type surface struct {
	element func() fluidui.Element
	view    func() *viewControls // for looking around in what is there now, or nil if that cannot be
	list    elementID            // a list that belongs to it: with the focus there, Space is for what is below the pointer
}

// newWorkbench returns a workbench for an entry, or the main one.
func newWorkbench(in *shared, of session.Place) *workbench {
	m := &workbench{
		shared:   in,
		of:       of,
		density:  1,
		title:    fluidui.NewProperty("Gomeng"),
		mistake:  fluidui.NewProperty(""),
		trouble:  fluidui.NewProperty(""),
		noGame:   in.failed,
		tables:   fluidui.NewProperty([]session.Table(nil)),
		comments: fluidui.NewProperty(project.Comments(nil)),
		table:    fluidui.NewProperty(api.NoTable),
		entry:    fluidui.NewProperty(api.NoKey),
		rows:     fluidui.NewProperty([]row(nil)),
		grids:    func() []*entryGrid { return nil },

		commands:      commands{by: map[kind][]command{}},
		focusedThing:  func(elementID) (thing, bool) { return thing{}, false },
		selectedThing: func() thing { return thing{} },

		others: func() []row { return nil },
		folded: map[foldName]bool{},
		fields: map[elementID]*field{},
		lists:  map[elementID]*itemList{},
		own:    map[string]*fluidui.Property[[]row]{},
		mode:   fluidui.NewProperty(""),
	}
	m.opened = fluidui.Computed2(m.tables, m.table, tableIn)
	m.hasTable = fluidui.Computed(m.opened, func(t session.Table) bool { return t.Name.IsSet() })
	m.preview = fluidui.Computed2(fluidui.Computed2(m.opened, m.entry, previewed), m.tables, func(at session.Place, tables []session.Table) session.Place {
		own := tableIn(tables, of.Table)
		if at == (session.Place{}) || own.Workbench != nil {
			return previewed(own, of.Key)
		}
		return at
	})
	m.panels = newPanels(m)
	m.assets = fluidui.Computed2(
		fluidui.Computed2(m.files, m.tables, func(files []session.File, tables []session.Table) []asset { return assetsOf(files, tables, nil, nil) }),
		fluidui.Computed2(m.templates, m.scenes, func(templates, scenes []paths.InGame) []asset { return assetsOf(nil, nil, templates, scenes) }),
		func(some, others []asset) []asset { return slices.Concat(some, others) })
	m.assets = fluidui.Computed2(m.assets, m.entities, func(others []asset, entities []session.Entity) []asset {
		return append(slices.Clip(others), entityAssets(entities)...)
	})
	m.picker, m.sprites = newAssetPicker(m), &spritePictures{m: m}
	m.spritePicker, m.colors = newSpritePicker(m), newColorPicker(m)
	m.dialogs = append(m.dialogs, m.picker.open, m.spritePicker.open)
	m.shownEntry = newPreviewPanel(m)
	m.surfaces = append(m.surfaces, &m.shownEntry.gripped)
	m.preview.Watch(func(session.Place) {
		// The session may be waiting for this, so ask it later.
		if ui := m.ui.Load(); ui != nil {
			ui.Post(m.shownEntry.rest)
		}
	})
	m.table.Watch(func(api.TableName) { m.showOther() })
	m.entry.Watch(func(api.EntryKey) { m.showOther() })
	m.mode.Watch(func(string) { m.refresh() })
	return m
}

// setSurface says what is in the middle.
func (m *workbench) setSurface(s surface) { m.surface = s }

// addPanel lets a panel show something. Without a home, it starts in the next place: the
// first one left, then right, at the bottom, and left again. What starts in the same place as
// another waits in the menu.
func (m *workbench) addPanel(v panelView) { m.panels.add(v) }

// addCommands registers commands that are about the whole window, in a section of the menu bar.
// Their shortcuts work while this window has the focus.
func (m *workbench) addCommands(s menuSection, all ...command) {
	m.commands.on(wholeWindow, in(s, all)...)
}

// session is where the window sends what the user does.
func (m *workbench) session() work {
	if on := m.on.Load(); on != nil {
		return *on
	}
	return m.shared.session()
}

// lookAt makes an entry what the inspector shows, or the scene if there is no table.
func (m *workbench) lookAt(id api.DataID) {
	m.table.Set(id.Table)
	m.entry.Set(id.Key)
}

// element is the whole window. Things go above and below the panes, and dialogs on top.
func (m *workbench) element(above, below, dialogs []fluidui.Element) fluidui.Element {
	parts := slices.Concat(above, []fluidui.Element{
		m.panels.element(m.surface.element()).Grow(1).BindVisible(m.hasProject), problemStrip(m),
	}, below, []fluidui.Element{m.cover(), m.colors.element(), assetPickerDialog(m), spritePickerDialog(m)}, dialogs)
	return whenShown(fluidui.FlexColumn(parts...).ID("editor").Fill(), func(ui *fluidui.UI, _ elementID) {
		m.ui.Store(ui)
		ui.OnKey = m.keyPressed(ui)
		ui.OnActionError = func(failed *fluidui.ActionError) bool { // or else FluidUI shows it to the user
			m.fault(failed.Error())
			return true
		}
		ui.OnEvent = func(event fluidui.Event) {
			if event.Type != fluidui.Focus {
				return
			}
			m.goOn()
			id := elementID(event.ID)
			m.colors.focusWent(id)
			m.sectionOfFocus(id)
			if m.focused != nil {
				m.focused(id)
			}
		}
		ui.OnKeyUp = func(key fluidui.Key, _ fluidui.Modifiers) {
			if key == fluidui.KeySpace {
				m.holdView(nil)
			}
			if m.keyUp != nil {
				m.keyUp(ui, key)
			}
		}
	})
}

const openCodeID elementID = "problem-code"

// problemStrip has a fixed height, so that a long compiler error scrolls
// instead of pushing everything else away.
func problemStrip(m *workbench) fluidui.Element {
	problem := fluidui.Computed2(m.mistake, fluidui.Computed2(m.noGame, m.trouble, joined), joined)
	return fluidui.FlexColumn(
		line(),
		fluidui.FlexRow(
			fluidui.ScrollArea(
				fluidui.FlexColumn(
					fluidui.Text("").ID("problem").BindText(problem).Tone(fluidui.ToneDestructive),
				).Width(fluidui.Percent(100)).Padding(space, 2*space),
			).ID("problems").Grow(1).Basis(fluidui.Px(0)).Height(fluidui.Percent(100)),
			m.codeButton(openCodeID, problem),
		).Grow(1).Width(fluidui.Percent(100)).Padding(0, space, 0, 0),
	).ID("problem-strip").Height(fluidui.Px(64)).NoShrink().BindVisible(fluidui.Computed(problem, func(text string) bool { return text != "" }))
}

// joined returns two problems below each other.
func joined(first, second string) string { return strings.TrimSpace(first + "\n" + second) }

// codeButton opens the code that a problem names, and is there only if it names some.
func (m *workbench) codeButton(id elementID, problem fluidui.Ref[string]) fluidui.Element {
	return iconButton(id, lucide.SquarePen, "Open the code", func() { m.openNamed(problem.Get()) }).
		BindVisible(fluidui.Computed(problem, func(text string) bool { _, ok := session.CodeIn(text); return ok }))
}

// keyPressed returns the handler for shortcuts, and for the keys that mean
// something of their own in a text field. It returns true for a key that needs nothing more.
func (m *workbench) keyPressed(ui *fluidui.UI) func(fluidui.Key, fluidui.Modifiers) bool {
	return func(key fluidui.Key, modifiers fluidui.Modifiers) bool {
		m.tabbed = key == fluidui.KeyTab
		if m.asking() {
			return false
		}
		if key == fluidui.KeyEscape && (m.putBackNumber() || m.active == nil && m.colors.escape()) {
			return true
		}
		if m.pressed(key, modifiers) {
			return true
		}
		if m.keyDown != nil && m.keyDown(ui, key, modifiers) {
			return true
		}
		if v := m.viewAt(ui); key == fluidui.KeySpace && v != nil && modifiers == (fluidui.Modifiers{}) {
			m.holdView(v)
			return true
		}
		if m.active == nil {
			return key == fluidui.KeyEscape && m.leaveSections() // a surface has ended its own things before
		}
		f, i, id := m.active, m.activeInput, focusedIn(ui)
		switch key {
		case fluidui.KeyEscape:
			f.cancel(i)
			ui.Blur()
			return true
		case fluidui.KeyUp, fluidui.KeyDown:
			step := 1.0
			if modifiers.Shift {
				step = 10
			}
			if key == fluidui.KeyDown {
				step = -step
			}
			text, ok := f.stepped(i, step)
			if !ok {
				return f.isNumber()
			}
			// Typing it is the only way to change a text that has focus.
			selectAll(ui, id)
			ui.TextInput(text)
			selectAll(ui, id)
			m.session().Nudge(func() { f.commitText(i) })
			return true
		}
		return false
	}
}

// toggle folds or unfolds what is under the headers with a name.
func (m *workbench) toggle(name foldName) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.folded[name] = !m.folded[name]
	m.setRows()
}

// foldAll folds all headers of some rows, or unfolds them if all are folded.
func (m *workbench) foldAll(rows *fluidui.Property[[]row]) {
	m.mu.Lock()
	defer m.mu.Unlock()
	open := slices.ContainsFunc(rows.Get(), func(r row) bool { return r.folds() && !r.folded })
	for changed := true; changed; { // what unfolds can have headers in it that are folded too
		changed = false
		for _, r := range rows.Get() {
			if name := r.foldName(); r.folds() && m.folded[name] != open {
				m.folded[name], changed = open, true
			}
		}
		if changed {
			m.setRows()
		}
	}
}

// refresh shows what is selected now.
func (m *workbench) refresh() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.setRows()
}

// showOther is refresh for another entry.
func (m *workbench) showOther() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.findUses()
	m.setRows()
}

// setRows updates the rows of the inspector and of the panels that the game has. Call it with
// mu held.
func (m *workbench) setRows() {
	m.rows.Set(m.showRows())
	m.showOwnPanels()
	m.wake() // the surfaces show some of what has changed, too
}

// wake lets the window have a frame, in which its surfaces see what has changed. It is for
// any goroutine.
func (m *workbench) wake() {
	if ui := m.ui.Load(); ui != nil {
		ui.Post(func() {})
	}
}

// show takes over a new view of the session.
func (m *workbench) show(v session.View) {
	m.trouble.Set(v.Problem)
	m.tables.Set(v.Tables)
	m.comments.Set(v.Comments)
	m.mu.Lock()
	defer m.mu.Unlock()
	if ui := m.ui.Load(); ui != nil && typesID(m.types) != typesID(v.Types) {
		ui.Post(func() { m.dropGestures() }) // the new code knows nothing of them
	}
	m.types, m.components, m.told = v.Types, v.Components, v.Told
	var first *session.Table
	if len(v.Tables) > 0 {
		first = &v.Tables[0]
	}
	if first != m.tablesOf {
		m.tablesOf = first
		m.findUses()
	}
	m.setRows()
}

// showRows updates the fields of what is selected, an entry while a table is open, and
// returns its rows. Call it with mu held.
func (m *workbench) showRows() []row {
	// Right after a change, m.opened can still be the table before.
	if t := m.tableNamed(m.table.Get()); t.Name.IsSet() {
		return m.showEntry(t)
	}
	return m.others()
}

func (m *workbench) field(key elementID) *field {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.fields[key]
}

// enterField notes that input i of a field got the focus.
func (m *workbench) enterField(f *field, i int) {
	m.active, m.activeInput = f, i
	m.inField.Store(true)
	f.begin(i)
}

// leaveField is called when the active text field lost the focus.
func (m *workbench) leaveField() {
	if m.active != nil {
		m.active.end(m.activeInput)
		m.active = nil
		m.inField.Store(false)
	}
}

// finishTyping makes the edit that the user is typing. It returns false if the text does
// not fit, and the window says why.
func (m *workbench) finishTyping() bool {
	if m.active != nil && !m.active.commitText(m.activeInput) {
		return false
	}
	if m.typingInCell() {
		m.ui.Load().Blur()
	}
	return !m.typingInCell()
}

// typingInCell says if a cell of a table is being edited.
func (m *workbench) typingInCell() bool {
	if slices.ContainsFunc(m.grids(), (*entryGrid).typing) {
		return true
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, l := range m.lists {
		if l.typing() {
			return true
		}
	}
	return false
}

// asking says if a dialog waits for an answer.
func (m *workbench) asking() bool {
	return slices.ContainsFunc(m.dialogs, func(open fluidui.Ref[bool]) bool { return open.Get() })
}

// reportTyped is report for a text that does not fit. The field has the old value again, so
// the error stays only until the user goes on, see goOn.
func (m *workbench) reportTyped(err error) {
	m.report(err)
	if ui := m.ui.Load(); ui != nil {
		ui.Post(func() { m.mistyped = m.mistake.Get() == err.Error() }) // the click that left the field is over then
	}
}

// goOn clears what is wrong with a text that the user typed before.
func (m *workbench) goOn() {
	if m.mistyped {
		m.mistyped = false
		m.report(nil)
	}
}

// report shows an error, or clears the last one.
func (m *workbench) report(err error) {
	if err != nil {
		m.mistake.Set(err.Error())
		return
	}
	m.mistake.Set("")
}

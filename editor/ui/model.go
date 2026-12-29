package ui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// controls is what the window does to a session.
type controls interface {
	Run()
	Stop()
	Select(id string)
	SetPlaying(playing bool)
	ShowPictures(show protocol.Show)
	ShowPreview(show protocol.ShowPreview)
	DrawThumbnail(file string, side int)
	Pick(at api.Vec2, picked func(*protocol.Placement))
	Measure(measured func(scene.Extent))
	UseTool(at session.ToolPlace, call api.ToolCall, try bool, answered func(answer api.ToolAnswer, problem string))
	Touch(entity string, at []api.Vec2, touched func(places []api.Vec3))
	Preview(edit scene.Edit)
	Edit(edit scene.Edit) error
	Follow(entity string, component int, field string) error
	FollowAll(entity string) error
	Unlink(entity string) error
	MakeTemplate(entity, name string) error
	TemplateIs3D(name string) (bool, error)
	Add(what session.New) (id string, err error)
	Duplicate(entity string) (id string, err error)
	Move(entity, parent, before string) error
	Undo() (at session.Place, ok bool)
	Redo() (at session.Place, ok bool)
	Save(replace bool) error
	Revert() error
	OpenScene(name string) error
	PutUnder(template bool, name, under string) error
	NewScene(name string, in3D bool) error
	CopyScene(of, name string) error
	NewTemplate(name string) error
	Export() (folder string, err error)
	EditData(at session.Place, edits ...data.Edit) error
	AddEntry(table string) (key string, err error)
	AddPart(table, owner, field string) (key string, err error)
	PartsOf(table, key string) ([]session.Part, error)
	DuplicateEntry(table, key string, withParts bool) (copied string, err error)
	RenameEntry(table, key, to string) error
	Uses() ([]session.Use, error)
	UsesInCode(key string) ([]session.CodeLine, error)
	ScriptCode(name string) (session.CodeLine, error)
	OpenCode(command string, at session.CodeLine) error
}

// model is what the window shows. The session updates it through show, and the
// widgets follow its properties.
type model struct {
	current atomic.Pointer[controls] // see session

	// What the window needs from the rest of the program.
	open           func(dir string) (controls, error)
	recentProjects func() []string
	pickFolder     func() (string, error) // empty if the user has cancelled
	pickPlace      func() (string, error) // the same for where a new game goes
	newGamesIn     func() string          // where the last one went
	makeGame       func(parent, name string) (dir string, err error)
	showFolder     func(dir string) error // outside the editor
	emptyLog       func()
	note           func(text string) // puts a line in the log
	cache          session.Cache
	playSound      func(file string) error // or stop it, if it plays

	switching sync.Mutex                 // held while a project is opened
	ui        atomic.Pointer[fluidui.UI] // nil until the window shows
	quit      func()
	left      atomic.Bool // the user has decided to close the editor

	status     *fluidui.Property[string]
	mistake    *fluidui.Property[string] // what is wrong with what the user typed
	trouble    *fluidui.Property[string] // what is wrong with the game
	problem    fluidui.Ref[string]       // both of them
	hasProblem fluidui.Ref[bool]
	running    *fluidui.Property[bool]
	stopped    *fluidui.Property[bool]
	playing    *fluidui.Property[bool]
	canPlay    fluidui.Ref[bool]
	entities   *fluidui.Property[[]session.Entity]
	selected   *fluidui.Property[string]
	rows       *fluidui.Property[[]row]
	hasScene   *fluidui.Property[bool]
	has3D      fluidui.Ref[bool]       // something of the scene is in the 3D world
	ownEye     *fluidui.Property[bool] // the user looks at that with an eye of their own
	lentFocus  bool                    // the scene has the focus of the list while F is held
	ownView3D  fluidui.Ref[bool]       // that is so now: never while the game plays
	brushText  *fluidui.Property[string]
	hasEntity  *fluidui.Property[bool] // one is selected that can be edited
	title      *fluidui.Property[string]
	scripts    *fluidui.Property[[]string]
	choices    fluidui.Ref[[]fluidui.SelectOption] // of components to add
	dir        *fluidui.Property[string]           // the whole path of the project
	files      *fluidui.Property[[]session.File]
	tables     *fluidui.Property[[]session.Table]
	// What the user has clicked last, which is what the inspector shows: an entry of a
	// table, or something in the scene. Then table is empty.
	table    *fluidui.Property[string]
	entry    *fluidui.Property[string]  // a key
	opened   fluidui.Ref[session.Table] // that table, without a name if there is none
	hasTable fluidui.Ref[bool]
	// The table that is in the middle in place of the scene, or nothing.
	middle        *fluidui.Property[string]
	tableInMiddle fluidui.Ref[bool]
	sceneInMiddle fluidui.Ref[bool]
	hasEntry      fluidui.Ref[bool] // one is selected that can be edited
	sheet         fluidui.Ref[openSheet]
	preview       fluidui.Ref[session.Place] // the selected entry, if the game can show it by itself

	unsaved *fluidui.Property[bool] // something is
	// unsavedScenes are the names of scenes and templates.
	unsavedScenes *fluidui.Property[[]string]

	// The dialogs that are open.
	leaving  *fluidui.Property[bool] // about unsaved edits; next has what comes after
	conflict *fluidui.Property[bool]
	goesOn   bool                      // keeping the edits in a conflict ends what leaving has asked about; for the UI thread only
	renaming *fluidui.Property[bool]   // what else changes; next does it
	copying  *fluidui.Property[bool]   // whether to copy the parts too
	clearing *fluidui.Property[bool]   // whether to clear the build cache
	question *fluidui.Property[string] // what those two say
	share    func()                    // the other answer to copying, for the UI thread only

	exporting exporting
	creating  newProject
	picker    *filePicker
	browser   *fileBrowser
	finder    *finder
	snapping  *snapping
	code      *codeOpener
	clicks    clicks

	thumbnails *thumbnails

	noProject   *fluidui.Property[bool]
	hasProject  fluidui.Ref[bool]
	recent      *fluidui.Property[[]string] // directories
	project     *fluidui.Property[contents]
	projectName fluidui.Ref[string]
	outside     *fluidui.Property[bool] // the user has left the inside of the scene
	inside      fluidui.Ref[bool]       // the project view shows that
	sceneFile   *fluidui.Property[string]
	search      *fluidui.Property[string] // what the names in the entity list must have
	scenes      *fluidui.Property[[]string]
	templates   *fluidui.Property[[]string]

	logged       *fluidui.Property[[]session.LogLine]
	shownLog     fluidui.Ref[[]session.LogLine]
	logTitle     fluidui.Ref[string]
	onlyProblems *fluidui.Property[bool]

	panel      *scenePanel
	shownEntry *previewPanel
	tree       *entityTree
	list       *projectList
	trail      *trail
	data       *dataTable // the one in the middle
	panels     *panels
	sheets     *sheetEditor

	// The text field with the focus, for the UI thread only.
	active      *field
	activeInput int
	inField     atomic.Bool     // active is set; for other threads
	tabbed      bool            // the last key was Tab
	trying      bool            // edits are only shown; see tryOut
	dragged     *numberDrag     // the number that the user drags, or nil; see holdNumber
	covering    *fluidui.Widget // lies over the whole window
	density     float64         // how many pixels of the display there are for each point, for the UI thread only
	passKeys    bool            // shortcuts are for the text field now

	mu       sync.Mutex            // guards the fields below
	next     func()                // what to do when unsaved edits are saved or given up
	state    *protocol.EntityState // what the rows show
	name     string                // of that entity
	readOnly bool                  // it is not in the scene being edited
	link     *session.Link         // nil if it does not come from a placed template
	brush    *brush                // nil if the user does not paint
	types    api.Types
	folded   map[string]bool     // by the label of the header, for all entities
	fields   map[string]*field   // by row key; kept, because old rows may still show
	refs     map[string]*refList // by row key too
	found    usesFound
	tools    toolbox
	tablesOf *session.Table // the first one of the newest view, to see if there are others
}

func newModel() *model {
	m := &model{
		density:       1,
		status:        fluidui.NewProperty(""),
		mistake:       fluidui.NewProperty(""),
		trouble:       fluidui.NewProperty(""),
		running:       fluidui.NewProperty(false),
		stopped:       fluidui.NewProperty(false),
		playing:       fluidui.NewProperty(false),
		entities:      fluidui.NewProperty([]session.Entity(nil)),
		selected:      fluidui.NewProperty(""),
		rows:          fluidui.NewProperty([]row(nil)),
		hasScene:      fluidui.NewProperty(false),
		hasEntity:     fluidui.NewProperty(false),
		brushText:     fluidui.NewProperty(""),
		unsaved:       fluidui.NewProperty(false),
		unsavedScenes: fluidui.NewProperty([]string(nil)),
		title:         fluidui.NewProperty("Gomeng"),
		scripts:       fluidui.NewProperty([]string(nil)),
		dir:           fluidui.NewProperty(""),
		files:         fluidui.NewProperty([]session.File(nil)),
		tables:        fluidui.NewProperty([]session.Table(nil)),
		table:         fluidui.NewProperty(""),
		entry:         fluidui.NewProperty(""),
		middle:        fluidui.NewProperty(""),
		leaving:       fluidui.NewProperty(false),
		conflict:      fluidui.NewProperty(false),
		renaming:      fluidui.NewProperty(false),
		copying:       fluidui.NewProperty(false),
		clearing:      fluidui.NewProperty(false),
		question:      fluidui.NewProperty(""),
		exporting:     newExporting(),
		creating:      newNewProject(),
		noProject:     fluidui.NewProperty(true),
		recent:        fluidui.NewProperty([]string(nil)),
		project:       fluidui.NewProperty(contents{}),
		outside:       fluidui.NewProperty(false),
		sceneFile:     fluidui.NewProperty(""),
		search:        fluidui.NewProperty(""),
		scenes:        fluidui.NewProperty([]string(nil)),
		templates:     fluidui.NewProperty([]string(nil)),
		ownEye:        fluidui.NewProperty(true),
		logged:        fluidui.NewProperty([]session.LogLine(nil)),
		onlyProblems:  fluidui.NewProperty(false),
		folded:        map[string]bool{},
		fields:        map[string]*field{},
		refs:          map[string]*refList{},
	}
	m.thumbnails = newThumbnails(func() {
		if ui := m.ui.Load(); ui != nil {
			ui.Post(func() {})
		}
	}, func(file string) { m.session().DrawThumbnail(file, thumbnailSide) })
	m.snapping = newSnapping()
	m.code = newCodeOpener()
	m.picker = newFilePicker(m)
	m.browser = newFileBrowser(m, "files", m.openCard)
	m.finder = newFinder(m)
	m.browser.drags = true
	m.panel = newScenePanel(m)
	m.tree = &entityTree{model: m, unfolded: map[string]bool{}}
	m.list = newProjectList(m)
	m.trail = newTrail()
	m.data = newDataTable(m, gridID, m.middle)
	m.panels = newPanels(m)
	m.tableInMiddle = fluidui.Computed(m.data.opened, func(t session.Table) bool { return t.Name != "" })
	m.sceneInMiddle = fluidui.Computed(m.data.opened, func(t session.Table) bool { return t.Name == "" })
	m.inside = fluidui.Computed2(fluidui.Computed2(m.sceneInMiddle, m.outside, func(scene, outside bool) bool { return scene && !outside }), m.hasScene, func(in, open bool) bool { return in && open })
	m.inside.Watch(func(bool) { m.clearSearch() }) // it was about the other list
	m.projectName = fluidui.Computed(m.dir, filepath.Base)
	m.opened = fluidui.Computed2(m.tables, m.table, tableIn)
	m.hasTable = fluidui.Computed(m.opened, func(t session.Table) bool { return t.Name != "" })
	m.hasEntry = fluidui.Computed2(m.opened, m.entry, canEditEntry)
	m.sheet = fluidui.Computed2(m.data.opened, m.data.entry, sheetIn)
	m.sheets = newSheetEditor(m)
	m.preview = fluidui.Computed2(m.opened, m.entry, previewed)
	m.shownEntry = newPreviewPanel(m)
	m.preview.Watch(func(session.Place) {
		// The session may be waiting for this, so ask it later.
		if ui := m.ui.Load(); ui != nil {
			ui.Post(m.shownEntry.rest)
		}
	})
	m.problem = fluidui.Computed2(m.mistake, m.trouble, func(mistake, trouble string) string {
		return strings.TrimSpace(mistake + "\n" + trouble)
	})
	m.hasProblem = fluidui.Computed(m.problem, func(p string) bool { return p != "" })
	m.canPlay = fluidui.Computed(m.playing, func(playing bool) bool { return !playing })
	var none controls = noProject{}
	m.current.Store(&none)
	m.selected.Watch(func(id string) {
		m.session().Select(id)
		if id != "" {
			m.closeTable()
		}
	})
	m.table.Watch(func(string) { m.showOther() })
	m.entry.Watch(func(string) { m.followEntry(); m.showOther() })
	m.hasProject = fluidui.Computed(m.noProject, func(none bool) bool { return !none })
	m.has3D = fluidui.Computed(m.entities, in3D)
	both := func(a, b bool) bool { return a && b }
	m.ownView3D = fluidui.Computed2(fluidui.Computed2(m.has3D, m.ownEye, both), m.playing, func(own, playing bool) bool { return own && !playing })
	m.shownLog = fluidui.Computed2(m.logged, m.onlyProblems, filterLog)
	m.logTitle = fluidui.Computed(m.logged, logTitle)
	m.choices = fluidui.Computed(m.scripts, componentChoices)
	return m
}

// session is where the window's actions go.
func (m *model) session() controls { return *m.current.Load() }

// connect makes a project the one that the window works on.
func (m *model) connect(c controls) {
	m.current.Store(&c)
	m.noProject.Set(false)
}

func (m *model) run() { m.session().Run() }

func (m *model) stop() { m.session().Stop() }

func (m *model) play() { m.session().SetPlaying(true) }

func (m *model) pause() { m.session().SetPlaying(false) }

// toggle folds or unfolds what is under the headers with a label.
func (m *model) toggle(label string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.folded[label] = !m.folded[label]
	m.rows.Set(m.showRows())
}

// refresh shows what is selected now.
func (m *model) refresh() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows.Set(m.showRows())
}

// showOther is refresh for another entry.
func (m *model) showOther() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.findUses()
	m.rows.Set(m.showRows())
}

// enterField notes that input i of a field got the focus.
func (m *model) enterField(f *field, i int) {
	m.active, m.activeInput = f, i
	m.inField.Store(true)
	f.begin(i)
}

// leaveField is called when the active text field lost the focus.
func (m *model) leaveField() {
	if m.active != nil {
		m.active.end(m.activeInput)
		m.active = nil
		m.inField.Store(false)
	}
}

// show takes over a new view of the session.
func (m *model) show(v session.View) {
	m.status.Set(statusOf(v))
	m.trouble.Set(v.Problem)
	m.running.Set(v.Phase == session.Running)
	m.stopped.Set(v.Phase == session.Stopped)
	m.playing.Set(v.Playing)
	m.entities.Set(v.Entities)
	m.sceneFile.Set(v.SceneFile)
	m.project.Set(contentsOf(v))
	m.scenes.Set(v.Scenes)
	m.templates.Set(v.Templates)
	m.hasScene.Set(v.SceneFile != "")
	m.unsaved.Set(v.Unsaved)
	m.unsavedScenes.Set(v.UnsavedScenes)
	m.title.Set(titleOf(v))
	m.scripts.Set(v.Scripts)
	m.dir.Set(v.Dir)
	m.files.Set(v.Files)
	m.tables.Set(v.Tables)
	m.thumbnails.follow(v.Dir, v.Changed, sheetsIn(v.Tables))
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state, m.name, m.readOnly, m.link, m.types = v.Selected, "", false, v.Link, v.Types
	for _, e := range v.Entities {
		if v.Selected != nil && e.ID == v.Selected.ID {
			m.name, m.readOnly = e.Name, e.Running
		}
	}
	m.hasEntity.Set(v.Selected != nil && !m.readOnly)
	var first *session.Table
	if len(v.Tables) > 0 {
		first = &v.Tables[0]
	}
	if first != m.tablesOf {
		m.tablesOf = first
		m.findUses()
	}
	m.rows.Set(m.showRows())
}

func titleOf(v session.View) string {
	title := v.Project + " – Gomeng"
	switch {
	case v.SceneFile == "":
		return title
	case v.Unsaved:
		return session.SceneTitle(v.SceneFile) + " (unsaved) – " + title
	}
	return session.SceneTitle(v.SceneFile) + " – " + title
}

func statusOf(v session.View) string {
	switch {
	case v.Rebuilding && v.Playing:
		return "Playing, building the new version…"
	case v.Rebuilding:
		return "Paused, building the new version…"
	case v.Phase == session.Building:
		return "Building the game…"
	case v.Phase == session.Starting:
		return "Starting the game…"
	case v.Phase == session.Stopped:
		return "The game has stopped"
	}
	status := "Paused"
	if v.Playing {
		status = "Playing"
	}
	if v.Elsewhere != "" {
		status += " in " + session.SceneTitle(v.Elsewhere) + ". Stop goes back to " + session.SceneTitle(v.SceneFile)
	}
	return status
}

// showRows updates the fields of what is selected, an entry while a table is open
// and otherwise an entity, and returns its rows. Call it with mu held.
func (m *model) showRows() []row {
	// Right after a change, m.opened can still be the table before.
	if t := m.tableNamed(m.table.Get()); t.Name != "" {
		return m.showEntry(t)
	}
	return m.showEntity()
}

// showEntity does so for the selected entity. Call it with mu held.
func (m *model) showEntity() []row {
	m.keepBrush()
	state := m.state
	if state == nil {
		return nil
	}
	form := &form{m: m, readOnly: m.readOnly, linked: m.link != nil}
	show := func(key string, of scene.OwnField, kind rowKind, v api.Value, known api.FieldShape, edit func(api.Value) scene.Edit) {
		name, typ := of.Field, ""
		if of.Component != scene.TransformIndex {
			typ = state.Components[of.Component].Type
		}
		form.add(rowSpec{limits: limitsOf(typ, api.FieldShape{Name: name, Shape: known.Shape}), link: m.linkRow(state, of), key: key, name: name, kind: kind, options: m.optionsFor(known.Shape, v), table: known.Shape.RefersTo, file: known.Shape.File, value: v, change: func(v api.Value) error {
			return m.edit(edit(v))
		}, changeItem: func(v api.Value, item int) error {
			made := edit(v)
			if set, ok := made.(scene.SetField); ok && set.Field == name { // or else it is not that vector
				set.Item = item
				made = set
			}
			return m.edit(made)
		}})
	}
	// known has the shapes of the fields, as far as there are any.
	add := func(component int, known []api.FieldShape, name string, v api.Value) {
		kind, shape := kindOf(v), api.FieldShape{}
		if at := slices.IndexFunc(known, func(f api.FieldShape) bool { return f.Name == name }); at >= 0 {
			shape = known[at]
			kind = kindOfShape(shape.Shape)
		}
		show(fmt.Sprintf("%s/%d/%s", state.ID, component, name), scene.OwnField{Component: component, Field: name}, kind, v, shape, func(v api.Value) scene.Edit {
			set := scene.SetField{Entity: state.ID, Component: component, Field: name, Value: v}
			if component != scene.TransformIndex && state.Components[component].Type == "Sprite" {
				return m.spriteEdit(state.Components[component].Fields, set)
			}
			return set
		})
	}
	header := func(component int, label, script string) {
		form.header(row{label: label, script: script, entity: state.ID, component: component, key: fmt.Sprintf("%s/%d", state.ID, component)})
	}

	show(state.ID+"/name", scene.OwnField{Component: scene.TransformIndex, Field: scene.NameField}, stringRow, api.Value{Kind: api.KindString, String: m.name}, api.FieldShape{}, func(v api.Value) scene.Edit {
		return scene.Rename{Entity: state.ID, Name: v.String}
	})
	form.rows = append(form.rows, m.templateRows(state.ID)...)
	header(scene.TransformIndex, "Transform", "")
	in3D := slices.ContainsFunc(state.Components, func(c protocol.ComponentState) bool { return c.Type == "Transform3D" })
	for _, f := range transformFields(state.Transform) {
		if in3D && slices.Contains([]string{"Position", "Rotation", "Scale"}, f.Name) {
			continue // its Transform3D has those that count
		}
		add(scene.TransformIndex, scene.TransformShapes(), f.Name, f.Value)
	}
	for i, c := range state.Components {
		label := c.Type
		if c.Script != "" {
			label += ": " + c.Script
		}
		header(i, label, c.Script)
		if c.Type == "Tilemap" {
			tiles, key := tilemapOf(c), fmt.Sprintf("%s/%d", state.ID, i)
			for _, f := range c.Fields {
				switch {
				case f.Name == "Rows":
					show(key+"/Rows", scene.OwnField{Component: i, Field: "Size"}, vectorRow, sizeOf(tiles), api.FieldShape{}, m.resize(state.ID, i))
				default:
					add(i, scene.ComponentShapes(c.Type), f.Name, f.Value)
				}
			}
			if m.brush != nil && m.brush.component == i && m.brush.tile > 0 && tiles.Sheet != "" {
				form.add(m.groupsRow(key, tiles.Sheet, m.brush.tile))
			}
			if !form.folded && !m.readOnly && m.link == nil {
				form.rows = append(form.rows, row{kind: paletteRow, key: key + "/palette", entity: state.ID, component: i})
			}
			continue
		}
		known := scene.ComponentShapes(c.Type)
		if c.Script != "" {
			known = m.scriptFields(c.Script)
		}
		if c.Type == "Sprite" {
			known = m.spriteShapes(c.Fields)
		}
		on := toolTarget{at: session.ToolPlace{Place: session.Place{Entity: state.ID}, Component: i}, place: fmt.Sprintf("%s/%d", state.ID, i), known: known, fields: c.Fields, set: func(field string, v api.Value) error {
			return m.edit(scene.SetField{Entity: state.ID, Component: i, Field: field, Value: v})
		}, now: func() []api.Field {
			if m.state == nil || m.state.ID != state.ID || i >= len(m.state.Components) {
				return nil
			}
			return m.state.Components[i].Fields
		}}
		form.addTools(m.toolsOfScript(c.Script), on)
		for _, f := range c.Fields {
			add(i, known, f.Name, f.Value)
			if at := slices.IndexFunc(known, func(k api.FieldShape) bool { return k.Name == f.Name }); at >= 0 {
				form.addTools(known[at].Shape.Tools, on.ofField(f.Name))
			}
		}
	}
	if m.readOnly || m.link != nil {
		return form.rows
	}
	return append(form.rows, row{kind: addRow, label: "Add component", key: state.ID + "/add"})
}

// scriptFields describes the fields of a script, if its name is not empty and the
// game has it. Call it with mu held.
func (m *model) scriptFields(name string) []api.FieldShape {
	if at := slices.IndexFunc(m.types.Scripts, func(t api.ScriptType) bool { return t.Name == name }); at >= 0 {
		return m.types.Scripts[at].Fields
	}
	return nil
}

func (m *model) field(key string) *field {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.fields[key]
}

// removeComponent takes the component under a header off the selected entity.
func (m *model) removeComponent(header row) {
	_ = m.edit(scene.RemoveComponent{Entity: header.entity, Index: header.component}) // edit shows the error
}

// edit makes an edit, or says why it could not be made.
func (m *model) edit(edit scene.Edit) error {
	if m.trying {
		m.session().Preview(edit)
		return nil
	}
	err := m.session().Edit(edit)
	m.report(err)
	return err
}

// report shows an error, or clears the last one.
func (m *model) report(err error) {
	if err != nil {
		m.mistake.Set(err.Error())
		return
	}
	m.mistake.Set("")
}

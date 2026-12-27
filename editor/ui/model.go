package ui

import (
	"fmt"
	"image"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// controls is what the window does to a session.
type controls interface {
	Run()
	Stop()
	Select(id string)
	SetPlaying(playing bool)
	ShowPictures(space image.Point, pan api.Vec2)
	Pick(at api.Vec2, picked func(*protocol.Placement))
	Preview(edit scene.Edit)
	Edit(edit scene.Edit) error
	Add(parent string) (id string, err error)
	Duplicate(entity string) (id string, err error)
	Move(entity, parent, before string) error
	Undo() (at session.Place, ok bool)
	Redo() (at session.Place, ok bool)
	Save(replace bool) error
	Revert() error
	OpenScene(name string) error
	NewScene(name string) error
	NewTemplate(name string) error
}

// model is what the window shows. The session updates it through show, and the
// widgets follow its properties.
type model struct {
	current atomic.Pointer[controls] // see session

	// What the window needs from the rest of the program.
	open           func(dir string) (controls, error)
	recentProjects func() []string
	pickFolder     func() (string, error) // empty if the user has cancelled
	emptyLog       func()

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
	brushText  *fluidui.Property[string]
	hasEntity  *fluidui.Property[bool] // one is selected that can be edited
	title      *fluidui.Property[string]
	scripts    *fluidui.Property[[]string]
	choices    fluidui.Ref[[]fluidui.SelectOption] // of components to add

	unsaved      *fluidui.Property[bool] // something is
	sceneUnsaved *fluidui.Property[bool]

	// The dialogs that are open.
	leaving  *fluidui.Property[bool] // about unsaved edits; next has what comes after
	conflict *fluidui.Property[bool]
	naming   *fluidui.Property[bool]

	noProject    *fluidui.Property[bool]
	hasProject   fluidui.Ref[bool]
	recent       *fluidui.Property[[]string] // directories
	sceneFile    *fluidui.Property[string]
	scenes       *fluidui.Property[[]string]
	sceneChoices fluidui.Ref[[]fluidui.SelectOption]
	templates    *fluidui.Property[[]string]
	newTemplate  *fluidui.Property[bool] // the new one is a template, not a scene
	newTitle     fluidui.Ref[string]
	sceneName    *fluidui.Property[string] // the new one's
	nameProblem  *fluidui.Property[string]

	logged       *fluidui.Property[[]session.LogLine]
	shownLog     fluidui.Ref[[]session.LogLine]
	logTitle     fluidui.Ref[string]
	logOpen      *fluidui.Property[bool]
	onlyProblems *fluidui.Property[bool]

	panel *scenePanel
	tree  *entityTree

	// The text field with the focus, for the UI thread only.
	active      *field
	activeInput int
	tabbed      bool // the last key was Tab
	passKeys    bool // shortcuts are for the text field now

	mu       sync.Mutex            // guards the fields below
	next     func()                // what to do when unsaved edits are saved or given up
	state    *protocol.EntityState // what the rows show
	name     string                // of that entity
	readOnly bool                  // it is not in the scene being edited
	brush    *brush                // nil if the user does not paint
	dir      string                // of the project
	folded   map[string]bool       // by the label of the header, for all entities
	fields   map[string]*field     // by row key; kept, because old rows may still show
}

func newModel() *model {
	m := &model{
		status:       fluidui.NewProperty(""),
		mistake:      fluidui.NewProperty(""),
		trouble:      fluidui.NewProperty(""),
		running:      fluidui.NewProperty(false),
		stopped:      fluidui.NewProperty(false),
		playing:      fluidui.NewProperty(false),
		entities:     fluidui.NewProperty([]session.Entity(nil)),
		selected:     fluidui.NewProperty(""),
		rows:         fluidui.NewProperty([]row(nil)),
		hasScene:     fluidui.NewProperty(false),
		hasEntity:    fluidui.NewProperty(false),
		brushText:    fluidui.NewProperty(""),
		unsaved:      fluidui.NewProperty(false),
		sceneUnsaved: fluidui.NewProperty(false),
		title:        fluidui.NewProperty("Gomeng"),
		scripts:      fluidui.NewProperty([]string(nil)),
		leaving:      fluidui.NewProperty(false),
		conflict:     fluidui.NewProperty(false),
		naming:       fluidui.NewProperty(false),
		noProject:    fluidui.NewProperty(true),
		recent:       fluidui.NewProperty([]string(nil)),
		sceneFile:    fluidui.NewProperty(""),
		scenes:       fluidui.NewProperty([]string(nil)),
		templates:    fluidui.NewProperty([]string(nil)),
		newTemplate:  fluidui.NewProperty(false),
		sceneName:    fluidui.NewProperty(""),
		nameProblem:  fluidui.NewProperty(""),
		logged:       fluidui.NewProperty([]session.LogLine(nil)),
		logOpen:      fluidui.NewProperty(false),
		onlyProblems: fluidui.NewProperty(false),
		folded:       map[string]bool{},
		fields:       map[string]*field{},
	}
	m.panel = newScenePanel(m)
	m.tree = &entityTree{model: m, unfolded: map[string]bool{}}
	m.problem = fluidui.Computed2(m.mistake, m.trouble, func(mistake, trouble string) string {
		return strings.TrimSpace(mistake + "\n" + trouble)
	})
	m.hasProblem = fluidui.Computed(m.problem, func(p string) bool { return p != "" })
	m.canPlay = fluidui.Computed(m.playing, func(playing bool) bool { return !playing })
	var none controls = noProject{}
	m.current.Store(&none)
	m.selected.Watch(func(id string) { m.session().Select(id) })
	m.hasProject = fluidui.Computed(m.noProject, func(none bool) bool { return !none })
	m.sceneChoices = fluidui.Computed2(m.scenes, m.templates, sceneChoices)
	m.newTitle = fluidui.Computed(m.newTemplate, func(template bool) string {
		if template {
			return "New template"
		}
		return "New scene"
	})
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
	m.rows.Set(m.showEntity())
}

// enterField notes that input i of a field got the focus.
func (m *model) enterField(f *field, i int) {
	m.active, m.activeInput = f, i
	f.begin(i)
}

// leaveField is called when the active text field lost the focus.
func (m *model) leaveField() {
	if m.active != nil {
		m.active.end(m.activeInput)
		m.active = nil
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
	m.scenes.Set(v.Scenes)
	m.templates.Set(v.Templates)
	m.hasScene.Set(v.SceneFile != "")
	m.unsaved.Set(v.Unsaved)
	m.sceneUnsaved.Set(v.SceneUnsaved)
	m.title.Set(titleOf(v))
	m.scripts.Set(v.Scripts)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state, m.name, m.readOnly, m.dir = v.Selected, "", false, v.Dir
	for _, e := range v.Entities {
		if v.Selected != nil && e.ID == v.Selected.ID {
			m.name, m.readOnly = e.Name, e.Running
		}
	}
	m.hasEntity.Set(v.Selected != nil && !m.readOnly)
	m.rows.Set(m.showEntity())
}

func titleOf(v session.View) string {
	title := v.Project + " – Gomeng"
	switch {
	case v.SceneFile == "":
		return title
	case v.Unsaved:
		return v.SceneFile + " (unsaved) – " + title
	}
	return v.SceneFile + " – " + title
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
		status += " in " + v.Elsewhere + ". Stop goes back to " + v.SceneFile
	}
	return status
}

// showEntity updates the fields of the entity and returns its rows. Call it
// with mu held.
func (m *model) showEntity() []row {
	m.keepBrush()
	state := m.state
	if state == nil {
		return nil
	}
	var rows []row
	folded := false // the part that is being added
	show := func(key, name string, kind rowKind, v api.Value, change func(api.Value) scene.Edit) {
		r := row{kind: kind, label: name}
		if m.readOnly {
			r.kind = readOnlyRow
		}
		// With the kind in the key, a field that changes type gets a new row.
		r.key = fmt.Sprintf("%s/%d", key, r.kind)
		f := m.fields[r.key]
		if f == nil {
			f = newField(m, name, r.kind, change)
			m.fields[r.key] = f
		}
		f.show(v)
		if !folded {
			rows = append(rows, r)
		}
	}
	add := func(component int, name string, v api.Value) {
		kind := kindOf(v)
		if component == scene.TransformIndex && name == "Groups" {
			kind = wordsRow // an empty list does not say what goes in it
		}
		show(fmt.Sprintf("%s/%d/%s", state.ID, component, name), name, kind, v, func(v api.Value) scene.Edit {
			return scene.SetField{Entity: state.ID, Component: component, Field: name, Value: v}
		})
	}
	header := func(component int, label string) {
		folded = m.folded[label]
		rows = append(rows, row{kind: headerRow, label: label, folded: folded, readOnly: m.readOnly, entity: state.ID, component: component, key: fmt.Sprintf("%s/%d", state.ID, component)})
	}

	show(state.ID+"/name", "Name", stringRow, api.Value{Kind: api.KindString, String: m.name}, func(v api.Value) scene.Edit {
		return scene.Rename{Entity: state.ID, Name: v.String}
	})
	header(scene.TransformIndex, "Transform")
	for _, f := range transformFields(state.Transform) {
		add(scene.TransformIndex, f.Name, f.Value)
	}
	for i, c := range state.Components {
		label := c.Type
		if c.Script != "" {
			label += ": " + c.Script
		}
		header(i, label)
		if c.Type == "Tilemap" {
			tiles, key := tilemapOf(c), fmt.Sprintf("%s/%d", state.ID, i)
			for _, f := range c.Fields {
				switch {
				case f.Name == "Rows":
					show(key+"/Rows", "Size", kindOf(sizeOf(tiles)), sizeOf(tiles), resize(state.ID, i))
				case f.Name == "Groups" && m.brush != nil && m.brush.component == i:
					b := *m.brush
					groups := api.Value{Kind: api.KindString, String: groupsOf(tiles, b.tile)}
					show(fmt.Sprintf("%s/Groups/%d", key, b.tile), "Groups", stringRow, groups, m.regroupEdit(b))
				default:
					add(i, f.Name, f.Value)
				}
			}
			if !folded && !m.readOnly {
				rows = append(rows, row{kind: paletteRow, key: key + "/palette", entity: state.ID, component: i})
			}
			continue
		}
		for _, f := range c.Fields {
			add(i, f.Name, f.Value)
		}
	}
	if m.readOnly {
		return rows
	}
	return append(rows, row{kind: addRow, label: "Add component", key: state.ID + "/add"})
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

package ui

import (
	"fmt"
	"strings"
	"sync"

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
	Edit(edit scene.Edit) error
}

// model is what the window shows. The session updates it through show, and the
// widgets follow its properties.
type model struct {
	session controls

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

	// The text field with the focus, for the UI thread only.
	active      *field
	activeInput int
	tabbed      bool // the last key was Tab

	mu     sync.Mutex
	state  *protocol.EntityState // what the rows show
	folded map[string]bool       // by the label of the header, for all entities
	fields map[string]*field     // by row key; kept, because old rows may still show
}

func newModel() *model {
	m := &model{
		status:   fluidui.NewProperty(""),
		mistake:  fluidui.NewProperty(""),
		trouble:  fluidui.NewProperty(""),
		running:  fluidui.NewProperty(false),
		stopped:  fluidui.NewProperty(false),
		playing:  fluidui.NewProperty(false),
		entities: fluidui.NewProperty([]session.Entity(nil)),
		selected: fluidui.NewProperty(""),
		rows:     fluidui.NewProperty([]row(nil)),
		folded:   map[string]bool{},
		fields:   map[string]*field{},
	}
	m.problem = fluidui.Computed2(m.mistake, m.trouble, func(mistake, trouble string) string {
		return strings.TrimSpace(mistake + "\n" + trouble)
	})
	m.hasProblem = fluidui.Computed(m.problem, func(p string) bool { return p != "" })
	m.canPlay = fluidui.Computed(m.playing, func(playing bool) bool { return !playing })
	return m
}

// connect gives the window's actions somewhere to go.
func (m *model) connect(c controls) {
	m.session = c
	m.selected.Watch(c.Select)
}

func (m *model) run() { m.session.Run() }

func (m *model) stop() { m.session.Stop() }

func (m *model) play() { m.session.SetPlaying(true) }

func (m *model) pause() { m.session.SetPlaying(false) }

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
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state = v.Selected
	m.rows.Set(m.showEntity())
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
	case v.Playing:
		return "Playing"
	}
	return "Paused"
}

// showEntity updates the fields of the entity and returns its rows. Call it
// with mu held.
func (m *model) showEntity() []row {
	state := m.state
	if state == nil {
		return nil
	}
	var rows []row
	folded := false // the part that is being added
	add := func(component int, name string, v api.Value) {
		r := row{kind: kindOf(v), label: name}
		// With the kind in the key, a field that changes type gets a new row.
		r.key = fmt.Sprintf("%s/%d/%s/%d", state.ID, component, name, r.kind)
		f := m.fields[r.key]
		if f == nil {
			f = newField(m, scene.SetField{Entity: state.ID, Component: component, Field: name}, r.kind)
			m.fields[r.key] = f
		}
		f.show(v)
		if !folded {
			rows = append(rows, r)
		}
	}
	header := func(component int, label string) {
		folded = m.folded[label]
		rows = append(rows, row{kind: headerRow, label: label, folded: folded, key: fmt.Sprintf("%s/%d", state.ID, component)})
	}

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
		for _, f := range c.Fields {
			add(i, f.Name, f.Value)
		}
	}
	return rows
}

func (m *model) field(key string) *field {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.fields[key]
}

// edit makes an edit, or says why it could not be made.
func (m *model) edit(edit scene.Edit) error {
	err := m.session.Edit(edit)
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

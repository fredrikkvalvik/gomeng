package ui

import (
	"fmt"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// controls is what the window does to a session.
type controls interface {
	Select(id string)
	SetPlaying(playing bool)
	Edit(edit scene.Edit) error
}

// model is what the window shows. The session updates it through show, and the
// widgets follow its properties.
type model struct {
	session controls

	status     *fluidui.Property[string]
	problem    *fluidui.Property[string]
	hasProblem fluidui.Ref[bool]
	running    *fluidui.Property[bool]
	playing    *fluidui.Property[bool]
	playLabel  fluidui.Ref[string]
	entities   *fluidui.Property[[]session.Entity]
	selected   *fluidui.Property[string]
	rows       *fluidui.Property[[]row]

	mu     sync.Mutex
	fields map[string]*field // by row key; kept, because the list may still show old rows
}

func newModel() *model {
	m := &model{
		status:   fluidui.NewProperty(""),
		problem:  fluidui.NewProperty(""),
		running:  fluidui.NewProperty(false),
		playing:  fluidui.NewProperty(false),
		entities: fluidui.NewProperty([]session.Entity(nil)),
		selected: fluidui.NewProperty(""),
		rows:     fluidui.NewProperty([]row(nil)),
		fields:   map[string]*field{},
	}
	m.hasProblem = fluidui.Computed(m.problem, func(p string) bool { return p != "" })
	m.playLabel = fluidui.Computed(m.playing, func(playing bool) string {
		if playing {
			return "Pause"
		}
		return "Play"
	})
	return m
}

// connect gives the window's actions somewhere to go.
func (m *model) connect(c controls) {
	m.session = c
	m.selected.Watch(c.Select)
}

func (m *model) togglePlaying() { m.session.SetPlaying(!m.playing.Get()) }

// show takes over a new view of the session.
func (m *model) show(v session.View) {
	m.status.Set(statusOf(v))
	if v.Problem != "" {
		m.problem.Set(v.Problem)
	}
	m.running.Set(v.Phase == session.Running)
	m.playing.Set(v.Playing)
	m.entities.Set(v.Entities)
	m.rows.Set(m.showEntity(v.Selected))
}

func statusOf(v session.View) string {
	switch {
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

// showEntity updates the fields of an entity and returns its rows.
func (m *model) showEntity(state *protocol.EntityState) []row {
	if state == nil {
		return nil
	}
	var rows []row
	add := func(component int, name string, v api.Value) {
		r := row{kind: kindOf(v), label: name}
		// With the kind in the key, a field that changes type gets a new row.
		r.key = fmt.Sprintf("%s/%d/%s/%d", state.ID, component, name, r.kind)
		m.mu.Lock()
		f := m.fields[r.key]
		if f == nil {
			f = newField(m, scene.Edit{Entity: state.ID, Component: component, Field: name}, r.kind)
			m.fields[r.key] = f
		}
		m.mu.Unlock()
		f.show(v)
		rows = append(rows, r)
	}
	header := func(component int, label string) {
		rows = append(rows, row{kind: headerRow, label: label, key: fmt.Sprintf("%s/%d", state.ID, component)})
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
		m.problem.Set(err.Error())
		return
	}
	m.problem.Set("")
}

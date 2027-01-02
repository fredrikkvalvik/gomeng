package script

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Host owns the live script instances. The engine refers to them by ID, so a
// script value never has to cross between interpreted and compiled code.
// Every method turns a panic in a script into an error.
type Host struct {
	systems []Loader
	data    *api.GameData
	read    map[api.DataID]readEntry // all that is in data

	live  map[int]*instance
	given map[EntityRef]Script // by a preview, for entities that are not made yet

	byEntity  map[api.EntityID][]int      // the scripts on each entity
	listeners map[reflect.Type][]listener // the handlers of each message
	waiting   []letter                    // sent, for the next round
	round     []delivery                  // being delivered
	receiving int                         // the script that got a message last
	warnings  []string
	warned    map[reflect.Type]bool
	overlay   bool // one is being drawn, so nothing can change
}

// instance is one live script.
type instance struct {
	script   Script
	ctx      Context
	handlers []Handler
	stopped  bool     // it failed, so it gets no messages
	preview  *inScene // only this runs, if it is not nil

	timers     []*timer
	animations []*animation
}

// NewHost returns a host for all registered scripts, and for the systems that the game
// loads. They run in this order, after the scripts.
func NewHost(systems ...Loader) *Host {
	return &Host{
		systems:   systems,
		data:      &api.GameData{},
		live:      map[int]*instance{},
		given:     map[EntityRef]Script{},
		byEntity:  map[api.EntityID][]int{},
		listeners: map[reflect.Type][]listener{},
		warned:    map[reflect.Type]bool{},
	}
}

// Systems returns what makes the systems of the game. The engine runs them.
func (h *Host) Systems() ([]Loader, error) { return h.systems, nil }

// Names lists the registered scripts, sorted.
func (h *Host) Names() ([]api.ScriptName, error) {
	names := []api.ScriptName{}
	for name := range registry {
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

// Create makes a new instance of the named script under the given ID, for the
// entity behind ctx. It replaces the script that had the ID, if any.
func (h *Host) Create(id int, name api.ScriptName, ctx api.Context) (err error) {
	defer catch(&err)
	create, ok := registry[name]
	if name == api.PreviewScript {
		create, ok = func() Script { return &preview{} }, true
	}
	if given, there := h.given[ctx.Ref()]; there {
		create, ok = func() Script { return given }, true
		delete(h.given, ctx.Ref())
	}
	if !ok {
		return fmt.Errorf("no script is named %q", name)
	}
	in := &instance{script: create()}
	in.ctx = scriptContext{ctx, h, in}
	if r, ok := in.script.(Receiver); ok {
		in.handlers = r.Handlers()
	}
	if err := h.Remove(id); err != nil {
		return err
	}
	h.live[id] = in
	h.listen(id, in)
	return nil
}

// Remove forgets a script.
func (h *Host) Remove(id int) error {
	if in, ok := h.live[id]; ok {
		h.unlisten(id, in)
		delete(h.live, id)
	}
	return nil
}

// Stop keeps messages from a script that has failed, until it is made again.
func (h *Host) Stop(id int) error {
	if in, ok := h.live[id]; ok {
		in.stopped = true
	}
	return nil
}

// Start calls the script's Start method, if it has one.
func (h *Host) Start(id int) (err error) {
	defer catch(&err)
	in, err := h.get(id)
	if err != nil {
		return err
	}
	if in.preview != nil {
		in.preview.update(in.ctx)
		return nil
	}
	if st, ok := in.script.(Starter); ok {
		st.Start(in.ctx)
	}
	return nil
}

// Update calls the script's Update method, if it has one, and advances its animations and
// timers by dt seconds.
func (h *Host) Update(id int, dt float64) (err error) {
	defer catch(&err)
	in, err := h.get(id)
	if err != nil {
		return err
	}
	if in.preview != nil {
		in.preview.update(in.ctx)
		return nil
	}
	if u, ok := in.script.(Updater); ok {
		u.Update(in.ctx, dt)
	}
	h.advance(id, in, dt)
	return nil
}

// Fields reads the exported fields of a script.
func (h *Host) Fields(id int) (fields []api.Field, err error) {
	defer catch(&err)
	in, err := h.get(id)
	if err != nil {
		return nil, err
	}
	return value.Fields(in.script)
}

// SetField sets one exported field of a script.
func (h *Host) SetField(id int, name api.FieldName, v api.Value) (err error) {
	defer catch(&err)
	in, err := h.get(id)
	if err != nil {
		return err
	}
	if in.preview != nil {
		in.preview.changed = true
	}
	return value.SetField(in.script, name, v)
}

// Save captures a script so Restore can bring it back.
func (h *Host) Save(id int) (snap api.Snapshot, err error) {
	defer catch(&err)
	in, err := h.get(id)
	if err != nil {
		return snap, err
	}
	snap.Script = nameOf(in.script)
	if snap.Fields, err = h.Fields(id); err != nil {
		return snap, err
	}
	if st, ok := in.script.(Stateful); ok {
		if snap.State, err = st.SaveState(); err != nil {
			return snap, err
		}
	}
	snap.Timers, err = in.saveTimers()
	return snap, err
}

// Restore creates a script from a snapshot. Fields that are gone, or
// whose old value no longer fits, keep their default and give a warning.
func (h *Host) Restore(id int, snap api.Snapshot, ctx api.Context) (warnings []string, err error) {
	defer catch(&err)
	if err := h.Create(id, snap.Script, ctx); err != nil {
		return nil, err
	}
	for _, f := range snap.Fields {
		if err := h.SetField(id, f.Name, f.Value); err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", snap.Script, err))
		}
	}
	if st, ok := h.live[id].script.(Stateful); ok && snap.State != nil {
		if err := st.LoadState(snap.State); err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: could not load state: %v", snap.Script, err))
		}
	}
	for _, w := range h.live[id].restoreTimers(snap.Timers) {
		warnings = append(warnings, fmt.Sprintf("%s: %s", snap.Script, w))
	}
	return warnings, nil
}

func (h *Host) get(id int) (*instance, error) {
	in, ok := h.live[id]
	if !ok {
		return nil, fmt.Errorf("no script with ID %d", id)
	}
	return in, nil
}

func catch(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("script panic: %v", r)
	}
}

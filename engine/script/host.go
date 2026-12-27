package script

import (
	"fmt"
	"sort"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Host owns the live script instances. The engine refers to them by ID, so a
// script value never has to cross between interpreted and compiled code.
// Every method turns a panic in a script into an error.
type Host struct {
	live map[int]Script
}

// NewHost returns a host for all registered scripts.
func NewHost() *Host { return &Host{live: map[int]Script{}} }

// Names lists the registered scripts, sorted.
func (h *Host) Names() ([]string, error) {
	names := []string{}
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

// Create makes a new instance of the named script under the given ID.
func (h *Host) Create(id int, name string) (err error) {
	defer catch(&err)
	create, ok := registry[name]
	if !ok {
		return fmt.Errorf("no script is named %q", name)
	}
	h.live[id] = create()
	return nil
}

// Remove forgets a script.
func (h *Host) Remove(id int) error {
	delete(h.live, id)
	return nil
}

// Start calls the script's Start method, if it has one.
func (h *Host) Start(id int, ctx api.Context) (err error) {
	defer catch(&err)
	s, err := h.get(id)
	if err != nil {
		return err
	}
	if st, ok := s.(Starter); ok {
		st.Start(ctx)
	}
	return nil
}

// Update advances the script by dt seconds.
func (h *Host) Update(id int, ctx api.Context, dt float64) (err error) {
	defer catch(&err)
	s, err := h.get(id)
	if err != nil {
		return err
	}
	s.Update(ctx, dt)
	return nil
}

// Fields reads the exported fields of a script.
func (h *Host) Fields(id int) (fields []api.Field, err error) {
	defer catch(&err)
	s, err := h.get(id)
	if err != nil {
		return nil, err
	}
	return value.Fields(s)
}

// SetField sets one exported field of a script.
func (h *Host) SetField(id int, name string, v api.Value) (err error) {
	defer catch(&err)
	s, err := h.get(id)
	if err != nil {
		return err
	}
	return value.SetField(s, name, v)
}

// Save captures a script so Restore can bring it back.
func (h *Host) Save(id int) (snap api.Snapshot, err error) {
	defer catch(&err)
	s, err := h.get(id)
	if err != nil {
		return snap, err
	}
	snap.Script = s.ScriptName()
	if snap.Fields, err = h.Fields(id); err != nil {
		return snap, err
	}
	if st, ok := s.(Stateful); ok {
		snap.State, err = st.SaveState()
	}
	return snap, err
}

// Restore creates a script from a snapshot. Fields that are gone, or
// whose old value no longer fits, keep their default and give a warning.
func (h *Host) Restore(id int, snap api.Snapshot) (warnings []string, err error) {
	defer catch(&err)
	if err := h.Create(id, snap.Script); err != nil {
		return nil, err
	}
	for _, f := range snap.Fields {
		if err := h.SetField(id, f.Name, f.Value); err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", snap.Script, err))
		}
	}
	if st, ok := h.live[id].(Stateful); ok && snap.State != nil {
		if err := st.LoadState(snap.State); err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: could not load state: %v", snap.Script, err))
		}
	}
	return warnings, nil
}

func (h *Host) get(id int) (Script, error) {
	s, ok := h.live[id]
	if !ok {
		return nil, fmt.Errorf("no script with ID %d", id)
	}
	return s, nil
}

func catch(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("script panic: %v", r)
	}
}

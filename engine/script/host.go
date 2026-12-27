package script

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"

	"github.com/fredrikkvalvik/gomeng/engine/api"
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
	v, err := h.structOf(id)
	if err != nil {
		return nil, err
	}
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if !f.IsExported() {
			continue
		}
		data, err := json.Marshal(v.Field(i).Interface())
		if err != nil {
			return nil, fmt.Errorf("field %s: %w", f.Name, err)
		}
		fields = append(fields, api.Field{Name: f.Name, Type: f.Type.String(), JSON: string(data)})
	}
	return fields, nil
}

// SetField sets one exported field from its JSON value.
func (h *Host) SetField(id int, name, value string) (err error) {
	defer catch(&err)
	v, err := h.structOf(id)
	if err != nil {
		return err
	}
	f, ok := v.Type().FieldByName(name)
	if !ok || !f.IsExported() {
		return fmt.Errorf("no exported field %s", name)
	}
	// Decode into a fresh value, so bad input leaves the field untouched.
	fresh := reflect.New(f.Type)
	if err := json.Unmarshal([]byte(value), fresh.Interface()); err != nil {
		return fmt.Errorf("field %s: %w", name, err)
	}
	v.FieldByName(name).Set(fresh.Elem())
	return nil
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

// Restore creates a script from a snapshot. Fields that are gone or changed
// type keep their default and are reported as warnings.
func (h *Host) Restore(id int, snap api.Snapshot) (warnings []string, err error) {
	defer catch(&err)
	if err := h.Create(id, snap.Script); err != nil {
		return nil, err
	}
	now, err := h.Fields(id)
	if err != nil {
		return nil, err
	}
	types := map[string]string{}
	for _, f := range now {
		types[f.Name] = f.Type
	}
	for _, f := range snap.Fields {
		if types[f.Name] != f.Type {
			warnings = append(warnings, fmt.Sprintf("%s: dropped field %s (%s)", snap.Script, f.Name, f.Type))
			continue
		}
		if err := h.SetField(id, f.Name, f.JSON); err != nil {
			return warnings, err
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

func (h *Host) structOf(id int) (reflect.Value, error) {
	s, err := h.get(id)
	if err != nil {
		return reflect.Value{}, err
	}
	v := reflect.ValueOf(s)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("script %s is not a pointer to a struct", s.ScriptName())
	}
	return v.Elem(), nil
}

func catch(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("script panic: %v", r)
	}
}

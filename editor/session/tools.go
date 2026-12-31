package session

import (
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// ToolPlace is the value that a tool of the game is used on: an entry of data or a script,
// or a field of one of them.
type ToolPlace struct {
	Place            // with a Table and a Key, or with an Entity of the scene that is shown
	Component int    // the script of the Entity
	Field     string // empty for all of it
}

// UseTool lets a tool of the game act on a value, and calls answered later with what the
// tool looks like, or with a problem. If the user did something, all that the tool has changed
// is one step for undo. With try, it is not stored: the answer says what it would be. Every use
// gets one answer, also when the game ends before.
func (w *Workbench) UseTool(at ToolPlace, call api.ToolCall, try bool, answered func(answer api.ToolAnswer, problem string)) {
	s := w.s
	s.mu.Lock()
	defer s.mu.Unlock()
	if !w.isOpen() {
		return
	}
	s.lastTool++
	id := s.lastTool
	if w.toolUsed == nil {
		w.toolUsed = map[int]func(protocol.ToolUsed){}
	}
	w.toolUsed[id] = func(m protocol.ToolUsed) {
		if m.Problem == "" {
			do := w.takeOverTool
			if try {
				do = w.mayTryTool
			}
			if err := do(at, call.Fields, m.Answer); err != nil {
				m.Problem = err.Error()
			}
		}
		answered(m.Answer, m.Problem)
	}
	if s.game == nil {
		s.giveUpTool()
		return
	}
	if at.Entity != "" && s.scene != nil {
		call.Children = childrenOf(s.scene.Scene, at.Entity)
	}
	s.send(protocol.UseTool{ID: id, Call: call})
}

// giveUpTool answers for a game that is gone. Call it with mu held.
func (s *Session) giveUpTool() {
	for _, w := range s.all() {
		for _, used := range w.toolUsed {
			go used(protocol.ToolUsed{Problem: "The game has stopped."})
		}
		w.toolUsed = nil
	}
	if touched := s.touched; touched != nil {
		s.touched = nil
		go touched(nil)
	}
}

// childrenOf returns what is right under an entity.
func childrenOf(in *scene.Scene, entity string) (all []api.ToolChild) {
	for _, e := range in.Entities() {
		if e.Parent() == nil || e.Parent().ID() != entity {
			continue
		}
		child := api.ToolChild{ID: e.ID(), Name: e.Name, Place: api.Vec3{X: e.Transform.Position.X, Y: e.Transform.Position.Y}}
		if t := scene.ComponentsOf[scene.Transform3D](e); len(t) > 0 {
			child.Place = t[0].Position
		}
		if p := e.Placed(); p != nil {
			child.Template = api.RefTo[api.TemplateRef](p.Template)
		}
		all = append(all, child)
	}
	return all
}

// Touch finds the places at some points on the game's screen, as the children of an entity
// count them. It calls touched later. Only the last Touch gets an answer.
func (s *Session) Touch(entity string, at []api.Vec2, touched func(places []api.Vec3)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastTouch++
	s.touched = touched
	if s.game == nil {
		s.giveUpTool()
		return
	}
	s.send(protocol.Touch{ID: s.lastTouch, Entity: entity, At: at})
}

func (s *Session) answerTouch(from *game, m protocol.Touched) {
	s.mu.Lock()
	touched := s.touched
	wanted := s.game == from && m.ID == s.lastTouch && touched != nil
	if wanted {
		s.touched = nil
	}
	s.mu.Unlock()
	if wanted {
		touched(m.Places)
	}
}

func (s *Session) answerTool(from *game, m protocol.ToolUsed) {
	s.mu.Lock()
	var used func(protocol.ToolUsed)
	for _, w := range s.all() {
		if waits := w.toolUsed[m.ID]; s.game == from && waits != nil {
			used = waits
			delete(w.toolUsed, m.ID)
		}
	}
	s.mu.Unlock()
	if used != nil {
		used(m)
	}
}

// mayTryTool says why a workbench cannot change what a tool wants to change, if it cannot.
func (w *Workbench) mayTryTool(at ToolPlace, _ []api.Field, answer api.ToolAnswer) error {
	w.s.mu.Lock()
	defer w.s.mu.Unlock()
	var parts []Part
	if len(answer.Changed) > 0 {
		parts = append(parts, Part{at.Table, at.Key}) // the empty one for a scene
	}
	for _, e := range answer.Data {
		if edits, _ := w.s.storing(e); len(edits) > 0 { // takeOverTool says what is wrong with it
			parts = append(parts, Part{e.Table, e.Key})
		}
	}
	return w.mayChange(parts, !w.isMain())
}

// takeOverTool makes a step of what a tool has done. fields is what the value had before.
func (w *Workbench) takeOverTool(at ToolPlace, fields []api.Field, answer api.ToolAnswer) (err error) {
	changed := answer.Changed
	if at.Field != "" && len(changed) > 0 {
		for _, f := range changed {
			fields = withValue(fields, f)
		}
		changed = []api.Field{{Name: at.Field, Value: api.Value{Kind: api.KindStruct, Fields: fields}}}
	}
	if len(changed)+len(answer.Data)+len(answer.Spawn)+len(answer.Move)+len(answer.Remove) == 0 {
		return nil
	}
	w.s.update(func() {
		var st step
		if st, err = w.s.stepOfTool(at, changed, answer); err == nil && len(st.do) > 0 {
			err = w.do(&st)
		}
	})
	return err
}

// stepOfTool returns the step that changes fields of a value, and does the rest of what a tool
// has done.
// Call it with mu held.
func (s *Session) stepOfTool(at ToolPlace, changed []api.Field, answer api.ToolAnswer) (st step, err error) {
	var edits []data.Edit
	for _, f := range changed {
		if at.Table != "" {
			edits = append(edits, data.SetField{Table: at.Table, Key: at.Key, Field: f.Name, Value: f.Value})
			continue
		}
		if s.scene == nil {
			return st, errNotStarted
		}
		st.do = append(st.do, sceneEdit{s.scene, scene.SetField{Entity: scene.EntityID(at.Entity), Component: at.Component, Field: scene.FieldName(f.Name), Value: f.Value}})
	}
	under, err := s.underTool(at, answer)
	if err != nil {
		return st, err
	}
	for _, edit := range under {
		st.do = append(st.do, sceneEdit{s.scene, edit})
	}
	for _, e := range answer.Data {
		more, err := s.storing(e)
		if err != nil {
			return st, err
		}
		edits = append(edits, more...)
	}
	if len(edits) > 0 {
		ready, err := s.prepared(edits)
		if err != nil {
			return st, err
		}
		st.do = append(st.do, ready...)
	}
	if at.Table != "" {
		st.at = at.Place
	}
	return st, nil
}

// underTool returns the edits to what is under the entity of a tool. Call it with mu held.
func (s *Session) underTool(at ToolPlace, answer api.ToolAnswer) (edits []scene.Edit, err error) {
	if len(answer.Spawn)+len(answer.Move)+len(answer.Remove) == 0 {
		return nil, nil
	}
	if at.Entity == "" || s.scene == nil {
		return nil, errors.New("only the tool of a script can change what is under its entity")
	}
	top := s.scene.Entity(at.Entity)
	child := func(id string) (*scene.Entity, error) {
		if e := s.scene.Entity(id); e != nil && e.Parent() == top {
			return e, nil
		}
		return nil, fmt.Errorf("%q is not right under the entity of the tool", id)
	}
	for _, move := range answer.Move {
		e, err := child(move.ID)
		if err != nil {
			return nil, err
		}
		edits = append(edits, placeAt(e, move.Place))
	}
	added := 0
	for _, c := range answer.Spawn {
		edit, _, err := s.place(New{Template: c.Template, Parent: scene.EntityID(at.Entity), Place: Under{c.Place}})
		if err != nil {
			return nil, err
		}
		add := edit.(scene.AddEntities)
		for i := range add.At {
			add.At[i] += added // those before it are there by then
		}
		added += len(add.Entities)
		edits = append(edits, add)
	}
	for _, id := range answer.Remove {
		if _, err := child(id); err != nil {
			return nil, err
		}
		edits = append(edits, scene.RemoveEntity{Entity: scene.EntityID(id)})
	}
	return edits, nil
}

// placeAt returns the edit that moves an entity, relative to its parent.
func placeAt(e *scene.Entity, to api.Vec3) scene.Edit {
	set := scene.SetField{Entity: scene.EntityID(e.ID()), Component: scene.TransformIndex, Field: scene.PositionField}
	place := any(rounded(api.Vec2{X: to.X, Y: to.Y}))
	for i, c := range e.Components {
		if _, ok := c.Data.(*scene.Transform3D); ok {
			set.Component, place = i, rounded3D(to)
		}
	}
	set.Value, _ = value.Of(place) // a place always converts
	return set
}

// storing returns the edits that make an entry what a tool wants. They leave out what is
// like that already. Call it with mu held.
func (s *Session) storing(e api.ToolEntry) (edits []data.Edit, err error) {
	t, err := s.editable(e.Table)
	if err != nil {
		return nil, err
	}
	before := s.typeOf(t).Fresh
	if at := indexOf(t.Entries, e.Key); at >= 0 {
		for _, f := range t.Entries[at].Fields {
			before = withValue(before, f)
		}
	} else {
		if err := data.CheckKey(e.Key); err != nil {
			return nil, err
		}
		edits = append(edits, data.Add{Table: e.Table, Entry: api.DataEntry{Key: e.Key}, At: len(t.Entries)})
	}
	for _, f := range e.Fields {
		if !slices.ContainsFunc(before, func(b api.Field) bool { return reflect.DeepEqual(b, f) }) {
			edits = append(edits, data.SetField{Table: e.Table, Key: e.Key, Field: f.Name, Value: f.Value})
		}
	}
	return edits, nil
}

// withValue returns fields with another value for one of them.
func withValue(fields []api.Field, f api.Field) []api.Field {
	fields = slices.Clone(fields)
	if at := slices.IndexFunc(fields, func(o api.Field) bool { return o.Name == f.Name }); at >= 0 {
		fields[at] = f
		return fields
	}
	return append(fields, f)
}

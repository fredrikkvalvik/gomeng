package session

import (
	"reflect"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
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
// tool looks like, or with a problem. If a button was clicked, all that the tool has
// changed is one step for undo. Only the last UseTool gets an answer.
func (s *Session) UseTool(at ToolPlace, call api.ToolCall, answered func(controls []api.ToolControl, problem string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastTool++
	s.toolUsed = func(m protocol.ToolUsed) {
		if m.Problem == "" {
			if err := s.takeOverTool(at, call.Fields, m.Answer); err != nil {
				m.Problem = err.Error()
			}
		}
		answered(m.Answer.Controls, m.Problem)
	}
	s.send(protocol.UseTool{ID: s.lastTool, Call: call})
}

func (s *Session) answerTool(from *game, m protocol.ToolUsed) {
	s.mu.Lock()
	used := s.toolUsed
	wanted := s.game == from && m.ID == s.lastTool && used != nil
	if wanted {
		s.toolUsed = nil
	}
	s.mu.Unlock()
	if wanted {
		used(m)
	}
}

// takeOverTool makes a step of what a tool has done. fields is what the value had before.
func (s *Session) takeOverTool(at ToolPlace, fields []api.Field, answer api.ToolAnswer) (err error) {
	changed := answer.Changed
	if at.Field != "" && len(changed) > 0 {
		for _, f := range changed {
			fields = withValue(fields, f)
		}
		changed = []api.Field{{Name: at.Field, Value: api.Value{Kind: api.KindStruct, Fields: fields}}}
	}
	if len(changed)+len(answer.Data) == 0 {
		return nil
	}
	s.update(func() {
		var st step
		if st, err = s.stepOfTool(at, changed, answer.Data); err == nil && len(st.do) > 0 {
			err = s.do(&st)
		}
	})
	return err
}

// stepOfTool returns the step that changes fields of a value and stores entries of data.
// Call it with mu held.
func (s *Session) stepOfTool(at ToolPlace, changed []api.Field, entries []api.ToolEntry) (st step, err error) {
	var edits []data.Edit
	for _, f := range changed {
		if at.Table != "" {
			edits = append(edits, data.SetField{Table: at.Table, Key: at.Key, Field: f.Name, Value: f.Value})
			continue
		}
		if s.scene == nil {
			return st, errNotStarted
		}
		st.do = append(st.do, sceneEdit{s.scene, scene.SetField{Entity: at.Entity, Component: at.Component, Field: f.Name, Value: f.Value}})
	}
	for _, e := range entries {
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

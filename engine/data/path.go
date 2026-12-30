package data

import (
	"slices"
	"strconv"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Spot is a value that can be deep inside of an entry or a script, with what is known about
// it. A path leads from one to another: the name of a field in a struct, and the place in a
// list, from 0.
type Spot struct {
	api.FieldShape           // its shape has no kind if nothing describes it
	Value          api.Value // has no kind if it is missing
	Start          api.Value // what counts then

	all   bool // it is everything that an entry or a script has, and then known describes that
	known []api.FieldShape
}

// SpotOf returns the spot of everything that an entry or a script has.
func SpotOf(known []api.FieldShape, fields, fresh []api.Field) Spot {
	return Spot{
		FieldShape: api.FieldShape{Shape: api.Shape{Kind: api.KindStruct}},
		Value:      api.Value{Kind: api.KindStruct, Fields: fields},
		Start:      api.Value{Kind: api.KindStruct, Fields: fresh},
		all:        true,
		known:      known,
	}
}

// Now returns the value that counts.
func (s Spot) Now() api.Value {
	if s.Value.Kind == 0 {
		return s.Start
	}
	return s.Value
}

// Fields describes what is in a struct or in a block, whose kind the value has.
func (s Spot) Fields(types api.Types) []api.FieldShape {
	switch {
	case s.all:
		return s.known
	case s.Shape.Kind != api.KindStruct:
		return nil
	case s.Shape.Block > 0:
		kind, ok := BlockKind(types, s.Shape, s.Now())
		if !ok {
			return nil
		}
		return types.Structs[kind.Struct].Fields
	}
	return types.Structs[s.Shape.Struct].Fields
}

// At returns what a path leads to, or false if there is no such place.
func (s Spot) At(types api.Types, path ...string) (Spot, bool) {
	for _, step := range path {
		inner, ok := s.step(types, step)
		if !ok {
			return Spot{}, false
		}
		s = inner
	}
	return s, true
}

func (s Spot) step(types api.Types, name string) (Spot, bool) {
	now := s.Now()
	if now.Kind == api.KindList {
		at, err := strconv.Atoi(name)
		if err != nil || at < 0 || at >= len(now.List) {
			return Spot{}, false
		}
		item := Spot{FieldShape: api.FieldShape{Name: s.Name, Optional: s.Optional}, Value: now.List[at]}
		if s.Shape.Item != nil {
			item.Shape = *s.Shape.Item
			item.Start = EmptyOf(item.Shape)
		}
		return item, true
	}
	inner := Spot{FieldShape: api.FieldShape{Name: name}, Value: fieldIn(s.Value.Fields, name), Start: fieldIn(s.Start.Fields, name)}
	if s.Shape.Kind == 0 {
		return inner, inner.Value.Kind != 0
	}
	known := s.Fields(types)
	at := slices.IndexFunc(known, func(f api.FieldShape) bool { return f.Name == name })
	if at < 0 {
		return Spot{}, false
	}
	inner.FieldShape = known[at]
	if s.Shape.Block > 0 {
		kind, _ := BlockKind(types, s.Shape, now) // it has the fields
		inner.Start = fieldIn(kind.Fresh, name)
	}
	if inner.Start.Kind == 0 {
		inner.Start = EmptyOf(inner.Shape)
	}
	return inner, true
}

// With returns the value of the spot with another one where a path leads to. One without a
// kind takes away what is there. If there is no such place, nothing changes.
func (s Spot) With(types api.Types, path []string, to api.Value) api.Value {
	if len(path) == 0 {
		return to
	}
	inner, ok := s.step(types, path[0])
	if !ok && len(path) > 1 {
		return s.Value
	}
	to = inner.With(types, path[1:], to)
	whole := s.Value
	if whole.Kind == 0 && s.Shape.Kind == api.KindStruct && s.Shape.Block == 0 {
		whole.Kind = api.KindStruct // what it does not say stays as it starts
	} else if whole.Kind == 0 {
		whole = s.Start
	}
	if whole.Kind != api.KindList {
		whole.Fields = WithField(whole.Fields, path[0], to)
	} else if ok {
		at, _ := strconv.Atoi(path[0]) // or there would be no such place
		whole.List = slices.Clone(whole.List)
		whole.List[at] = to
	}
	return whole
}

// WithField returns fields with another value for one of them, or without it if the
// value has no kind.
func WithField(fields []api.Field, name string, v api.Value) []api.Field {
	at := slices.IndexFunc(fields, func(f api.Field) bool { return f.Name == name })
	fields = slices.Clone(fields)
	switch {
	case at < 0 && v.Kind == 0:
	case at < 0:
		fields = append(fields, api.Field{Name: name, Value: v})
	case v.Kind == 0:
		fields = slices.Delete(fields, at, at+1)
	default:
		fields[at].Value = v
	}
	return fields
}

// EmptyOf returns what a value of a shape is where a list or a struct says nothing about
// it. For a block that is none.
func EmptyOf(shape api.Shape) api.Value {
	if shape.Block > 0 {
		return api.Value{}
	}
	v := api.Value{Kind: shape.Kind}
	for range shape.Numbers() {
		v.List = append(v.List, api.Value{Kind: api.KindFloat})
	}
	return v
}

func fieldIn(fields []api.Field, name string) api.Value {
	if at := slices.IndexFunc(fields, func(f api.Field) bool { return f.Name == name }); at >= 0 {
		return fields[at].Value
	}
	return api.Value{}
}

// InProblem returns a path as a Problem has it.
func InProblem(s Spot, types api.Types, path []string) (named []string) {
	for _, step := range path {
		if s.Now().Kind == api.KindList {
			at, _ := strconv.Atoi(step)
			step = itemName(at)
		}
		named = append(named, step)
		s, _ = s.At(types, path[len(named)-1])
	}
	return named
}

// IsItem says if the path of a Problem or a Reference ends at an item of a list.
func IsItem(path []string) bool {
	return len(path) > 0 && strings.HasPrefix(path[len(path)-1], ItemPrefix)
}

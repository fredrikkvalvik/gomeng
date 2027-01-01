package data

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestSpots(t *testing.T) {
	whole := func(i int64) api.Value { return api.Value{Kind: api.KindInt, Int: i} }
	list := func(items ...api.Value) api.Value { return api.Value{Kind: api.KindList, List: items} }
	of := func(fields ...api.Field) api.Value { return api.Value{Kind: api.KindStruct, Fields: fields} }
	kind := api.Field{Name: api.BlockKindField, Value: api.Value{Kind: api.KindString, String: "burn"}}
	number := api.Shape{Kind: api.KindInt}
	types := api.Types{
		Structs: []api.StructShape{
			{Fields: []api.FieldShape{{Name: "Damage", Shape: number}, {Name: "Waits", Shape: api.Shape{Kind: api.KindList, Item: &number}}}},
			{Fields: []api.FieldShape{{Name: "Time", Shape: number}}},
		},
		Blocks: []api.BlockShape{{Kinds: []api.BlockKind{{Name: "burn", Struct: 1, Fresh: []api.Field{{Name: "Time", Value: whole(3)}}}}}},
	}
	level := api.Shape{Kind: api.KindStruct}
	block := api.Shape{Kind: api.KindStruct, Block: 1}
	known := []api.FieldShape{
		{Name: "Levels", Shape: api.Shape{Kind: api.KindList, Item: &level}},
		{Name: "First", Shape: level},
		{Name: "Effects", Shape: api.Shape{Kind: api.KindList, Item: &block}},
		{Name: "Effect", Shape: block},
	}
	fresh := []api.Field{
		{Name: "Levels", Value: list(of(api.Field{Name: "Damage", Value: whole(1)}))},
		{Name: "First", Value: of(api.Field{Name: "Damage", Value: whole(7)}, api.Field{Name: "Waits", Value: list(whole(5), whole(6))})},
	}
	s := SpotOf(known, []api.Field{{Name: "Effects", Value: list(of(kind))}}, fresh)

	for _, want := range []struct {
		path         []string
		value, start api.Value
	}{
		{[]string{"Levels", "0", "Damage"}, whole(1), whole(0)},
		{[]string{"Levels", "0", "Waits"}, api.Value{}, list()},
		{[]string{"First", "Damage"}, api.Value{}, whole(7)},
		{[]string{"First", "Waits", "1"}, whole(6), whole(0)},
		{[]string{"Effects", "0", "Time"}, api.Value{}, whole(3)},
	} {
		got, ok := s.At(types, want.path...)
		assert.True(t, ok, want.path)
		assert.Equal(t, want.value, got.Value, want.path)
		assert.Equal(t, want.start, got.Start, want.path)
	}
	for _, path := range [][]string{{"Levels", "1"}, {"Levels", "-1"}, {"Levels", "x"}, {"Gone"}, {"Effect", "Time"}, {"First", "Damage", "Deep"}} {
		_, ok := s.At(types, path...)
		assert.False(t, ok, path)
	}

	changed := func(v api.Value, path ...string) api.Value {
		return fieldIn(s.With(types, path, v).Fields, api.FieldName(path[0]))
	}
	assert.Equal(t, list(of(api.Field{Name: "Damage", Value: whole(1)}, api.Field{Name: "Waits", Value: list(whole(2))})),
		changed(list(whole(2)), "Levels", "0", "Waits"), "what it starts with goes into the file, as the list says all")
	assert.Equal(t, of(api.Field{Name: "Waits", Value: list(whole(5), whole(9))}), changed(whole(9), "First", "Waits", "1"),
		"what a struct does not say stays as it starts")
	assert.Equal(t, list(of(kind, api.Field{Name: "Time", Value: whole(4)})), changed(whole(4), "Effects", "0", "Time"))
	assert.Equal(t, list(of([]api.Field{}...)), changed(api.Value{}, "Levels", "0", "Damage"), "without a kind, it is taken away")
	assert.Equal(t, api.Value{}, changed(whole(1), "Levels", "4", "Damage"), "that item is gone")
	assert.Equal(t, whole(1), fresh[0].Value.List[0].Fields[0].Value, "what it is given stays")

	assert.Equal(t, []string{"Levels", "item 1", "Damage"}, InProblem(s, types, []string{"Levels", "0", "Damage"}))
}

func TestSpotsWithoutAShape(t *testing.T) {
	text := func(s string) api.Value { return api.Value{Kind: api.KindString, String: s} }
	s := Spot{Value: api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: "Name", Value: text("a")}}}}
	name, ok := s.At(api.Types{}, "Name")
	assert.True(t, ok)
	assert.Equal(t, text("a"), name.Value)
	assert.Equal(t, []api.Field{{Name: "Name", Value: text("b")}}, s.With(api.Types{}, []string{"Name"}, text("b")).Fields)
	assert.Equal(t, text("c"), s.With(api.Types{}, nil, text("c")))
}

package data

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestReferences(t *testing.T) {
	text := func(s string) api.Value { return api.Value{Kind: api.KindString, String: s} }
	list := func(items ...api.Value) api.Value { return api.Value{Kind: api.KindList, List: items} }
	drop := func(key string) api.Value {
		return api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: "Item", Value: text(key)}}}
	}
	item := api.Shape{Kind: api.KindString, RefersTo: "items"}
	types := api.Types{Structs: []api.StructShape{{Fields: []api.FieldShape{{Name: "Item", Shape: item}}}}}
	known := []api.FieldShape{
		{Name: "Holds", Shape: item},
		{Name: "Friend", Shape: api.Shape{Kind: api.KindString, RefersTo: "monsters"}},
		{Name: "Title", Shape: api.Shape{Kind: api.KindString}},
		{Name: "Drops", Shape: api.Shape{Kind: api.KindList, Item: &api.Shape{Kind: api.KindStruct}}},
		{Name: "Wrong", Shape: item},
		{Name: "Size", Shape: api.Shape{Kind: api.KindList, Vec2: true}},
		{Name: "Place", Shape: api.Shape{Kind: api.KindList, Vec3: true}},
	}
	one := api.Value{Kind: api.KindFloat, Float: 1}
	fields := []api.Field{
		{Name: "Holds", Value: text("rope")},
		{Name: "Friend", Value: text("rope")}, // another table
		{Name: "Title", Value: text("rope")},  // not a reference
		{Name: "Drops", Value: list(drop("rope"), drop("gold"), drop("rope"))},
		{Name: "Wrong", Value: list(text("rope"))}, // it does not fit
		{Name: "Gone", Value: text("rope")},        // the type does not have it
		{Name: "Size", Value: list(one, one)},
		{Name: "Place", Value: list(one, one, one)},
	}
	assert.Equal(t, []Reference{
		{"items", "rope", []string{"Holds"}},
		{"monsters", "rope", []string{"Friend"}},
		{"items", "rope", []string{"Drops", "item 1", "Item"}},
		{"items", "gold", []string{"Drops", "item 2", "Item"}},
		{"items", "rope", []string{"Drops", "item 3", "Item"}},
	}, References(types, known, fields))

	assert.Equal(t, []api.Field{
		{Name: "Holds", Value: text("cord")},
		{Name: "Drops", Value: list(drop("cord"), drop("gold"), drop("cord"))},
	}, Redirect(types, known, fields, "items", map[string]string{"rope": "cord"}))
	assert.Equal(t, text("rope"), fields[0].Value, "what it is given stays")
	assert.Empty(t, Redirect(types, known, fields, "items", map[string]string{"lamp": "cord"}))
}

func TestCheckVectors(t *testing.T) {
	types := api.Types{
		Data: []api.DataType{{Name: "places", Struct: 0}},
		Structs: []api.StructShape{{Fields: []api.FieldShape{
			{Name: "Size", Shape: api.Shape{Kind: api.KindList, Vec2: true}},
			{Name: "At", Shape: api.Shape{Kind: api.KindList, Vec3: true}},
		}}},
	}
	vector := func(count int) api.Value {
		return api.Value{Kind: api.KindList, List: slices.Repeat([]api.Value{{Kind: api.KindFloat, Float: 1}}, count)}
	}
	check := func(size, at int) (problems []string) {
		entry := api.DataEntry{Key: "home", Fields: []api.Field{{Name: "Size", Value: vector(size)}, {Name: "At", Value: vector(at)}}}
		for _, p := range Check(types, []api.DataTable{{Name: "places", Entries: []api.DataEntry{entry}}}) {
			problems = append(problems, p.String())
		}
		return problems
	}
	assert.Empty(t, check(2, 3))
	assert.Equal(t, []string{"places home, Size: it must be two numbers", "places home, At: it must be three numbers"}, check(3, 2))
}

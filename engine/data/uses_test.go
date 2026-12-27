package data

import (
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
	}
	fields := []api.Field{
		{Name: "Holds", Value: text("rope")},
		{Name: "Friend", Value: text("rope")}, // another table
		{Name: "Title", Value: text("rope")},  // not a reference
		{Name: "Drops", Value: list(drop("rope"), drop("gold"), drop("rope"))},
		{Name: "Wrong", Value: list(text("rope"))}, // it does not fit
		{Name: "Gone", Value: text("rope")},        // the type does not have it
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

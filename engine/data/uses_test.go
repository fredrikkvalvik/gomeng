package data

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestUsesOf(t *testing.T) {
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
	assert.Equal(t, [][]string{{"Holds"}, {"Drops", "item 1", "Item"}, {"Drops", "item 3", "Item"}}, UsesOf(types, known, fields, "items", "rope"))
	assert.Empty(t, UsesOf(types, known, fields, "items", "lamp"))
}

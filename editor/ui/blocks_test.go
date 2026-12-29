package ui

import (
	"testing"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

const effects = "data/cards/feast/Effects"

func blockWith(kind string, fields ...api.Field) api.Value {
	return api.Value{Kind: api.KindStruct, Fields: append([]api.Field{{Name: "Kind", Value: text(kind)}}, fields...)}
}

func count(n int64) api.Field { return api.Field{Name: "Count", Value: number(n)} }

// blockTypes has an interface that two kinds fit.
var blockTypes = api.Types{
	Structs: []api.StructShape{
		{Fields: []api.FieldShape{{Name: "Count", Shape: api.Shape{Kind: api.KindInt}}, {Name: "Again", Shape: api.Shape{Kind: api.KindList, Item: &api.Shape{Kind: api.KindStruct, Block: 1}}}}},
		{Fields: []api.FieldShape{{Name: "Monster", Shape: api.Shape{Kind: api.KindString, RefersTo: "monsters"}}}},
	},
	Blocks: []api.BlockShape{{Kinds: []api.BlockKind{
		{Name: "draw", Struct: 0, Fresh: []api.Field{count(1), {Name: "Again", Value: list()}}},
		{Name: "summon", Struct: 1, Fresh: []api.Field{{Name: "Monster", Value: text("")}}},
	}}},
}

func blockView(last api.Value, blocks ...api.Value) session.View {
	one := api.Shape{Kind: api.KindStruct, Block: 1}
	v := view(5)
	v.SceneFile = "main.toml"
	fields := []api.Field{{Name: "Effects", Value: list(blocks...)}}
	if last.Kind != 0 {
		fields = append(fields, api.Field{Name: "Last", Value: last})
	}
	v.Tables = []session.Table{
		{
			Name: "cards", Types: &blockTypes,
			Fields:  []api.FieldShape{{Name: "Effects", Shape: api.Shape{Kind: api.KindList, Item: &one}}, {Name: "Last", Shape: one}, {Name: "Copies", Shape: api.Shape{Kind: api.KindInt}}},
			Fresh:   []api.Field{{Name: "Effects", Value: list()}, {Name: "Last"}, {Name: "Copies", Value: number(0)}},
			Entries: []api.DataEntry{{Key: "feast", Fields: fields}, {Key: "wall"}},
		},
		{Name: "monsters", Entries: []api.DataEntry{{Key: "bat"}, {Key: "ogre"}}},
	}
	return v
}

func newBlockScreen(t *testing.T, last api.Value, blocks ...api.Value) *screen {
	t.Helper()
	s := newScreen(t)
	s.show(blockView(last, blocks...))
	s.m.openTable("cards")
	s.m.entry.Set("feast")
	s.frame()
	return s
}

func effectsAre(blocks ...api.Value) data.Edit {
	return data.SetField{Table: "cards", Key: "feast", Field: "Effects", Value: list(blocks...)}
}

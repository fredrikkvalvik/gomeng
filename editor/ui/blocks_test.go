package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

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

func TestFormShowsBlocks(t *testing.T) {
	s := newBlockScreen(t, blockWith("draw"), blockWith("draw", count(2)), blockWith("melt", count(5)), blockWith("summon", api.Field{Name: "Monster", Value: text("bat")}))
	var kinds []rowKind
	for _, r := range s.m.rows.Get() {
		kinds = append(kinds, r.kind)
	}
	assert.Equal(t, []rowKind{stringRow, headerRow,
		blocksRow, blockRow, intRow, readOnlyRow, blockRow, noteRow, blockRow, choiceRow,
		blocksRow, blockRow, intRow, readOnlyRow,
		intRow, headerRow, noteRow}, kinds)
	assert.Equal(t, "2", s.widget(effects+"/0/draw/Count/3/0").Text)
	assert.Equal(t, "0 again", s.widget(effects+"/0/draw/Again/1/value").Text)
	assert.Equal(t, "bat", s.widget(effects+"/2/summon/Monster/8/choice").Choice)
	assert.Equal(t, "1", s.widget("data/cards/feast/Last/0/draw/Count/3/0").Placeholder, "what the kind starts with")
	assert.Equal(t, []string{"feast", "draw, melt, summon", "draw", ""}, s.cells(0))
	assert.Equal(t, []string{"wall", "", "", ""}, s.cells(1))

	s.press(effects + "/2/summon/Monster/8/go")
	assert.Equal(t, "bat", s.m.entry.Get())
}

func TestFormChangesBlocks(t *testing.T) {
	draw, melt, summon := blockWith("draw", count(2)), blockWith("melt", count(5)), blockWith("summon")
	s := newBlockScreen(t, api.Value{}, draw, melt, summon)
	assert.True(t, s.widget(effects+"/0/draw/block/up").Disabled)
	assert.True(t, s.widget(effects+"/2/summon/block/down").Disabled)
	s.press(effects + "/0/draw/block/down")
	s.press(effects + "/2/summon/block/up")
	s.press(effects + "/0/draw/block/duplicate")
	s.press(effects + "/1/melt/block/remove")
	s.typeOver(effects+"/0/draw/Count/3/0", "4")
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.typeOver(effects+"/0/draw/Count/3/0", "")
	s.ui.KeyDown(fluidui.KeyBackspace, false)
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.m.field(effects + "/2/summon/Monster/8").commitChoice("ogre")
	s.m.addBlock(blockField{owner: session.Place{Table: "cards", Key: "feast"}, name: "Effects", list: true}, "draw")
	assert.Equal(t, []data.Edit{
		effectsAre(melt, draw, summon),
		effectsAre(draw, summon, melt),
		effectsAre(draw, draw, melt, summon),
		effectsAre(draw, summon),
		effectsAre(blockWith("draw", count(4)), melt, summon),
		effectsAre(blockWith("draw"), melt, summon),
		effectsAre(draw, melt, blockWith("summon", api.Field{Name: "Monster", Value: text("ogre")})),
		effectsAre(draw, melt, summon, blockWith("draw")),
	}, s.r.data)
}

// A field keeps its row while the blocks around it change, so what it does must fit the
// blocks as they are then.
func TestBlocksChangeWhileTheFormIsOpen(t *testing.T) {
	s := newBlockScreen(t, api.Value{}, blockWith("draw", count(1)), blockWith("draw", count(2)))
	s.show(blockView(api.Value{}, blockWith("draw", count(2)), blockWith("draw", count(7)), blockWith("summon")))
	assert.Equal(t, "7", s.widget(effects+"/1/draw/Count/3/0").Text)
	s.typeOver(effects+"/1/draw/Count/3/0", "8")
	s.ui.KeyDown(fluidui.KeyEnter, false)
	require.Equal(t, []data.Edit{effectsAre(blockWith("draw", count(2)), blockWith("draw", count(8)), blockWith("summon"))}, s.r.data)
}

func TestFormChangesASingleBlock(t *testing.T) {
	last := func(v api.Value) data.Edit {
		return data.SetField{Table: "cards", Key: "feast", Field: "Last", Value: v}
	}
	of := blockField{owner: session.Place{Table: "cards", Key: "feast"}, name: "Last"}
	s := newBlockScreen(t, api.Value{})
	assert.Equal(t, "Add", s.widget("data/cards/feast/Last/blocks/add").Text)
	s.m.addBlock(of, "summon")
	s.show(blockView(blockWith("summon")))
	assert.Equal(t, "Change", s.widget("data/cards/feast/Last/blocks/add").Text)
	s.m.addBlock(of, "draw")
	s.press("data/cards/feast/Last/0/summon/block/remove")
	assert.Equal(t, []data.Edit{last(blockWith("summon")), last(blockWith("draw")), last(api.Value{})}, s.r.data)
}

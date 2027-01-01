package data

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// A block is checked, searched and changed by the fields of its kind, also inside
// another block.
func TestBlocks(t *testing.T) {
	str := func(s string) api.Value { return api.Value{Kind: api.KindString, String: s} }
	block := func(kind string, fields ...api.Field) api.Value {
		return api.Value{Kind: api.KindStruct, Fields: append([]api.Field{{Name: "Kind", Value: str(kind)}}, fields...)}
	}
	effects := func(blocks ...api.Value) api.Field {
		return api.Field{Name: "Effects", Value: api.Value{Kind: api.KindList, List: blocks}}
	}
	monsters := api.RefKind{What: api.RefData, Table: "monsters"}
	known := []api.FieldShape{{Name: "Effects", Shape: api.Shape{Kind: api.KindList, Item: &api.Shape{Kind: api.KindStruct, Block: 1}}}}
	types := api.Types{
		Structs: []api.StructShape{
			{Fields: known},
			{Fields: []api.FieldShape{{Name: "Monster", Shape: api.Shape{Kind: api.KindString, Refers: monsters}}}},
			{Fields: known},
		},
		Data: []api.DataType{{Name: "cards", Struct: 0}, {Name: "monsters", Struct: 1}},
		Blocks: []api.BlockShape{{Kinds: []api.BlockKind{
			{Name: "repeat", Struct: 2}, {Name: "summon", Struct: 1},
		}}},
	}
	summon := func(monster string) api.Value {
		return block("summon", api.Field{Name: "Monster", Value: str(monster)})
	}
	fields := []api.Field{effects(summon("bat"), block("repeat", effects(summon("ogre"))), block("melt"))}

	assert.Equal(t, []Reference{
		{To: Target{Kind: monsters, Name: "bat"}, Path: api.PathTo("Effects").At(0).Into("Monster")},
		{To: Target{Kind: monsters, Name: "ogre"}, Path: api.PathTo("Effects").At(1).Into("Effects").At(0).Into("Monster")},
	}, References(types, known, fields))
	assert.Equal(t, []api.Field{effects(summon("bat"), block("repeat", effects(summon("giant"))), block("melt"))},
		Redirect(types, known, fields, monsters, map[api.RefName]api.RefName{"ogre": "giant"}))

	var problems []string
	for _, p := range Check(types, []api.DataTable{
		{Name: "cards", Entries: []api.DataEntry{{Key: "feast", Fields: fields}}},
		{Name: "monsters", Entries: []api.DataEntry{{Key: "bat"}}},
	}) {
		problems = append(problems, p.String())
	}
	assert.Len(t, problems, 2, "%v", problems)
	assert.Contains(t, problems[0], "ogre")
	assert.Contains(t, problems[1], `there is no kind "melt"`)
}

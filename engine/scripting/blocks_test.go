package scripting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

func casts(t *testing.T, h scripting.Host, key string) []string {
	t.Helper()
	e := &entity{}
	require.NoError(t, h.Create(1, "Caster", e))
	require.NoError(t, h.SetField(1, "Spell", valueOf(t, key)))
	require.NoError(t, h.Update(1, 0))
	_, err := h.Deliver()
	require.NoError(t, err)
	return e.logs
}

func TestBlocks(t *testing.T) {
	h := newHost(t)
	spells := tableOf(t, "spells", `
[[entry]]
key = "storm"
effects = [
  { kind = "summon", count = 2, monster = "bat" },
  { kind = "repeat", then = [{ kind = "summon" }], words = ["a", "b"] },
  { kind = "summon" },
]
last = { kind = "summon", count = 3 }

[[entry]]
key = "calm"
`)
	require.NoError(t, h.LoadData([]api.DataTable{spells}))
	assert.Equal(t, []string{
		"[{Monster:bat Count:2} {Words:[a b] Then:[{Monster: Count:1}]} {Monster: Count:1}] last {Monster: Count:3}",
		"a", "b",
		"again [{Monster:bat Count:2} {Words:[a b] Then:[{Monster: Count:1}]} {Monster: Count:1}]",
		"summoned 2", "summoned 1", "summoned 1", "summoned 1",
	}, casts(t, h, "storm"))
	assert.Equal(t, "[] last {Monster: Count:7}", casts(t, h, "calm")[0], "the type has a last one")
}

func TestBlocksThatDoNotFit(t *testing.T) {
	h := newHost(t)
	all := []api.DataTable{tableOf(t, "spells", `
[[entry]]
key = "odd"
effects = [
  { kind = "melt" },
  { count = 2 },
  { kind = "stray" },
  { kind = "summon", count = "many", monster = "nobody", size = 1 },
  "summon",
  { kind = "repeat", then = [{ kind = "melt" }] },
]
last = { kind = "melt" }
`)}
	require.NoError(t, h.LoadData(all))
	assert.Equal(t, "[{Monster:nobody Count:1} {Words:[once] Then:[]}] last {Monster: Count:7}", casts(t, h, "odd")[0])
	types, err := h.Types()
	require.NoError(t, err)
	assert.Equal(t, []string{
		`spells odd, Effects, item 1: there is no kind "melt" for this: it can be repeat, summon`,
		"spells odd, Effects, item 2: a block needs a kind: it can be repeat, summon",
		`spells odd, Effects, item 3: there is no kind "stray" for this: it can be repeat, summon`,
		"spells odd, Effects, item 4, Count: it must be a whole number, not text",
		`spells odd, Effects, item 4, Monster: there is no "nobody" in monsters`,
		"spells odd, Effects, item 4: there is no field Size",
		"spells odd, Effects, item 5: it must be a group of fields, not text",
		`spells odd, Effects, item 6, Then, item 1: there is no kind "melt" for this: it can be repeat, summon`,
		`spells odd, Last: there is no kind "melt" for this: it can be repeat, summon`,
	}, texts(data.Check(types, all)))
}

func TestBlockTypes(t *testing.T) {
	types, err := newHost(t).Types()
	require.NoError(t, err)
	require.Len(t, types.Blocks, 1, "the interface is described once")
	kinds := types.Blocks[0].Kinds
	require.Len(t, kinds, 2, "stray does not implement it")
	assert.Equal(t, "repeat", kinds[0].Name)
	assert.Equal(t, "summon", kinds[1].Name)
	assert.Equal(t, api.Field{Name: "Count", Value: valueOf(t, 1)}, kinds[1].Fresh[1])
	then := types.Structs[kinds[0].Struct].Fields[1].Shape
	assert.Equal(t, 1, then.Item.Block, "a block can hold others")

	spell := dataType(t, types, "spells")
	require.Len(t, spell.Fresh, 3)
	assert.Equal(t, "summon", spell.Fresh[2].Value.Fields[0].Value.String)

	storm := tableOf(t, "spells", `
[[entry]]
key = "storm"
effects = [{ kind = "repeat", then = [{ kind = "summon", monster = "bat" }] }]
`).Entries[0]
	known := types.Structs[spell.Struct].Fields
	monsters := api.RefKind{What: api.RefData, Table: "monsters"}
	assert.Equal(t, []data.Reference{{To: data.Target{Kind: monsters, Name: "bat"}, Path: []string{"Effects", "item 1", "Then", "item 1", "Monster"}}},
		data.References(types, known, storm.Fields))
	storm.Fields = data.Redirect(types, known, storm.Fields, monsters, map[string]string{"bat": "owl"})
	assert.Contains(t, string(data.Encode("spells", []api.DataEntry{storm})), `{ kind = "repeat", then = [{ kind = "summon", monster = "owl" }] }`)
}

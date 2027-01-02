package scripting_test

import (
	"cmp"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

func tables(t *testing.T, monsters, weapons string) []api.DataTable {
	t.Helper()
	return []api.DataTable{tableOf(t, "monsters", monsters), tableOf(t, "weapons", weapons)}
}

func tableOf(t *testing.T, name api.TableName, file string) api.DataTable {
	t.Helper()
	entries, err := data.Decode(name, []byte("format = 1\n"+file))
	require.NoError(t, err)
	return api.DataTable{Name: name, Entries: entries}
}

func texts(problems []data.Problem) (all []string) {
	for _, p := range problems {
		all = append(all, p.String())
	}
	return all
}

// reads returns what the script Reader finds.
func reads(t *testing.T, h scripting.Host, key string) []string {
	t.Helper()
	e := &entity{}
	require.NoError(t, h.Create(1, "Reader", e))
	require.NoError(t, h.SetField(1, "Enemy", valueOf(t, key)))
	require.NoError(t, h.Update(1, 0))
	return e.logs
}

func TestData(t *testing.T) {
	h := newHost(t)
	load(t, h, tables(t, `
[[entry]]
key = "ogre"
title = "Ogre"
speed = 2
flies = true
size = [3, 4.5]
mood = "angry"
friend = "bat"
weapon = "club"
drops = [
  { weapon = "club", chance = 0.5, then = [{ weapon = "bow", chance = 0.25 }] },
]

[[entry]]
key = "bat"
`, `
[[entry]]
key = "club"
damage = 5
`))
	assert.Equal(t, []string{
		"all [ogre bat]",
		"true {Title:Ogre Health:10 Speed:2 Flies:true Size:{X:3 Y:4.5} Mood:angry Friend:bat Weapon:club Drops:[{Weapon:club Chance:0.5 Then:[{Weapon:bow Chance:0.25 Then:[]}]}] hidden:7}",
		"damage 5",
		"again 10 [{club 0.5 [{bow 0.25 []}]}]",
	}, reads(t, h, "ogre"))
	assert.Contains(t, reads(t, h, "bat")[1], "true {Title: Health:10 Speed:1")
	assert.Contains(t, reads(t, h, "nobody")[1], "false {Title: Health:0")
}

func TestListsInAStruct(t *testing.T) {
	h := newHost(t)
	all := tables(t, "", `
[[entry]]
key = "club"

[entry.rings]
on = [{ at = 0.5, loose = true }, { at = 1.0 }]
wear = [{ at = 0, value = 0 }, { at = 1, value = 1 }]
`)
	load(t, h, all)
	e := &entity{}
	require.NoError(t, h.Create(1, "Ringer", e))
	require.NoError(t, h.SetField(1, "Weapon", valueOf(t, "club")))
	require.NoError(t, h.Update(1, 0))
	const want = "{[{0.5 true} {1 false}] [{0 0 false} {1 1 false}]}"
	assert.Equal(t, []string{want, want}, e.logs, "a script has a copy")

	types, err := h.Types()
	require.NoError(t, err)
	assert.Empty(t, data.Check(types, all))
}

func TestCurves(t *testing.T) {
	h := newHost(t)
	all := tables(t, "", `
[[entry]]
key = "club"
swing = [
  { at = 0, value = 0 },
  { at = 0.5, value = 3 },
  { at = 1, value = -1, corner = true },
]
`)
	load(t, h, all)
	e := &entity{}
	require.NoError(t, h.Create(1, "Swinger", e))
	require.NoError(t, h.SetField(1, "Weapon", valueOf(t, "club")))
	require.NoError(t, h.Update(1, 0))
	require.NoError(t, h.Settle(1))
	assert.Equal(t, []string{"3 3 [{0 0 false} {0.5 3 false} {1 -1 true}]", "0", "step 0", "step -1"}, e.logs)

	fields, err := h.Fields(1)
	require.NoError(t, err)
	own := api.Curve{{Value: 2}, {At: 1, Value: 4, Corner: true}}
	assert.Equal(t, api.Field{Name: "Own", Value: valueOf(t, own)}, fields[0])
	changed := api.Curve{{Value: 6}}
	require.NoError(t, h.SetField(1, "Own", valueOf(t, changed)))
	fields, err = h.Fields(1)
	require.NoError(t, err)
	assert.Equal(t, valueOf(t, changed), fields[0].Value)

	types, err := h.Types()
	require.NoError(t, err)
	assert.Empty(t, data.Check(types, all))
	again, err := data.Decode(all[1].Name, data.Encode(all[1].Name, all[1].Entries))
	require.NoError(t, err)
	assert.Equal(t, all[1].Entries, again)
	assert.Contains(t, string(data.Encode(all[1].Name, all[1].Entries)), "\n  { at = 1, corner = true, value = -1 },\n")
	wrong := tables(t, "", "[[entry]]\nkey = \"club\"\nswing = [{ at = 1 }, { at = 0 }]")
	assert.Equal(t, []string{"weapons club, Swing: the times of its points must go up from 0 to 1"}, texts(data.Check(types, wrong)))
}

func TestColorsInData(t *testing.T) {
	h := newHost(t)
	all := []api.DataTable{tableOf(t, "paints", `
[[entry]]
key = "red"
color = "#ff000080"
drops = ["#00ff00", ""]

[[entry]]
key = "wrong"
color = "red"
drops = ["#00ff00", "blue"]
`)}
	load(t, h, all)
	e := &entity{}
	require.NoError(t, h.Create(1, "Painter", e))
	require.NoError(t, h.SetField(1, "Paint", valueOf(t, "red")))
	require.NoError(t, h.SetField(1, "Own", valueOf(t, "#0000ff80")))
	require.NoError(t, h.Update(1, 0))
	assert.Equal(t, []string{"#80008080 [#00ff00 ]\n"}, e.logs)

	types, err := h.Types()
	require.NoError(t, err)
	paint := types.Structs[dataType(t, types, "paints").Struct].Fields
	assert.True(t, paint[0].Shape.Color)
	assert.True(t, paint[1].Shape.Item.Color)
	assert.Equal(t, []string{
		`paints wrong, Color: a color must look like #ffcc00, not "red"`,
		`paints wrong, Drops, item 2: a color must look like #ffcc00, not "blue"`,
	}, texts(data.Check(types, all)))
}

// Only the entries that are different are made again.
func TestChangedData(t *testing.T) {
	h := newHost(t)
	require.NoError(t, h.Create(1, "Conductor", &entity{}))
	type ticket struct {
		Ticket string
		Valid  bool
		Number int
		To     string
	}
	read := func(key string) (found ticket) {
		t.Helper()
		require.NoError(t, h.SetField(1, "Ticket", valueOf(t, key)))
		require.NoError(t, h.Update(1, 0))
		fields, err := h.Fields(1)
		require.NoError(t, err)
		require.NoError(t, value.Into(api.Value{Kind: api.KindStruct, Fields: fields}, &found))
		return found
	}
	all := []api.DataTable{tableOf(t, "tickets", `
[[entry]]
key = "a"
to = "Oslo"

[[entry]]
key = "b"
to = "Rome"
`)}
	edit := func(e data.Edit) {
		t.Helper()
		var err error
		all, _, err = data.Apply(all, e)
		require.NoError(t, err)
		load(t, h, all)
	}
	load(t, h, all)
	a, b := read("a"), read("b")
	assert.Equal(t, "Oslo", a.To)

	edit(data.SetField{Table: "tickets", Key: "a", Field: "To", Value: valueOf(t, "Bergen")})
	assert.Equal(t, "Bergen", read("a").To)
	assert.NotEqual(t, a.Number, read("a").Number, "it is made again")
	assert.Equal(t, b, read("b"), "it is the one from before")

	edit(data.Rename{Table: "tickets", Key: "b", To: "c"})
	assert.False(t, read("b").Valid)
	assert.Equal(t, "Rome", read("c").To)
	edit(data.Add{Table: "tickets", Entry: api.DataEntry{Key: "b"}})
	assert.Empty(t, read("b").To, "nothing is left of what had the key before")
	edit(data.Remove{Table: "tickets", Key: "a"})
	assert.False(t, read("a").Valid)
}

// What does not fit is left out, and everything around it counts.
func TestDataThatDoesNotFit(t *testing.T) {
	h := newHost(t)
	all := tables(t, `
[[entry]]
key = "ogre"
title = 5
health = 3
mood = "sleepy"
old = true
friend = "nobody"
drops = [{ weapon = "club", chance = 0.5, luck = 1 }, { chance = "high", weapon = "club" }, { chance = 1.5 }]
size = [1]
`, "")
	load(t, h, all)
	assert.Contains(t, reads(t, h, "ogre")[1],
		"true {Title: Health:3 Speed:1 Flies:false Size:{X:0 Y:0} Mood:sleepy Friend:nobody Weapon: Drops:[{Weapon:club Chance:0.5 Then:[]} {Weapon:club Chance:0 Then:[]} {Weapon: Chance:0 Then:[]}]")
	types, err := h.Types()
	require.NoError(t, err)
	assert.Equal(t, []string{
		"monsters ogre, Title: it must be text, not a whole number",
		`monsters ogre, Mood: it must be one of calm, angry, not "sleepy"`,
		"monsters ogre: there is no field Old",
		`monsters ogre, Friend: there is no "nobody" in monsters`,
		"monsters ogre, Drops, item 1: there is no field Luck",
		`monsters ogre, Drops, item 1, Weapon: there is no "club" in weapons`,
		"monsters ogre, Drops, item 2, Chance: it must be a number, not text",
		`monsters ogre, Drops, item 2, Weapon: there is no "club" in weapons`,
		"monsters ogre, Drops, item 3, Chance: it must be a number from 0 to 1, not 1.5",
		"monsters ogre, Size: it must be two numbers",
	}, texts(data.Check(types, all)))
}

// dataType returns a type of data by its name.
func dataType(t *testing.T, types api.Types, name api.TableName) api.DataType {
	t.Helper()
	at := slices.IndexFunc(types.Data, func(d api.DataType) bool { return d.Name == name })
	require.GreaterOrEqual(t, at, 0, "there is no data %s", name)
	return types.Data[at]
}

func TestDataTypes(t *testing.T) {
	types, err := newHost(t).Types()
	require.NoError(t, err)
	assert.True(t, slices.IsSortedFunc(types.Data, func(a, b api.DataType) int { return cmp.Compare(a.Name, b.Name) }))
	dataType(t, types, api.ActionTable) // every game has it
	monsters, sheets := dataType(t, types, "monsters"), dataType(t, types, api.SheetTable)
	assert.Equal(t, api.Field{Name: "Health", Value: valueOf(t, 10)}, monsters.Fresh[1])

	fields := func(at int) (all []api.FieldShape) { return types.Structs[at].Fields }
	monster := fields(monsters.Struct)
	var names []api.FieldName
	for _, f := range monster {
		names = append(names, f.Name)
	}
	assert.Equal(t, []api.FieldName{"Title", "Health", "Speed", "Flies", "Size", "Mood", "Friend", "Weapon", "Drops"}, names)
	assert.True(t, monster[4].Shape.Vec2)
	assert.Equal(t, []string{"calm", "angry"}, monster[5].Shape.Choices)
	assert.Equal(t, api.RefKind{What: api.RefData, Table: "monsters"}, monster[6].Shape.Refers)
	assert.Equal(t, api.RefKind{What: api.RefData, Table: "weapons"}, monster[7].Shape.Refers)
	drops := monster[8].Shape
	require.Equal(t, api.KindList, drops.Kind)
	require.Equal(t, api.KindStruct, drops.Item.Kind)
	then := fields(drops.Item.Struct)[2].Shape
	assert.Equal(t, drops.Item.Struct, then.Item.Struct, "it holds itself")

	animations := fields(sheets.Struct)[7]
	assert.Equal(t, api.FieldName("Animations"), animations.Name)
	assert.Equal(t, []string{"crisp", "smooth"}, fields(sheets.Struct)[4].Shape.Choices)
	assert.Equal(t, api.FieldName("Directions"), fields(animations.Shape.Item.Struct)[5].Name)
}

func TestScriptTypes(t *testing.T) {
	types, err := newHost(t).Types()
	require.NoError(t, err)
	fields := map[api.ScriptName][]api.FieldShape{}
	for _, s := range types.Scripts {
		fields[s.Name] = s.Fields
	}
	assert.Equal(t, []api.FieldShape{{Name: "Enemy", In: scriptsPath + ".Reader", Shape: api.Shape{Kind: api.KindString, Refers: api.RefKind{What: api.RefData, Table: "monsters"}}}}, fields["Reader"])
	assert.Equal(t, api.FieldName("Note"), fields["Plain"][0].Name)
	require.NotEmpty(t, fields["Kinds"], "it has a map, which is left out")
	for _, f := range fields["Kinds"] {
		if f.Shape.Kind == api.KindStruct {
			assert.NotEmpty(t, types.Structs[f.Shape.Struct].Fields, f.Name)
		}
	}
}

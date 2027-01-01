package data

import (
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestReferences(t *testing.T) {
	text := func(s string) api.Value { return api.Value{Kind: api.KindString, String: s} }
	list := func(items ...api.Value) api.Value { return api.Value{Kind: api.KindList, List: items} }
	drop := func(key string) api.Value {
		return api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: "Item", Value: text(key)}}}
	}
	items, sound := api.RefKind{What: api.RefData, Table: "items"}, api.RefKind{What: api.RefSound}
	item := api.Shape{Kind: api.KindString, Refers: items}
	types := api.Types{Structs: []api.StructShape{{Fields: []api.FieldShape{{Name: "Item", Shape: item}}}}}
	known := []api.FieldShape{
		{Name: "Holds", Shape: item},
		{Name: "Noise", Shape: api.Shape{Kind: api.KindString, Refers: sound}},
		{Name: "Title", Shape: api.Shape{Kind: api.KindString}},
		{Name: "Drops", Shape: api.Shape{Kind: api.KindList, Item: &api.Shape{Kind: api.KindStruct}}},
		{Name: "Wrong", Shape: item},
		{Name: "Size", Shape: api.Shape{Kind: api.KindList, Vec2: true}},
		{Name: "Place", Shape: api.Shape{Kind: api.KindList, Vec3: true}},
	}
	one := api.Value{Kind: api.KindFloat, Float: 1}
	fields := []api.Field{
		{Name: "Holds", Value: text("rope")},
		{Name: "Noise", Value: text("rope")}, // another kind
		{Name: "Title", Value: text("rope")}, // not a reference
		{Name: "Drops", Value: list(drop("rope"), drop("gold"), drop("rope"))},
		{Name: "Wrong", Value: list(text("rope"))}, // it does not fit
		{Name: "Gone", Value: text("rope")},        // the type does not have it
		{Name: "Size", Value: list(one, one)},
		{Name: "Place", Value: list(one, one, one)},
	}
	assert.Equal(t, []Reference{
		{Target{Kind: items, Name: "rope"}, api.PathTo("Holds")},
		{Target{Kind: sound, Name: "rope"}, api.PathTo("Noise")},
		{Target{Kind: items, Name: "rope"}, api.PathTo("Drops").At(0).Into("Item")},
		{Target{Kind: items, Name: "gold"}, api.PathTo("Drops").At(1).Into("Item")},
		{Target{Kind: items, Name: "rope"}, api.PathTo("Drops").At(2).Into("Item")},
	}, References(types, known, fields))

	assert.Equal(t, []api.Field{
		{Name: "Holds", Value: text("cord")},
		{Name: "Drops", Value: list(drop("cord"), drop("gold"), drop("cord"))},
	}, Redirect(types, known, fields, items, map[api.RefName]api.RefName{"rope": "cord"}))
	assert.Equal(t, text("rope"), fields[0].Value, "what it is given stays")
	assert.Empty(t, Redirect(types, known, fields, items, map[api.RefName]api.RefName{"lamp": "cord"}))
}

// An animation is inside a sheet, so what is about the sheet is about it too.
func TestWhatIsInsideAnEntry(t *testing.T) {
	hero, err := Decode(api.SheetTable, []byte("format = 1\n[[entry]]\nkey = \"hero\"\nanimations = [{ name = \"walk\" }, { name = \"up/down\" }, {}]\n"))
	require.NoError(t, err)
	kind := api.AnimationRef{}.RefersTo()
	walk := Target{Kind: kind, Name: "hero/walk"}
	assert.Equal(t, []Target{walk, {Kind: kind, Name: "hero/up/down"}}, Inside(api.SheetTable, hero[0]), "one without a name does not count")
	assert.Empty(t, Inside("towers", hero[0]))

	sheet := func(key api.RefName) Target { return Target{Kind: api.SheetRef{}.RefersTo(), Name: key} }
	assert.True(t, walk.IsIn(sheet("hero")))
	assert.True(t, walk.IsIn(walk))
	assert.False(t, walk.IsIn(sheet("her")))
	assert.False(t, sheet("hero").IsIn(walk))

	has := Has([]api.DataTable{{Name: api.SheetTable, Entries: hero}}, func(Target) bool { return true })
	assert.True(t, has(walk))
	for name, text := range map[api.RefName]string{
		"hero/fly": `there is no animation "hero/fly"`,
		"foe/walk": `there is no animation "foe/walk"`,
		"walk":     `there is no animation "walk": write the key of its entry of sheets and a slash in front`,
	} {
		to := Target{Kind: kind, Name: name}
		assert.False(t, has(to), name)
		assert.Equal(t, text, Lack{To: to}.Text())
	}

	swims := Target{Kind: api.ModelAnimationRef{}.RefersTo(), Name: "swim"}
	assert.Equal(t, `there is no model animation "swim": write the path of its model and a colon in front`, Lack{To: swims}.Text())
	assert.True(t, has(swims), "whoever knows the files says so")

	known := []api.FieldShape{{Name: "Look", Shape: api.Shape{Kind: api.KindString, Refers: kind}}}
	look := func(name string) []api.Field {
		return []api.Field{{Name: "Look", Value: api.Value{Kind: api.KindString, String: name}}}
	}
	names := map[api.RefName]api.RefName{"hero": "knight"}
	assert.Equal(t, look("knight/up/down"), Redirect(api.Types{}, known, look("hero/up/down"), sheet("").Kind, names))
	assert.Empty(t, Redirect(api.Types{}, known, look("foe/walk"), sheet("").Kind, names))
	assert.Equal(t, look("hero/run"), Redirect(api.Types{}, known, look("hero/walk"), kind, map[api.RefName]api.RefName{"hero/walk": "hero/run"}))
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

func TestCheckSizesOfNumbers(t *testing.T) {
	whole := func(n int64) api.Value { return api.Value{Kind: api.KindInt, Int: n} }
	for _, test := range []struct {
		shape   api.Shape
		value   api.Value
		problem string
	}{
		{api.Shape{Kind: api.KindInt}, whole(math.MinInt64), ""},
		{api.Shape{Kind: api.KindInt, Bits: 8}, whole(-128), ""},
		{api.Shape{Kind: api.KindInt, Bits: 8}, whole(128), "it must be from -128 to 127"},
		{api.Shape{Kind: api.KindInt, Bits: 8, Unsigned: true}, whole(255), ""},
		{api.Shape{Kind: api.KindInt, Bits: 8, Unsigned: true}, whole(300), "it must be from 0 to 255"},
		{api.Shape{Kind: api.KindInt, Unsigned: true}, whole(math.MaxInt64), ""},
		{api.Shape{Kind: api.KindInt, Unsigned: true}, whole(-1), "it must be from 0 to 9223372036854775807"},
		{api.Shape{Kind: api.KindFloat}, api.Value{Kind: api.KindFloat, Float: 1e300}, ""},
		{api.Shape{Kind: api.KindFloat, Bits: 32}, api.Value{Kind: api.KindFloat, Float: 1e300}, "it is too large"},
	} {
		types := api.Types{Data: []api.DataType{{Name: "t"}}, Structs: []api.StructShape{{Fields: []api.FieldShape{{Name: "N", Shape: test.shape}}}}}
		problems := Check(types, []api.DataTable{{Name: "t", Entries: []api.DataEntry{{Key: "a", Fields: []api.Field{{Name: "N", Value: test.value}}}}}})
		if test.problem == "" {
			assert.Empty(t, problems)
		} else if assert.Len(t, problems, 1) {
			assert.Equal(t, test.problem, problems[0].Text)
		}
	}
}

package engine

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// These are about what the package breeze brings besides its system.

const gusts = `format = 1

[[entry]]
key = "squall"
parts = [{ way = [10.0, 0.0], seconds = 2 }, { way = [0.0, 5.0], seconds = 1 }]
changes = [{ kind = "stronger" }, { kind = "around" }]

[[entry]]
key = "puff"
parts = [{ way = [1.0, 0.0], seconds = 1 }]
`

const days = `format = 1

[[entry]]
key = "monday"
gust = "puff"
`

// weathered returns the small game with those, and with somebody who looks at them.
func weathered(t *testing.T) *game {
	t.Helper()
	g := newSmall(t, "")
	var tables []api.DataTable
	for name, text := range map[string]string{"gusts": gusts, "days": days} {
		entries, err := data.Decode(name, []byte(text))
		require.NoError(t, err)
		tables = append(tables, api.DataTable{Name: name, Entries: entries})
	}
	require.NoError(t, g.SetData(tables))
	t.Cleanup(func() { require.NoError(t, g.SetData(nil)) }) // it is the same game in every test
	add(t, g, scene.EntityData{ID: "caster", Name: "Caster", Transform: scene.NewTransform(), Components: []scene.ComponentData{
		{Type: "Script", Fields: []api.Field{
			{Name: "Name", Value: textValue("Forecaster")},
			{Name: "Fields", Value: api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: "Gust", Value: textValue("squall")}, {Name: "Day", Value: textValue("monday")}}}},
		}},
		{Type: "breeze.Fan", Fields: []api.Field{{Name: "Gust", Value: textValue("squall")}}},
	}})
	return g
}

func way(x, y float64) api.Value {
	return api.Value{Kind: api.KindList, List: []api.Value{number(x), number(y)}}
}

func TestDataOfAPackage(t *testing.T) {
	logs := logged(t)
	g := weathered(t)
	caster := g.Entity("caster")
	get := func(name api.FieldName) api.Value { return field(t, g, caster, name) }
	g.step(1)
	assert.EqualValues(t, 2, get("Parts").Int)
	assert.Equal(t, 2., get("Times").Float, "a block that says nothing has what the package says")
	assert.Equal(t, way(-40, -10), get("Way"))
	assert.Equal(t, way(1, 0), get("Later"), "data of the game refers to that of the package")
	assert.Equal(t, api.Value{Kind: api.KindList, List: []api.Value{textValue("squall"), textValue("puff")}}, get("All"))
	assert.Equal(t, api.Vec2{X: 1}, caster.Transform.Position, "the script has given the Fan another gust")

	require.NoError(t, g.EditData(data.SetField{Table: "gusts", Key: "puff", Field: "Changes", Value: api.Value{Kind: api.KindList, List: []api.Value{
		{Kind: api.KindStruct, Fields: []api.Field{{Name: "Kind", Value: textValue("stronger")}, {Name: "Times", Value: number(5)}}},
	}}}))
	g.step(1)
	assert.Equal(t, api.Vec2{X: 6}, caster.Transform.Position, "the system has the new data")
	assert.Equal(t, way(5, 0), get("Later"), "and the script too")
	assert.EqualValues(t, 1, get("Blows").Int)
	assert.False(t, get("Same").Bool)
	require.NoError(t, g.scripts.SetField(g.current.scripts[caster.Components[0]], "Gust", textValue("puff")))
	g.step(1)
	assert.True(t, get("Same").Bool, "references are equal on both sides")
	assert.Empty(t, g.ScriptProblem())
	assert.Empty(t, logs.String())
}

func TestToolsOfAPackage(t *testing.T) {
	g := weathered(t)
	types := g.scripts.Types()
	at := slices.IndexFunc(types.Data, func(d api.DataType) bool { return d.Name == "gusts" })
	bench := types.Data[at].Workbench
	require.NotNil(t, bench)
	assert.Equal(t, []string{"Pull"}, bench.Modes)
	assert.Equal(t, []string{"Parts"}, bench.Panels)

	entry := slices.IndexFunc(g.scripts.Data(), func(d api.DataTable) bool { return d.Name == "gusts" })
	squall := g.scripts.Data()[entry].Entries[0]
	seconds := []api.Field{{Name: "Seconds", Value: number(4)}}
	answer, err := g.RunTool(api.ToolCall{Tool: bench.ID, Key: "squall", Fields: squall.Fields, Remembered: seconds, Act: api.ToolAct{Kind: api.ToolClick, ID: "Parts/Add"}})
	require.NoError(t, err)
	require.Len(t, answer.Changed, 1)
	require.Len(t, answer.Changed[0].Value.List, 3)
	assert.Equal(t, number(4), answer.Changed[0].Value.List[2].Fields[1].Value)
	assert.Equal(t, "goes {-40 -10}", answer.Controls[1].Label, "it knows the data of the game")
	assert.Len(t, answer.Marks, 3)

	// Its tool for a Part is also there for a field in data of the game.
	days := slices.IndexFunc(types.Data, func(d api.DataType) bool { return d.Name == "days" })
	extra := types.Structs[types.Data[days].Struct].Fields[1]
	require.Len(t, extra.Shape.Tools, 1)
	answer, err = g.RunTool(api.ToolCall{Tool: extra.Shape.Tools[0].ID, Fields: []api.Field{{Name: "Way", Value: way(1, 2)}}, Act: api.ToolAct{Kind: api.ToolClick, ID: "Turn"}})
	require.NoError(t, err)
	assert.Equal(t, []api.Field{{Name: "Way", Value: way(-1, -2)}}, answer.Changed)
}

func TestTypesOfAPackage(t *testing.T) {
	types := newSmall(t, "").scripts.Types()
	fieldsOf := func(table string) []api.FieldShape {
		at := slices.IndexFunc(types.Data, func(d api.DataType) bool { return d.Name == table })
		require.GreaterOrEqual(t, at, 0, table)
		return types.Structs[types.Data[at].Struct].Fields
	}
	toGusts := api.RefKind{What: api.RefData, Table: "gusts"}
	assert.Equal(t, toGusts, fieldsOf("days")[0].Shape.Refers)
	changes := types.Blocks[fieldsOf("gusts")[1].Shape.Item.Block-1]
	require.Len(t, changes.Kinds, 2, "and not what the game has")
	assert.Equal(t, []string{"around", "stronger"}, []string{changes.Kinds[0].Name, changes.Kinds[1].Name})
	at := slices.IndexFunc(types.Components, func(c api.ComponentType) bool { return c.Name == "breeze.Fan" })
	assert.Equal(t, toGusts, types.Components[at].Fields[0].Shape.Refers)
}

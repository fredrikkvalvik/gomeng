package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func text(s string) api.Value       { return api.Value{Kind: api.KindString, String: s} }
func number(n int64) api.Value      { return api.Value{Kind: api.KindInt, Int: n} }
func turned(on bool) api.Value      { return api.Value{Kind: api.KindBool, Bool: on} }
func list(v ...api.Value) api.Value { return api.Value{Kind: api.KindList, List: v} }

// towerFields has a field of each kind.
var towerFields = []api.FieldShape{
	{Name: "Title", Shape: api.Shape{Kind: api.KindString}},
	{Name: "Damage", Shape: api.Shape{Kind: api.KindInt}},
	{Name: "Range", Shape: api.Shape{Kind: api.KindFloat}},
	{Name: "Rare", Shape: api.Shape{Kind: api.KindBool}},
	{Name: "Does", Shape: api.Shape{Kind: api.KindString, Choices: []string{"shoots", "blocks"}}},
	{Name: "Next", Shape: api.Shape{Kind: api.KindString, RefersTo: "towers"}},
	{Name: "Tags", Shape: api.Shape{Kind: api.KindList, Item: &api.Shape{Kind: api.KindString}}},
	{Name: "Size", Shape: api.Shape{Kind: api.KindList, Vec2: true}},
	{Name: "Levels", Shape: api.Shape{Kind: api.KindList, Item: &api.Shape{Kind: api.KindStruct}}},
}

// towersView shows view next to two towers. The second has only a key.
func towersView() session.View {
	v := view(5)
	v.SceneFile = "main.toml"
	v.Tables = []session.Table{
		{Name: "cards", Entries: []api.DataEntry{{Key: "shot"}}, ReadOnly: "cards.toml cannot be read",
			Fields: towerFields[:1], Fresh: []api.Field{{Name: "Title", Value: text("Card")}}},
		{Name: "towers", Fields: towerFields,
			Entries: []api.DataEntry{
				{Key: "archer", Fields: []api.Field{
					{Name: "Title", Value: text("Archer")}, {Name: "Damage", Value: number(2)}, {Name: "Range", Value: float(2.5)},
					{Name: "Rare", Value: turned(true)}, {Name: "Does", Value: text("shoots")}, {Name: "Next", Value: text("wall")},
					{Name: "Tags", Value: list(text("fast"), text("wood"))}, {Name: "Size", Value: list(float(1), float(2))},
					{Name: "Levels", Value: list(api.Value{Kind: api.KindStruct}, api.Value{Kind: api.KindStruct})},
				}},
				{Key: "wall"},
			},
			Fresh: []api.Field{
				{Name: "Title", Value: text("")}, {Name: "Damage", Value: number(1)}, {Name: "Range", Value: float(3)},
				{Name: "Rare", Value: turned(false)}, {Name: "Does", Value: text("blocks")}, {Name: "Next", Value: text("")},
				{Name: "Tags", Value: list()}, {Name: "Size", Value: list(float(1), float(1))}, {Name: "Levels", Value: list()},
			}},
	}
	return v
}

func TestWordsWithACommaAreNotTornApart(t *testing.T) {
	_, err := changed("Lines", wordsRow, list(text("Yes, please"), text("No")), "Yes, please, No, Maybe")
	assert.ErrorContains(t, err, "Lines has a text with a comma")
	v, err := changed("Lines", wordsRow, list(text("Yes")), "Yes, No")
	assert.NoError(t, err)
	assert.Equal(t, list(text("Yes"), text("No")), v)
}

func TestCountOf(t *testing.T) {
	assert.Equal(t, "3 levels", countOf("Levels", 3))
	assert.Equal(t, "1 level", countOf("Levels", 1))
	assert.Equal(t, "1 enemy", countOf("Enemies", 1))
	assert.Equal(t, "0 levels", textOf("Levels", readOnlyRow, api.Value{Kind: api.KindList}))
}

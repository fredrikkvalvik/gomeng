package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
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

// newTableScreen shows towersView with an entry of a table selected.
func newTableScreen(t *testing.T, table, entry string) *screen {
	t.Helper()
	s := newScreen(t)
	s.show(towersView())
	s.m.table.Set(table)
	s.m.entry.Set(entry)
	s.frame()
	return s
}

func setTower(entry, field string, v api.Value) data.Edit {
	return data.SetField{Table: "towers", Key: entry, Field: field, Value: v}
}

func TestFormShowsAnEntry(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	var kinds []rowKind
	for _, r := range s.m.rows.Get() {
		kinds = append(kinds, r.kind)
	}
	assert.Equal(t, []rowKind{stringRow, headerRow, stringRow, intRow, floatRow, boolRow, choiceRow, choiceRow, wordsRow, vectorRow, readOnlyRow, headerRow, noteRow}, kinds)
	assert.Equal(t, "archer", s.widget("data/towers/archer/5/0").Text)
	assert.Equal(t, "2.5", s.widget("data/towers/archer/Range/4/0").Text)
	assert.True(t, s.widget("data/towers/archer/Rare/2/on").Checked)
	assert.Equal(t, "wall", s.widget("data/towers/archer/Next/8/choice").Choice)
	assert.Equal(t, "fast, wood", s.widget("data/towers/archer/Tags/7/0").Text)
	assert.Equal(t, "2 levels", s.widget("data/towers/archer/Levels/1/value").Text)

	s.m.table.Set("")
	s.frame()
	assert.Equal(t, "5", s.widget(positionX).Text, "the entity is back")
}

func TestFormEditsAnEntry(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	enter := func(id, text string) {
		s.typeOver(id, text)
		s.ui.KeyDown(fluidui.KeyEnter, false)
		s.frame()
	}
	enter("data/towers/archer/Range/4/0", "4")
	enter("data/towers/archer/Size/6/1", "3")
	enter("data/towers/archer/Tags/7/0", "slow")
	s.press("data/towers/archer/Rare/2/on")
	s.press("data/towers/archer/Rare/2/clear")
	s.m.field("data/towers/archer/Does/8").commitChoice("blocks")
	s.m.field("data/towers/archer/Next/8").commitChoice(noChoice)
	enter("data/towers/archer/5/0", "bow")
	assert.Equal(t, []data.Edit{
		setTower("archer", "Range", float(4)),
		setTower("archer", "Size", list(float(1), float(3))),
		setTower("archer", "Tags", list(text("slow"))),
		setTower("archer", "Rare", turned(false)),
		setTower("archer", "Rare", api.Value{}),
		setTower("archer", "Does", text("blocks")),
		setTower("archer", "Next", api.Value{}), // it starts with nothing
	}, s.r.data)
	assert.Equal(t, []string{"rename towers archer bow"}, s.r.calls)
	assert.Equal(t, "bow", s.m.entry.Get(), "it stays selected")
	assert.Empty(t, s.r.edits)
}

func TestFieldsThatTheFileDoesNotHave(t *testing.T) {
	s := newTableScreen(t, "towers", "wall")
	damage, does := "data/towers/wall/Damage/3/0", "data/towers/wall/Does/8/choice"
	assert.Empty(t, s.widget(damage).Text)
	assert.Equal(t, "1", s.widget(damage).Placeholder)
	assert.Equal(t, "blocks", s.widget(does).Choice)
	assert.NotNil(t, s.widget(does).Opacity)

	assert.NoError(t, s.ui.Focus(damage))
	s.ui.KeyDown(fluidui.KeyEnter, false)
	assert.Empty(t, s.r.data, "looking at it changes nothing")
	assert.NoError(t, s.ui.Focus(damage))
	s.ui.KeyDown(fluidui.KeyUp, false)
	assert.Equal(t, []data.Edit{setTower("wall", "Damage", number(2))}, s.r.data, "it counts from what it starts with")

	// Emptying a field takes it out of the file.
	s.m.entry.Set("archer")
	s.frame()
	s.typeOver("data/towers/archer/Damage/3/0", "")
	s.ui.KeyDown(fluidui.KeyBackspace, false)
	s.ui.KeyDown(fluidui.KeyEnter, false)
	assert.Equal(t, setTower("archer", "Damage", api.Value{}), s.r.data[1])
}

func TestATableThatCannotBeEdited(t *testing.T) {
	s := newTableScreen(t, "cards", "shot")
	for _, r := range s.m.rows.Get() {
		assert.Contains(t, []rowKind{headerRow, readOnlyRow, noteRow}, r.kind, r.label)
	}
	title := s.widget("data/cards/shot/Title/1/value")
	assert.Equal(t, "Card", title.Text)
	assert.NotNil(t, title.Opacity)
}

func TestScriptFieldsGetTheRowOfTheirShape(t *testing.T) {
	s := newScreen(t)
	v := towersView()
	v.Types.Scripts = []api.ScriptType{{Name: "Mover", Fields: []api.FieldShape{{Name: "Builds", Shape: towerFields[5].Shape}, {Name: "Tags", Shape: towerFields[6].Shape}}}}
	v.Selected.Components[0].Fields = []api.Field{{Name: "Builds", Value: text("gone")}, {Name: "Tags", Value: list()}}
	s.show(v)
	builds := s.widget("a/0/Builds/8/choice")
	assert.Equal(t, "gone", builds.Choice, "it must not look like something else")
	var options []string
	for _, o := range builds.Options {
		options = append(options, o.Value)
	}
	assert.Equal(t, []string{"gone", noChoice, "archer", "wall"}, options)
	s.m.field("a/0/Builds/8").commitChoice("wall")
	s.m.field("a/0/Builds/8").commitChoice(noChoice)
	assert.Equal(t, []scene.Edit{
		scene.SetField{Entity: "a", Component: 0, Field: "Builds", Value: text("wall")},
		scene.SetField{Entity: "a", Component: 0, Field: "Builds", Value: text("")},
	}, s.r.edits)
	s.widget("a/0/Tags/7/0")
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

// Without a game, nobody knows what is in a list.
func TestAListWithoutAType(t *testing.T) {
	s := newScreen(t)
	v := towersView()
	unknown := api.FieldShape{Name: "Size", Shape: api.Shape{Kind: api.KindList, Item: &api.Shape{}}}
	v.Tables[0] = session.Table{Name: "cards", ReadOnly: "the game has not run", Fields: []api.FieldShape{unknown},
		Entries: []api.DataEntry{{Key: "shot", Fields: []api.Field{{Name: "Size", Value: list(number(1), number(2))}}}}}
	s.show(v)
	s.m.table.Set("cards")
	s.m.entry.Set("shot")
	s.frame()
	assert.Equal(t, "[1, 2]", s.widget("data/cards/shot/Size/1/value").Text)
}

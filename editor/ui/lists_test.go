package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// These tests are about lists of structs in the inspector. Those of references are in
// entries_test.go.

// atDawn opens a table with an entry that has such lists.
func atDawn(t *testing.T, test func(t *testing.T, e *editortest.Editor, dawn *editortest.Entry)) {
	t.Helper()
	editortest.Run(t, raided, func(t *testing.T, e *editortest.Editor) {
		e.Table("raids", func(raids *editortest.Table) {
			raids.Entry("dawn", func(dawn *editortest.Entry) { test(t, e, dawn) })
		})
	})
}

// inGame returns all that a field has in the game, as Go code has it.
func inGame(of *editortest.Entry, field string) any {
	v, _ := of.InGame(field).(api.Value)
	return deep(v)
}

func deep(v api.Value) any {
	switch v.Kind {
	case api.KindInt:
		return int(v.Int)
	case api.KindFloat:
		return v.Float
	case api.KindString:
		return v.String
	case api.KindList:
		all := []any{}
		for _, item := range v.List {
			all = append(all, deep(item))
		}
		return all
	}
	all := map[string]any{}
	for _, f := range v.Fields {
		all[f.Name] = deep(f.Value)
	}
	return all
}

func TestChangeAListOfStructs(t *testing.T) {
	card(t, deck, "shot", func(t *testing.T, e *editortest.Editor, _ *editortest.Scope, shot *editortest.Entry) {
		shot.List("Levels", func(levels *editortest.List) {
			damage := func() []string { return levels.Column("Damage") }
			levels.Row(2, func(second *editortest.Row) { second.Fill("Damage", "20") })
			assert.Equal(t, []string{"1", "20"}, damage())
			e.Press("cmd+z")
			assert.Equal(t, []string{"1", "2"}, damage(), "it is one step")
			e.Press("cmd+shift+z")

			levels.Click("Add")
			assert.Equal(t, []string{"1", "20", "20"}, damage(), "it is a copy of the last one")
			levels.Row(3, func(third *editortest.Row) { third.Fill("Damage", "30") })
			levels.Click("Move up")
			assert.Equal(t, []string{"1", "30", "20"}, damage())
			levels.Row(2, func(second *editortest.Row) { second.Select() })
			e.Press("cmd+d")
			assert.Equal(t, []string{"1", "30", "30", "20"}, damage(), "the card itself is not duplicated")
			levels.Row(1, func(first *editortest.Row) { first.Select() })
			levels.Click("Delete")
			assert.Equal(t, []string{"30", "30", "20"}, damage())
			levels.Row(1, func(first *editortest.Row) { first.Fill("Damage", "") })
			assert.Equal(t, []string{"", "30", "20"}, damage())
		})
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/cards.toml"), "levels = [\n  {},\n  { damage = 30 },\n  { damage = 20 },\n]")
		for range 7 {
			e.Press("cmd+z")
		}
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/cards.toml"), "levels = [\n  { damage = 1 },\n  { damage = 2 },\n]", "each was one step")
	})
}

// What does not fit in a cell is below the table, for the row that is selected.
func TestAStructInAList(t *testing.T) {
	atDawn(t, func(t *testing.T, e *editortest.Editor, dawn *editortest.Entry) {
		groups := func() []any { return inGame(dawn, "Groups").([]any) }
		dawn.List("Groups", func(list *editortest.List) {
			list.Row(2, func(wall *editortest.Row) {
				wall.Choose("Of", "cannon")
				wall.Choose("Does", "shoots")
				wall.Fill("Count", "4")
			})
		})
		dawn.Field("From", func(from *editortest.Field) { from.Fill("rock") })
		dawn.Field("At X", func(at *editortest.Field) { at.Fill("7") })
		assert.Equal(t, map[string]any{"Of": "cannon", "Does": "shoots", "Count": 4, "From": "rock", "At": []any{7.0, 0.0}}, groups()[1])

		dawn.List("Groups", func(list *editortest.List) {
			list.Row(1, func(archers *editortest.Row) { archers.Select() })
		})
		dawn.List("Ranks", func(ranks *editortest.List) {
			assert.Equal(t, []string{"1", "2"}, ranks.Column("Damage"))
			ranks.Row(2, func(second *editortest.Row) { second.Fill("Wait", "6") })
			ranks.Click("Add")
			assert.Equal(t, []string{"", "6", "6"}, ranks.Column("Wait"))
		})
		assert.Len(t, groups()[0].(map[string]any)["Ranks"], 3)
		dawn.Field("At Y", func(at *editortest.Field) { assert.Empty(t, at.Value(), "only the other group has a place") })
		assert.NotContains(t, groups()[0], "From")
	})
}

// A curve and the picture of a sprite are below the table too.
func TestPicturesInAListOfStructs(t *testing.T) {
	project := raided.With("data/sheets.toml", animated["data/sheets.toml"]).With("assets/hero.png", animated["assets/hero.png"])
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Table("raids", func(raids *editortest.Table) {
			raids.Entry("dawn", func(dawn *editortest.Entry) {
				first := func() map[string]any { return inGame(dawn, "Groups").([]any)[0].(map[string]any) }
				dawn.Field("Grow", func(grow *editortest.Field) {
					grow.Curve(func(c *editortest.Curve) { c.DoubleClick(c.Place(0.5, 0.5)) })
				})
				assert.Len(t, first()["Grow"], 3)
				e.Press("cmd+z")
				assert.NotContains(t, first(), "Grow", "it is one step")

				dawn.Field("Look", func(look *editortest.Field) { look.Click() })
				e.Click("hero walk")
				assert.Equal(t, "walk", first()["Look"].(map[string]any)["Animation"])
				e.Press("cmd+z")
				assert.NotContains(t, first(), "Look")
			})
		})
	})
}

func TestReferencesInAListOfStructs(t *testing.T) {
	atDawn(t, func(t *testing.T, e *editortest.Editor, dawn *editortest.Entry) {
		dawn.List("Helped", func(helped *editortest.List) {
			helped.Click("Add")
			assert.Equal(t, []string{"dawn-1"}, helped.Column("Refers to"), "it is a new tower")
			helped.Row(1, func(first *editortest.Row) { first.Fill("Cost", "8") })
		})
		e.Table("towers", func(towers *editortest.Table) {
			assert.Equal(t, []string{"archer", "cannon", "wall", "dawn-1"}, towers.InGame())
			towers.Entry("dawn-1", func(made *editortest.Entry) { assert.Equal(t, 8, made.InGame("Cost")) })
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Select()
				assert.True(t, e.Sees("raids dawn"), "it is used there")
				archer.Rename("bow")
				e.Dialog("Rename everywhere?", func(question *editortest.Scope) { question.Click("Rename") })
			})
		})
		assert.Equal(t, "bow", inGame(dawn, "Groups").([]any)[0].(map[string]any)["Of"])
	})
}

func TestBlocksInAListOfStructs(t *testing.T) {
	atDawn(t, func(t *testing.T, e *editortest.Editor, dawn *editortest.Entry) {
		dawn.Field("Add Carry", func(add *editortest.Field) { add.Choose("push") })
		dawn.Field("Far", func(far *editortest.Field) { far.Fill("9") })
		assert.Equal(t, []any{map[string]any{"Kind": "push", "Far": 9}}, inGame(dawn, "Groups").([]any)[0].(map[string]any)["Carry"])
	})
}

// A struct that is no list has its fields right in the form, and what is no struct has one column.
func TestStructsAndNumbers(t *testing.T) {
	atDawn(t, func(t *testing.T, e *editortest.Editor, dawn *editortest.Entry) {
		dawn.List("Pauses", func(pauses *editortest.List) {
			assert.Equal(t, []string{"1"}, pauses.Column("Value"), "what a raid starts with")
			pauses.Click("Add")
			pauses.Row(2, func(second *editortest.Row) { second.Fill("Value", "2.5") })
		})
		assert.Equal(t, []any{1.0, 2.5}, inGame(dawn, "Pauses"))
		dawn.Field("Strength", func(strength *editortest.Field) { strength.Fill("5") })
		assert.Equal(t, map[string]any{"Strength": 5}, inGame(dawn, "Boss"))
	})
}

func TestAProblemInAListOfStructs(t *testing.T) {
	project := raided.With("data/raids.toml", strings.Replace(raided["data/raids.toml"], `of = "wall"`, `of = "nobody"`, 1))
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Table("raids", func(raids *editortest.Table) {
			raids.Entry("dawn", func(dawn *editortest.Entry) {
				dawn.List("Groups", func(groups *editortest.List) {
					assert.Equal(t, []string{"archer", "nobody"}, groups.Column("Of"))
					groups.Row(2, func(second *editortest.Row) { second.Choose("Of", "wall") })
				})
			})
		})
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/raids.toml"), `of = "wall"`)
	})
}

func TestAListOfStructsInAScript(t *testing.T) {
	scene := yard["scenes/main.toml"] + `
[[entity]]
id = "herald"
name = "Herald"

[[entity.component]]
type = "Script"
name = "Herald"
fields = { Calls = [{ Damage = 1, Wait = 2 }] }
`
	editortest.Run(t, yard.With("scenes/main.toml", scene), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Herald", func(herald *editortest.Entity) {
			herald.Select()
			e.Panel("Calls", func(list *editortest.Scope) {
				calls := editortest.List{Scope: list}
				calls.Click("Add")
				calls.Row(2, func(second *editortest.Row) { second.Fill("Damage", "9") })
				require.Equal(t, []string{"1", "9"}, calls.Column("Damage"))
				assert.Equal(t, []string{"2", "2"}, calls.Column("Wait"))
				e.Press("cmd+z")
				assert.Equal(t, []string{"1", "1"}, calls.Column("Damage"))
			})
		})
		e.Press("cmd+s")
		assert.Contains(t, e.Read("scenes/main.toml"), "Calls = [")
	})
}

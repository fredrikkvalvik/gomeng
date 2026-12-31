package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// These tests are about what a table looks like. What a user does with its entries is in
// data_test.go.

// inTowers runs a test with the table of towers open.
func inTowers(t *testing.T, project editortest.Project, test func(t *testing.T, e *editortest.Editor, towers *editortest.Table)) {
	t.Helper()
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) { test(t, e, towers) })
	})
}

func TestTheMenusOfATable(t *testing.T) {
	inTowers(t, yard, func(t *testing.T, e *editortest.Editor, towers *editortest.Table) {
		enabled := func() (items []string) {
			for _, item := range []string{"Add", "Duplicate", "Delete", "Rename", "Move Up", "Move Down", "Open Workbench"} {
				if !towers.IsDisabled(item) {
					items = append(items, item)
				}
			}
			e.Press("escape")
			return items
		}
		towers.RightClick("archer")
		assert.Equal(t, []string{"Add", "Duplicate", "Delete", "Rename", "Move Up", "Move Down", "Open Workbench"}, enabled())
		e.Write("data/towers.toml", "format = 1\n")
		towers.RightClick(editortest.Beside("Key", 0, 60))
		assert.Equal(t, []string{"Add"}, enabled(), "there is no entry")

		e.Write("data/towers.toml", "cost = ")
		towers.RightClick(editortest.Beside("Key", 0, 60))
		assert.Empty(t, enabled())
	})
}

func TestColumnsKeepTheirOrder(t *testing.T) {
	inTowers(t, yard, func(t *testing.T, e *editortest.Editor, towers *editortest.Table) {
		before := towers.Columns()
		e.Click("Right panel") // which has fields with the same names
		cost, next := towers.Width("Cost"), towers.Width("Next")
		towers.Drag("Range", editortest.Beside("Range", -cost, 0))
		towers.Drag("Range", editortest.Beside("Range", -2*cost, 0))
		assert.Equal(t, before, towers.Columns())

		edge := editortest.Point("Cost", cost-1, 5)
		towers.Drag(edge, editortest.Beside(edge, 60, 0))
		assert.InDelta(t, cost+60, towers.Width("Cost"), 1)
		assert.InDelta(t, next, towers.Width("Next"), 1)
		assert.Equal(t, before, towers.Columns())
	})
}

func TestAnotherTypeMakesAnotherGrid(t *testing.T) {
	inTowers(t, yard, func(t *testing.T, e *editortest.Editor, towers *editortest.Table) {
		of := func(types *api.Types) *api.StructShape {
			for _, d := range types.Data {
				if d.Name == "towers" {
					return &types.Structs[d.Struct]
				}
			}
			return nil
		}
		e.Game.ChangeTypes(func(types *api.Types) {
			of(types).Fields = []api.FieldShape{{Name: "Price", Shape: api.Shape{Kind: api.KindInt}}}
		})
		assert.Equal(t, []string{"Key", "Price"}, towers.Columns())
		towers.Entry("archer", func(archer *editortest.Entry) {
			archer.Cell("Price", func(price *editortest.Field) {
				price.Fill("3")
				assert.Equal(t, 3, price.InGame())
			})
		})
		e.Press("cmd+s")

		e.Game.ChangeTypes(func(types *api.Types) { types.Data = nil })
		e.Remove("data/towers.toml")
		e.Panel("Project", func(list *editortest.Scope) { assert.False(t, list.Sees("towers"), "the file and its type are gone") })
		assert.True(t, e.Game.IsWatched())
	})
}

func TestAGridCanBeReadBeforeItsFirstLayout(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Aloud(func() {
			e.Table("towers", func(towers *editortest.Table) { assert.Len(t, towers.Column("Key"), 3) })
			e.Table("cards", func(cards *editortest.Table) { assert.Len(t, cards.Column("Key"), 2) })
		})
	})
}

func TestATableThatCannotBeEdited(t *testing.T) {
	inTowers(t, yard, func(t *testing.T, e *editortest.Editor, towers *editortest.Table) {
		e.Write("data/towers.toml", "cost = ")
		e.Panel("Inspector", func(form *editortest.Scope) {
			assert.True(t, form.Sees("Cost"))
			assert.True(t, form.Sees("50"))
			for _, name := range []string{"Key", "Cost", "Range"} {
				form.Click(editortest.Beside(name, 100, 0))
				assert.False(t, e.IsTyping(), name)
			}
			assert.True(t, form.IsDisabled("Next"))
			assert.False(t, form.Sees("Add Hit"))
			form.RightClick(editortest.Beside("Cost", 100, 0))
			assert.False(t, e.Sees("Clear"))
		})
		towers.Entry("archer", func(archer *editortest.Entry) {
			archer.Cell("Cost", func(cost *editortest.Field) { cost.DoubleClick() })
			assert.False(t, e.IsTyping())
		})
	})
}

// Without a game, nobody knows what is in a list.
func TestAListWithoutAType(t *testing.T) {
	const levels = "format = 1\n\n[[entry]]\nkey = \"first\"\nsize = [1, 2]\n"
	editortest.Run(t, yard.With("data/levels.toml", levels), func(t *testing.T, e *editortest.Editor) {
		e.Table("levels", func(*editortest.Table) {
			assert.True(t, e.Sees("Read-only: "))
			e.Panel("Inspector", func(form *editortest.Scope) { assert.True(t, form.Sees("[1, 2]")) })
		})
	})
}

func TestATableThatIsGone(t *testing.T) {
	towers := func(e *editortest.Editor) bool {
		seen := false
		e.Panel("Project", func(list *editortest.Scope) {
			if list.Sees("Show the project") {
				list.Click("Show the project")
			}
			seen = strings.Contains(strings.Join(list.Tree(), "\n"), "towers")
		})
		return seen
	}
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Panel("Files", func(files *editortest.Scope) { files.Choose("Files", "towers") })
		all := func(*api.Types) {}
		e.Game.ChangeTypes(func(types *api.Types) { types.Data = nil })
		e.Remove("data/towers.toml")
		assert.False(t, towers(e))
		assert.True(t, e.Sees("Choose a View"), "the panel is still there")
		e.Game.ChangeTypes(all)
		assert.True(t, towers(e))
		e.Panel("towers", func(panel *editortest.Scope) {
			assert.True(t, panel.Sees("Cost"), "it is there as soon as the game has it")
		})
	})
}

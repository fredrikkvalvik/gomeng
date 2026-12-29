package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func TestChangeACell(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Cell("Cost", func(cost *editortest.Field) {
					cost.Fill("60")
					assert.Equal(t, 60, cost.InGame())
				})
			})
		})
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/towers.toml"), "cost = 60")
	})
}

func TestACellThatDoesNotFit(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Cell("Range", func(reach *editortest.Field) {
					reach.Fill("far")
					assert.True(t, e.Sees("Range must be a number"))
					e.Press("cmd+s")
					assert.Contains(t, e.Read("data/towers.toml"), "range = 2.5")

					e.Press("escape")
					assert.Equal(t, "2.5", reach.Value())
				})
			})
		})
	})
}

func TestChooseInACell(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Cell("Next", func(next *editortest.Field) {
					next.Choose("wall")
					assert.Equal(t, "wall", next.InGame())
				})
			})
		})
	})
}

func TestSortATable(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Click("Range")
			assert.Equal(t, []string{"wall", "archer", "cannon"}, towers.Column("Key"), "cannon has no range, and 3 is what it starts with")
			assert.Equal(t, []string{"archer", "cannon", "wall"}, towers.InGame())
		})
	})
}

func TestFollowAReference(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Field("Next", func(next *editortest.Field) { next.Button("Go to") })
			})
		})
		e.Panel("Inspector", func(inspector *editortest.Scope) {
			assert.Equal(t, "cannon", inspector.Value("Key"))
			e.Click("Back")
			assert.Equal(t, "archer", inspector.Value("Key"))
		})
	})
}

func TestRenameAnEntryThatIsUsed(t *testing.T) {
	code := "package scripts\n\nconst first = \"cannon\"\n"
	editortest.Run(t, yard.With("scripts/hero.go", code), func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("cannon", func(cannon *editortest.Entry) { cannon.Rename("mortar") })
			e.Dialog("Rename everywhere?", func(question *editortest.Scope) {
				assert.True(t, question.Sees("towers archer, Next"))
				assert.True(t, question.Sees("scripts/hero.go:3"))
				assert.Equal(t, []string{"archer", "cannon", "wall"}, towers.InGame())
				question.Click("Rename")
			})
			assert.Equal(t, []string{"archer", "mortar", "wall"}, towers.InGame())
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Cell("Next", func(next *editortest.Field) { assert.Equal(t, "mortar", next.InGame()) })
			})

			towers.Entry("wall", func(wall *editortest.Entry) { wall.Rename("fence") })
			assert.Equal(t, []string{"archer", "mortar", "fence"}, towers.InGame(), "nothing uses that one, so there is nothing to ask")
		})
	})
}

func TestChangeABlock(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) { archer.Select() })
		})
		e.Panel("Inspector", func(inspector *editortest.Scope) {
			inspector.Choose("Add Hit", "burn")
			inspector.Fill("Seconds", "5")
			e.Press("cmd+s")
			assert.Contains(t, e.Read("data/towers.toml"), `hit = { kind = "burn", seconds = 5.0 }`)

			inspector.Choose("Change Hit", "push")
			assert.True(t, inspector.Sees("Far"))
			assert.False(t, inspector.Sees("Seconds"))
			inspector.Click("Remove push")
			assert.False(t, inspector.Sees("Far"))
		})
	})
}

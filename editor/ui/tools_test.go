package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func TestUseAToolOfTheGame(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Select()
				assert.False(t, e.Sees("Raise"), "no tool is open")
				before := archer.InGame("Cost")
				archer.Tool("Upgrade", func(upgrade *editortest.Tool) {
					upgrade.Fill("Cost", "5")
					assert.Equal(t, 5, archer.InGame("Cost"))
					assert.True(t, upgrade.Sees("It costs 5"))

					upgrade.Click("Raise")
					assert.Equal(t, 6, archer.InGame("Cost"))
					assert.True(t, upgrade.Sees("It costs 6"), "it does not show what it did")
					assert.Equal(t, "Raise", e.Focus(), "a new text takes the focus away")
					upgrade.Click("Twice")
					upgrade.Click("Raise")
					assert.Equal(t, 8, archer.InGame("Cost"))
					upgrade.Choose("What", "range")
					upgrade.Click("Raise")
					assert.Equal(t, 4.5, archer.InGame("Range"))

					for range 3 {
						e.Press("cmd+z")
					}
					assert.Equal(t, 5, archer.InGame("Cost"), "a click is one step")
					e.Press("cmd+z")
					assert.Equal(t, before, archer.InGame("Cost"))
				})
			})
		})
	})
}

func TestDragTheNumbersOfATool(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Tool("Upgrade", func(upgrade *editortest.Tool) {
					upgrade.Drag("Cost", editortest.Beside("Cost", 13, 0))
					cost := archer.InGame("Cost").(int)
					assert.Greater(t, cost, 50)
					e.Press("cmd+z")
					assert.Equal(t, 50, archer.InGame("Cost"), "a drag is one step")

					upgrade.Drag("By", editortest.Beside("By", 1200, 0))
					assert.Equal(t, "10", upgrade.Value("By"), "it stops at the end of the slider")
					upgrade.Click("Raise")
					assert.Equal(t, 60, archer.InGame("Cost"))
					upgrade.Fill("By", "25")
					assert.Equal(t, "10", upgrade.Value("By"))
				})
			})
		})
	})
}

func TestAToolWithAMistake(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Tool("Break", func(broken *editortest.Tool) {
					assert.True(t, broken.Sees("script panic: it fell over"))
				})
				archer.Tool("Upgrade", func(upgrade *editortest.Tool) {
					assert.False(t, upgrade.Sees("script panic: it fell over"))
					assert.True(t, upgrade.Sees("Raise"))
				})
			})
		})
	})
}

func TestAToolOfAScript(t *testing.T) {
	editortest.Run(t, guarded, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Guard", func(guard *editortest.Entity) {
			guard.Tool("Post", func(post *editortest.Tool) {
				post.Fill("Speed", "4")
				guard.Field("Home", func(home *editortest.Field) {
					before := home.InGame()
					post.Click("Send home")
					assert.NotEqual(t, before, home.InGame())
					e.Press("cmd+z")
					assert.Equal(t, before, home.InGame())
				})
			})
		})
	})
}

func TestAToolShowsFieldsInsideAnother(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Table("cards", func(cards *editortest.Table) {
			cards.Entry("shot", func(shot *editortest.Entry) {
				shot.Tool("First level", func(level *editortest.Tool) {
					level.Fill("Damage", "7")
					level.Fill("Wait", "3")
					assert.Equal(t, "7", level.Value("Damage"), "the second change took the first one away")
					assert.Equal(t, "3", level.Value("Wait"))
				})
			})
		})
	})
}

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

func TestOpenATable(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		assert.True(t, e.Game.IsWatched())
		e.Table("cards", func(cards *editortest.Table) {
			assert.False(t, e.Game.IsWatched(), "nobody sees the scene")
			for column, want := range map[string][]string{
				"Key": {"shot", "wall"}, "Title": {"Shot", ""}, "Copies": {"2", ""}, "Reach": {"2.5", ""}, "Rare": {"yes", ""}, "Does": {"shoots", ""}, "Next": {"wall", ""},
			} {
				assert.Equal(t, want, cards.Column(column))
			}
			e.Click("Left panel")
			e.Click("Right panel")
			for column, want := range map[string]string{"Tags": "fast, wood", "Size": "1, 2", "Levels": "2 levels", "Effects": "burn, push"} {
				assert.Equal(t, []string{want, ""}, cards.Column(column))
			}
		})
	})
}

func TestTheSceneAgainAfterATable(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(*editortest.Table) {
			e.Panel("Inspector", func(inspector *editortest.Scope) {
				assert.Equal(t, "archer", inspector.Value("Key"), "one is selected, so that there is a form")
			})
			e.Click("Back")
		})
		assert.True(t, e.Game.IsWatched())
		e.Table("towers", func(*editortest.Table) { e.DoubleClick("main") })
		assert.True(t, e.Game.IsWatched())
	})
}

func TestATableThatCannotBeRead(t *testing.T) {
	editortest.Run(t, yard.With("data/towers.toml", "cost = "), func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(*editortest.Table) {
			assert.True(t, e.Sees("Read-only: "))
			assert.True(t, e.IsDisabled("Add"))
		})
	})
}

func TestChangeCells(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Click("Right panel") // more columns fit
		e.Table("cards", func(cards *editortest.Table) {
			cards.Entry("shot", func(shot *editortest.Entry) {
				for _, edit := range []struct {
					column, text string
					want         any
				}{{"Reach", "4", 4.0}, {"Title", "Bow", "Bow"}, {"Copies", "", nil}} {
					shot.Cell(edit.column, func(cell *editortest.Field) {
						cell.Fill(edit.text)
						assert.Equal(t, edit.want, cell.InGame(), edit.column)
					})
				}
				shot.Cell("Rare", func(rare *editortest.Field) {
					rare.DoubleClick()
					assert.Equal(t, false, rare.InGame())
				})
			})
			cards.Entry("wall", func(wall *editortest.Entry) {
				wall.Cell("Rare", func(rare *editortest.Field) {
					rare.DoubleClick()
					assert.Equal(t, true, rare.InGame())
				})
				wall.Cell("Tags", func(tags *editortest.Field) { tags.Fill("stone, wide") })
				wall.Cell("Size", func(size *editortest.Field) {
					size.DoubleClick()
					assert.False(t, e.IsTyping(), "that is for the form")
				})
			})
		})
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/cards.toml"), `tags = ["stone", "wide"]`)
	})
}

func TestACellThatNobodyChanged(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Table("cards", func(cards *editortest.Table) {
			for _, key := range []string{"shot", "wall"} {
				cards.Entry(key, func(entry *editortest.Entry) {
					for _, column := range []string{"Reach", "Title", "Key"} {
						entry.Cell(column, func(cell *editortest.Field) {
							cell.DoubleClick()
							assert.True(t, e.IsTyping())
							e.Click("Search the list")
						})
					}
				})
			}
		})
		e.Close()
		assert.True(t, e.Outside.Quit, "there is nothing to save")
	})
}

func TestSaveWhileTypingInACell(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Cell("Cost", func(cost *editortest.Field) { cost.Fill("60") })
				archer.Cell("Range", func(reach *editortest.Field) {
					reach.DoubleClick()
					e.Press("cmd+a")
					e.Type("4")
					e.Press("cmd+z")
					assert.Equal(t, 60, archer.InGame("Cost"), "undo is for the text")
					e.Press("cmd+a")
					e.Type("5")
					e.Press("cmd+s")
				})
			})
		})
		assert.Contains(t, e.Read("data/towers.toml"), "range = 5.0")
	})
}

func TestShortcutsForEntries(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		e.Table("towers", func(towers *editortest.Table) {
			selected := func() (key string) {
				e.Panel("Inspector", func(inspector *editortest.Scope) { key = inspector.Value("Key") })
				return key
			}
			towers.Entry("wall", func(wall *editortest.Entry) { wall.Select() })
			e.Press("cmd+d")
			assert.Equal(t, "wall-2", selected())
			e.Press("cmd+n")
			assert.Equal(t, "new", selected())
			assert.Equal(t, []string{"archer", "cannon", "wall", "wall-2", "new"}, towers.InGame())
			e.Press("cmd+shift+n")
			assert.Len(t, towers.InGame(), 5, "an entry has no children")

			towers.Entry("wall-2", func(wall *editortest.Entry) { wall.Select() })
			e.Press("backspace")
			assert.Equal(t, "new", selected(), "the next one")
			assert.Equal(t, []string{"archer", "cannon", "wall", "new"}, towers.InGame())
		})
		assert.Contains(t, e.Game.Entities(), "Square", "the selected entity stays")
	})
}

func TestMoveAnEntry(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) { archer.Select() })
			e.Click("Move up")
			assert.Equal(t, []string{"archer", "cannon", "wall"}, towers.InGame(), "it is the first one")
			e.Click("Move down")
			assert.Equal(t, []string{"cannon", "archer", "wall"}, towers.InGame())

			towers.Click("Range")
			e.Click("Move down")
			assert.True(t, e.Sees("sorted by Range"))
			assert.Equal(t, []string{"cannon", "archer", "wall"}, towers.InGame())
		})
	})
}

func TestTheMenuOfAnEntry(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("cannon", func(cannon *editortest.Entry) {
				cannon.Choose("Move Down")
				assert.Equal(t, []string{"archer", "wall", "cannon"}, towers.InGame())
				cannon.Choose("Move Up")
				cannon.Choose("Duplicate")
			})
			assert.Equal(t, []string{"archer", "cannon", "cannon-2", "wall"}, towers.InGame())
			towers.Entry("cannon-2", func(twin *editortest.Entry) { twin.Choose("Delete") })
			towers.Entry("wall", func(wall *editortest.Entry) { wall.Choose("Rename") })
			e.Press("cmd+a")
			e.Type("fence")
			e.Press("enter")
			assert.Equal(t, []string{"archer", "cannon", "fence"}, towers.InGame())
			towers.Entry("fence", func(fence *editortest.Entry) { fence.Choose("Add") })
			assert.Len(t, towers.InGame(), 4)
		})
	})
}

func TestUndoShowsWhatItChanged(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) { speed.Fill("3") })
		})
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("wall", func(wall *editortest.Entry) {
				wall.Cell("Cost", func(cost *editortest.Field) { cost.Fill("9") })
			})
			e.Click("Back")
			e.Press("cmd+z")
			assert.Equal(t, []string{"50", "120", "10"}, towers.Column("Cost"))
			e.Panel("Inspector", func(inspector *editortest.Scope) { assert.Equal(t, "wall", inspector.Value("Key")) })
		})
		e.Press("cmd+z")
		assert.True(t, e.Game.IsWatched())
		assert.Equal(t, "2", e.Value("Speed"))
	})
}

func TestAnotherTableForgetsWhatWasWrong(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		wrong := func() bool { return e.Sees("Cost must be a whole number") }
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("wall", func(wall *editortest.Entry) {
				wall.Field("Cost", func(cost *editortest.Field) { cost.Fill("much") })
			})
		})
		assert.True(t, wrong())
		e.Table("cards", func(*editortest.Table) { assert.False(t, wrong()) })
	})
}

func TestButtonsForEntitiesNextToATable(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		e.Panel("Files", func(files *editortest.Scope) { files.Choose("Files", "towers") })
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) { archer.Select() })
			e.Panel("Project", func(list *editortest.Scope) { list.Click("Delete") })
			assert.Equal(t, []string{"Other", "Child"}, e.Game.Entities())
			assert.Equal(t, []string{"archer", "cannon", "wall"}, towers.InGame())
		})
	})
}

package ui_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// These tests are about the workbenches of entries.

const openIt = "Open its workbench"

// inWorkbench opens the workbench of an entry, and runs a test in that.
func inWorkbench(t *testing.T, project editortest.Project, table, key string, test func(t *testing.T, e *editortest.Editor, entry *editortest.Entry)) {
	t.Helper()
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, table, key)
		e.Workbench(table, key, func(entry *editortest.Entry) { test(t, e, entry) })
	})
}

func openEntry(e *editortest.Editor, table, key string) {
	e.Table(table, func(in *editortest.Table) {
		in.Entry(key, func(entry *editortest.Entry) {
			entry.Select()
			e.Click(openIt)
		})
	})
}

func fill(entry *editortest.Entry, field, text string) {
	entry.Field(field, func(f *editortest.Field) { f.Fill(text) })
}

func TestAnEntryInAWindow(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "towers", "archer")
		assert.Equal(t, []string{"main – game – Gomeng", "towers archer – game – Gomeng"}, e.Windows())
		assert.Equal(t, "towers archer – game – Gomeng", e.Front())
		e.Workbench("towers", "archer", func(archer *editortest.Entry) {
			assert.Equal(t, "towers archer", e.Game.Previews())
			archer.Field("Range", func(reach *editortest.Field) {
				e.Drag(editortest.InPreview(2.5, 0), editortest.InPreview(3.5, 0))
				assert.Equal(t, 3.5, reach.InGame())
				assert.Equal(t, "3.5", reach.Value())
				reach.Fill("1.5")
				assert.Equal(t, 1.5, reach.InGame())
			})
			archer.Tool("Upgrade", func(upgrade *editortest.Tool) {
				upgrade.Click("Raise")
				assert.Equal(t, 51, archer.InGame("Cost"))
			})
			assert.False(t, e.Sees(openIt))
		})
		e.Table("towers", func(towers *editortest.Table) {
			assert.Contains(t, towers.Column("Range"), "1.5", "the main window sees it")
		})
	})
}

func TestAnEntryWithoutAPreviewInAWindow(t *testing.T) {
	inWorkbench(t, deck, "cards", "shot", func(t *testing.T, e *editortest.Editor, shot *editortest.Entry) {
		assert.False(t, e.Sees("Preview picture"))
		fill(shot, "Copies", "5")
		assert.Equal(t, 5, shot.InGame("Copies"))
	})
}

func TestOnlyItsWindowChangesAnEntry(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "towers", "archer")
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Select()
				assert.True(t, e.IsDisabled("Delete"))
				e.Panel("Inspector", func(inspector *editortest.Scope) {
					assert.True(t, inspector.Sees("Range"))
					assert.False(t, inspector.Sees("Upgrade"))
					inspector.Click("Range")
					assert.False(t, e.IsTyping())
				})
				towers.DoubleClick("50")
				assert.False(t, e.IsTyping(), "nor in the table")
				e.Drag(editortest.InPreview(2.5, 0), editortest.InPreview(3.5, 0))
				assert.Equal(t, 2.5, archer.InGame("Range"))

				e.Click("Go to the workbench of towers archer")
				assert.True(t, strings.HasPrefix(e.Front(), "towers archer"))
				assert.Len(t, e.Windows(), 2)
			})
			towers.Entry("cannon", func(cannon *editortest.Entry) {
				fill(cannon, "Cost", "7")
				assert.Equal(t, 7, cannon.InGame("Cost"), "others are not locked")
			})
		})
		e.Workbench("towers", "archer", func(*editortest.Entry) { e.Close() })
		assert.Len(t, e.Windows(), 1)
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				fill(archer, "Range", "4")
				assert.Equal(t, 4., archer.InGame("Range"))
			})
		})
	})
}

func TestUndoIsForTheWindowWithTheFocus(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "towers", "archer")
		e.Click("Back") // to the scene
		speed := func() (now any) {
			e.Entity("Square", func(square *editortest.Entity) {
				square.Field("Speed", func(speed *editortest.Field) { now = speed.InGame() })
			})
			return now
		}
		e.Workbench("towers", "archer", func(archer *editortest.Entry) { fill(archer, "Range", "4") })
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) { speed.Fill("3") })
		})
		e.Workbench("towers", "archer", func(archer *editortest.Entry) {
			e.Press("cmd+z")
			assert.Equal(t, 2.5, archer.InGame("Range"))
			e.Press("cmd+z")
			e.Command("Redo")
			assert.Equal(t, 4., archer.InGame("Range"))
		})
		assert.Equal(t, 3., speed(), "that is not about the archer")
		e.Command("Undo")
		assert.Equal(t, 2., speed())
		e.Workbench("towers", "archer", func(archer *editortest.Entry) {
			fill(archer, "Cost", "7")
			e.Press("cmd+w")
		})
		assert.Len(t, e.Windows(), 1)
		e.Press("cmd+z")
		e.Table("towers", func(towers *editortest.Table) { assert.Equal(t, []string{"50", "120", "10"}, towers.Column("Cost")) })
	})
}

func TestSaveFromAWindow(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "towers", "archer")
		e.Click("Back") // to the scene
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) { speed.Fill("3") })
		})
		e.Workbench("towers", "archer", func(archer *editortest.Entry) {
			archer.Field("Range", func(reach *editortest.Field) { reach.Click() })
			e.Press("cmd+a")
			e.Type("4")
			e.Press("cmd+s")
		})
		assert.Contains(t, e.Read("data/towers.toml"), "range = 4.0")
		assert.Contains(t, e.Read("scenes/main.toml"), "Speed = 3.0")

		e.Workbench("towers", "archer", func(archer *editortest.Entry) {
			fill(archer, "Range", "5")
			e.Write("data/towers.toml", strings.Replace(yard["data/towers.toml"], "cost = 50", "cost = 60", 1))
			e.Press("cmd+s")
			assert.Equal(t, "main (unsaved) – game – Gomeng", e.Front(), "it asks there")
		})
		e.Dialog("Files have changed on disk", func(question *editortest.Scope) { question.Click("Keep my edits") })
		assert.Contains(t, e.Read("data/towers.toml"), "range = 5.0")
	})
}

func TestCloseWithOtherWindows(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "towers", "archer")
		openEntry(e, "towers", "wall")
		e.Workbench("towers", "archer", func(archer *editortest.Entry) {
			archer.Field("Range", func(reach *editortest.Field) { reach.Click() })
			e.Press("cmd+a")
			e.Type("4")
		})
		e.Close()
		assert.Len(t, e.Windows(), 3)
		e.Dialog("Save your edits?", func(question *editortest.Scope) { question.Click("Save") })
		assert.True(t, e.Outside.Quit)
		assert.Contains(t, e.Read("data/towers.toml"), "range = 4.0")
		e.Close()
		assert.Len(t, e.Windows(), 1)
	})
}

func TestAWindowClosesWithItsProject(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "towers", "archer")
		e.Outside.Folder = e.OtherProject(deck)
		e.Window("main", func() { e.Command("Open Project…") })
		assert.Equal(t, []string{"main – other – Gomeng"}, e.Windows())
		openEntry(e, "cards", "wall")
		openEntry(e, "towers", "wall")
		e.Workbench("towers", "wall", func(*editortest.Entry) { assert.Equal(t, "towers wall", e.Game.Previews()) })
	})
}

func TestAWindowClosesWhenItsEntryIsGone(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "towers", "archer")
		openEntry(e, "towers", "wall")
		towers := yard["data/towers.toml"]
		e.Write("data/towers.toml", towers[:strings.Index(towers, "[[entry]]\nkey = \"wall\"")])
		assert.Equal(t, []string{"main – game – Gomeng", "towers archer – game – Gomeng"}, e.Windows())
	})
}

func TestAWindowOutlivesTheGame(t *testing.T) {
	inWorkbench(t, yard, "towers", "archer", func(t *testing.T, e *editortest.Editor, archer *editortest.Entry) {
		e.Game.Crash("it fell over")
		assert.Len(t, e.Windows(), 2)
		fill(archer, "Range", "4")
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/towers.toml"), "range = 4.0")
	})
}

func TestFollowAReferenceFromAWindow(t *testing.T) {
	inWorkbench(t, yard, "towers", "archer", func(t *testing.T, e *editortest.Editor, _ *editortest.Entry) {
		e.Click("Go to Next")
		assert.Equal(t, "main – game – Gomeng", e.Front(), "the cannon is not in this window")
		assert.True(t, e.Sees("Range"))
	})
}

func TestAWindowHasTheEntriesItChanges(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "cards", "shot")
		e.Workbench("cards", "shot", func(shot *editortest.Entry) {
			shot.List("Parts", func(parts *editortest.List) {
				parts.Row(1, func(archer *editortest.Row) { archer.Fill("Cost", "9") })
				parts.Click("Go to the selected one")
			})
			assert.True(t, strings.HasPrefix(e.Front(), "cards shot"))
			assert.True(t, e.Sees("Range"), "it is this window's now")
			e.Press("cmd+z")
			shot.List("Parts", func(parts *editortest.List) {
				assert.Equal(t, []string{"50", "120"}, parts.Column("Cost"), "undo goes to where the edit was made")
			})
		})
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Select()
				assert.True(t, e.Sees("Go to the workbench of cards shot"))
			})
		})
	})
}

func TestAListWithAnEntryOfAnotherWindow(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "towers", "archer")
		e.Table("cards", func(cards *editortest.Table) {
			cards.Entry("shot", func(shot *editortest.Entry) {
				shot.List("Parts", func(parts *editortest.List) {
					parts.DoubleClick("50")
					assert.False(t, e.IsTyping())
					parts.Row(2, func(cannon *editortest.Row) { cannon.Fill("Cost", "9") })
					assert.Equal(t, []string{"50", "9"}, parts.Column("Cost"))
				})
			})
		})
	})
}

func TestAWindowDrawsOnlyWhenThereIsSomethingNew(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "towers", "archer")
		assert.Empty(t, e.Drawing(), "nothing moves by itself")
		rests := func(window string) {
			e.Window(window, func() {
				e.Wait(time.Second) // what the click on its title began is over
				before := e.Frames()
				e.Wait(time.Second)
				assert.Equal(t, before, e.Frames(), window)
			})
		}
		rests("main")
		rests("towers archer")
		e.Workbench("towers", "archer", func(*editortest.Entry) {
			e.Click("Pause the preview")
			e.PointAt(editortest.InPreview(1, 1))
		})
		rests("towers archer")
		e.Click("Back") // to the scene
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		rests("main")
		e.PointAt("Play")
		rests("main")
		draws := func(window, why string, news func()) {
			e.Window(window, func() {
				e.Wait(time.Second)
				before := e.Frames()
				news()
				assert.Greater(t, e.Frames(), before, "%s shows %s", window, why)
			})
		}
		handle := api.PreviewHandle{Name: "Aim", Place: api.Vec3{X: 16}}
		draws("towers archer", "another picture of the preview", func() { e.Game.HasInPreviews(handle) })
		draws("main", "another picture of the scene", func() { e.Game.Reload("") })
		draws("main", "what another window changes", func() {
			e.Workbench("towers", "archer", func(archer *editortest.Entry) { fill(archer, "Range", "7") })
		})
	})
}

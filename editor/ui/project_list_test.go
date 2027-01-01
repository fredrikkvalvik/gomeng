package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// These tests are about the list of everything in the game, in the panel Project.

// inProject opens a project and goes to its list.
func inProject(t *testing.T, project editortest.Project, test func(t *testing.T, e *editortest.Editor, list *editortest.Scope)) {
	t.Helper()
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Click("Show the project")
		e.Panel("Project", func(list *editortest.Scope) { test(t, e, list) })
	})
}

func TestTheListOfTheProject(t *testing.T) {
	inProject(t, yard.With("templates/goblin.toml", quarry["templates/rock.toml"]), func(t *testing.T, e *editortest.Editor, list *editortest.Scope) {
		assert.Equal(t, []string{"Game settings", "Scenes", "  boss", "  main", "Templates", "  goblin", "Data", "  actions", "  boards", "  camps", "  cards", "  effects", "  flags", "  gates", "  kits", "  lamps", "  paints", "  raids", "  sheets", "  shots", "  tilegroups", "  towers"}, list.Tree())
		assert.True(t, list.IsSelected("main"), "that is still in the middle")
		list.Click("Search the list")
		e.Type("GOB")
		assert.Equal(t, []string{"Templates", "  goblin"}, list.Tree())
		list.Click("goblin")
		assert.Equal(t, []string{"Templates", "  goblin"}, list.Tree(), "it only shows in the middle")
		list.Click("Show its entities")
		assert.Equal(t, []string{"Rock"}, list.Tree())
		assert.Empty(t, list.Value("Search the list"))
	})
}

func TestAClickOnlyShowsAScene(t *testing.T) {
	many := yard
	for i := range 30 {
		many = many.With(paths.InGame(fmt.Sprintf("scenes/vault%d.toml", i)), yard["scenes/boss.toml"])
	}
	inProject(t, many, func(t *testing.T, e *editortest.Editor, list *editortest.Scope) {
		const enter, leave = "Show its entities", "Show the project"
		list.Click("boss")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities())
		assert.True(t, list.IsSelected("boss"))
		assert.False(t, list.Sees(leave))
		list.Click(enter)
		assert.Equal(t, []string{"Boss"}, list.Tree())

		e.Click(leave)
		list.DoubleClick("main")
		assert.True(t, list.Sees("Square"), "that goes in at once")
		e.Click(leave)
		list.Click("Scenes")
		assert.False(t, list.Sees(enter), "its row is folded away")
		list.Click("Scenes")
		assert.True(t, list.Sees(enter))

		list.Scroll("main", 5000)
		assert.False(t, list.Sees(enter), "it goes with its row")
		list.Scroll("towers", -5000)
		assert.True(t, list.Sees(enter))

		list.Scroll("main", 5000)
		list.Click("towers")
		assert.False(t, list.Sees(enter), "a table has nothing more to show")
		list.Scroll("towers", -5000)
		list.Click("main")
		assert.True(t, list.Sees(enter), "the list also stays after a table")
		e.Click("Back")
		e.Table("towers", func(*editortest.Table) {})
	})
}

func TestEscapeLeadsOut(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		inside := func() bool { return e.Sees("Show the project") }
		e.Click(editortest.At(10, 10))
		e.Press("escape")
		assert.True(t, inside(), "only in the list")

		e.Press("cmd+f")
		e.Type("squ")
		e.Press("escape")
		assert.True(t, inside(), "the first one ends the search")
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		e.Press("escape")
		assert.False(t, inside())
		e.Press("enter")
		assert.True(t, inside(), "it goes back in")
		e.Entity("Square", func(square *editortest.Entity) {
			assert.True(t, square.IsSelected(), "the scene was open all the time")
		})
	})
}

func TestATableLeavesTheProjectInView(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(*editortest.Table) {
			assert.False(t, e.Sees("Show the project"))
			e.Panel("Project", func(list *editortest.Scope) { assert.True(t, list.IsSelected("towers")) })
			e.Click("Back")
			assert.True(t, e.Sees("Show the project"))
		})
	})
}

func TestBackOverScenesAndTables(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		assert.True(t, e.IsDisabled("Back"))
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		e.Click("Show the project")
		e.DoubleClick("boss")
		e.Entity("Boss", func(boss *editortest.Entity) {
			assert.False(t, boss.IsSelected())
			boss.Select()
		})
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("wall", func(wall *editortest.Entry) { wall.Select() })
		})

		e.Click("Back")
		e.Entity("Boss", func(boss *editortest.Entity) { assert.True(t, boss.IsSelected()) })
		e.Click("Back")
		e.Entity("Square", func(square *editortest.Entity) { assert.True(t, square.IsSelected(), "each place keeps its selection") })
		assert.True(t, e.IsDisabled("Back"))
		e.Press("cmd+alt+right")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities())

		e.Click("Show the project")
		e.DoubleClick("main")
		e.Entity("Square", func(square *editortest.Entity) { assert.True(t, square.IsSelected(), "also when it is opened again") })
		assert.True(t, e.IsDisabled("Forward"), "going somewhere else ends what was ahead")
	})
}

func TestBackToASceneThatIsGone(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Show the project")
		e.Click("boss")
		e.Click("main")
		e.Remove("scenes/boss.toml")
		e.Click("Back")
		assert.Contains(t, e.Game.Entities(), "Square", "this is where it began")
	})
}

func TestDragInTheProject(t *testing.T) {
	project := yard.With("templates/goblin.toml", quarry["templates/rock.toml"]).With("scenes/global.toml", "format = 1\n")
	inProject(t, project, func(t *testing.T, e *editortest.Editor, list *editortest.Scope) {
		flat := []string{"Game settings", "Scenes", "  global", "  boss", "  main", "Templates", "  goblin", "Data", "  actions", "  boards", "  camps", "  cards", "  effects", "  flags", "  gates", "  kits", "  lamps", "  paints", "  raids", "  sheets", "  shots", "  tilegroups", "  towers"}
		require.Equal(t, flat, list.Tree())
		list.Drag("boss", "goblin")
		list.Drag("boss", "global")
		list.Drag("global", "main")
		assert.Equal(t, flat, list.Tree(), "these do not go there")

		list.Drag("boss", "main")
		assert.Equal(t, []string{"Game settings", "Scenes", "  global", "  main", "    boss"}, list.Tree()[:5])
		assert.Contains(t, e.Game.Entities(), "Square", "nothing is opened")
		list.Drag("boss", "Scenes")
		assert.Equal(t, flat, list.Tree())
		list.Click("boss")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities())
	})
}

func TestMakeUnderAnother(t *testing.T) {
	inProject(t, yard, func(t *testing.T, e *editortest.Editor, list *editortest.Scope) {
		newFrom := func(node, item, name string) {
			if e.Sees("Show the project") {
				e.Click("Show the project")
			}
			list.RightClick(node)
			e.Click(item)
			e.Press("cmd+a")
			e.Type(name)
			e.Press("enter")
		}
		newFrom("main", "New Scene", "cave.toml")
		assert.Empty(t, e.Game.Entities(), "it is open")
		newFrom("boss", "New Copy of boss", "boss 2")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities())
		newFrom("boss", "Put in a New Group", "Fights")
		assert.Equal(t, []string{"Game settings", "Scenes", "  boss 2", "  Fights", "    boss", "  main", "    cave"}, list.Tree()[:7])
	})
}

func TestDeleteAScene(t *testing.T) {
	inProject(t, yard, func(t *testing.T, e *editortest.Editor, list *editortest.Scope) {
		remove := func(node string) {
			list.RightClick(node)
			e.Click("Delete")
		}
		list.Click("boss")
		remove("boss")
		assert.NotContains(t, list.Tree(), "  boss")
		assert.Contains(t, e.Game.Entities(), "Square", "it was open, so the start scene is now")
		e.Press("cmd+z")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities(), "it is back, and open again")

		e.Click("Show the project")
		remove("main")
		assert.True(t, e.Sees("main cannot go, because it is used here:\ngame settings, Start"))
		assert.Contains(t, list.Tree(), "  main")
	})
}

func TestTheScenesOfTheGame(t *testing.T) {
	inProject(t, yard, func(t *testing.T, e *editortest.Editor, list *editortest.Scope) {
		list.RightClick("main")
		assert.True(t, e.IsDisabled("Start with This Scene"), "it does already")
		assert.True(t, e.IsDisabled("Make Global"), "a scene is one or the other")
		e.Press("escape")
		list.RightClick("boss")
		e.Click("Start with This Scene")
		list.RightClick("main")
		e.Click("Delete")
		assert.NotContains(t, list.Tree(), "  main", "nothing needs it now")

		e.Press("cmd+z")
		e.Press("cmd+z")
		e.Press("cmd+s")
		assert.Contains(t, e.Read("game.toml"), `start = "main"`)
		e.Click("Show the project")
		list.RightClick("boss")
		e.Click("Make Global")
		e.Press("cmd+s")
		assert.Contains(t, e.Read("game.toml"), `global = "boss"`)
	})
}

func TestTheSettingsOfTheGame(t *testing.T) {
	inProject(t, yard, func(t *testing.T, e *editortest.Editor, list *editortest.Scope) {
		list.Click("Game settings")
		assert.Contains(t, e.Game.Entities(), "Square", "the scene stays in the middle")
		e.Panel("Inspector", func(form *editortest.Scope) {
			assert.False(t, form.Sees("Key"))
			assert.False(t, form.Sees("PlayerFolder"), "it is only in the file")
			assert.Equal(t, "main", form.Value("Start"))
			assert.Equal(t, "None", form.Value("Global"))
			assert.False(t, form.Sees("It is empty"), "that one is optional")
			form.Fill("Title", "Yard")
			form.Click("Start")
		})
		e.Dialog("Choose Start", func(choose *editortest.Scope) { choose.Click("boss") })
		e.Press("cmd+s")
		assert.Equal(t, "format = 1\ntitle = \"Yard\"\nstart = \"boss\"\n", e.Read("game.toml"))
		e.Press("cmd+z")
		e.Press("cmd+z")
		e.Press("cmd+s")
		assert.Equal(t, "format = 1\ntitle = \"Test\"\nstart = \"main\"\n", e.Read("game.toml"))
	})
}

func TestMakeNoTemplateAfterAll(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		nothingMade := func() {
			e.Panel("Project", func(list *editortest.Scope) { assert.NotContains(t, list.Tree(), "Templates") })
		}
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		e.Click("Make a template of it")
		e.Press("escape")
		assert.True(t, e.Sees("Show the project"), "back to where the user was")

		e.Click("Show the project")
		e.Choose("New", "New Template")
		e.Press("escape")
		nothingMade()
		e.Choose("New", "New Template")
		e.Click("boss")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities(), "without a name, nothing is made")
		nothingMade()
	})
}

func TestMakeATemplateOfAnEntity(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Select()
			e.Click("Make a template of it")
			e.Panel("Project", func(list *editortest.Scope) {
				assert.Equal(t, "square", list.Value("Name"), "it begins with the entity's name")
			})
			e.Press("cmd+a")
			e.Type("tower")
			e.Press("enter")
		})
		assert.Contains(t, e.Read("templates/tower.toml"), "Walker")
		assert.True(t, e.Sees("Show the project"), "the scene stays")
		e.Entities(editortest.With("Walker"), func(all []*editortest.Entity) { assert.Len(t, all, 1) })
	})
}

func TestGoToAFile(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Bottom panel")
		assert.False(t, e.Sees("Search for a file"))
		e.Press("cmd+p")
		e.Type("grey")
		e.Press("enter")
		e.Panel("Files", func(files *editortest.Scope) {
			assert.True(t, files.Sees("assets/rocks"))
			assert.True(t, files.Sees("grey.png"))
			assert.False(t, files.Sees("box.png"))
		})
	})
}

func TestFindShowsTheList(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Left panel")
		assert.False(t, e.Sees("Search the list"))
		e.Press("cmd+f")
		assert.Equal(t, "Search the list", e.Focus())
	})
}

func TestViewsSwapPanels(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		e.Panel("Project", func(left *editortest.Scope) { left.Choose("Project", "Inspector") })
		e.Entity("Square", func(square *editortest.Entity) { assert.True(t, square.IsSelected()) })
		e.Click("Left panel")
		assert.False(t, e.Sees("Speed"), "the inspector is on the left now")
		assert.True(t, e.Sees("Search the list"), "and the project on the right")

		e.Panel("Files", func(files *editortest.Scope) { files.Choose("Files", "Log") })
		assert.True(t, e.Sees("Only problems"))
		assert.False(t, e.Sees("Search for a file"))
	})
}

// A table in a panel and what is in the middle are used side by side.
func TestATableInAPanel(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		key := func() (key string) {
			e.Panel("Inspector", func(form *editortest.Scope) { key = form.Value("Key") })
			return key
		}
		e.Panel("Files", func(files *editortest.Scope) { files.Choose("Files", "towers") })
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("wall", func(wall *editortest.Entry) { wall.Select() })
			assert.Equal(t, "wall", key(), "the inspector shows what was clicked last")
			assert.True(t, e.Game.IsWatched())
			e.Entity("Square", func(square *editortest.Entity) { square.Select() })
			assert.Equal(t, "2", e.Value("Speed"))
			towers.Click("Duplicate")
			assert.Equal(t, "wall-2", key(), "it was still selected, and the button is about its own table")

			// Another table can be in the middle. This one opens where it is.
			e.Table("cards", func(*editortest.Table) { assert.False(t, e.Game.IsWatched()) })
			e.Press("cmd+p")
			e.Type("archer")
			e.Press("enter")
			assert.Equal(t, "archer", key())
			e.Panel("cards", func(*editortest.Scope) {})
			towers.Choose("towers", "cards")
		})
		e.Panel("cards", func(cards *editortest.Scope) { assert.True(t, cards.Sees("shot"), "it has moved") })
		assert.True(t, e.Game.IsWatched())
	})
}

func TestOpenAnotherProject(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		other := e.OtherProject(quarry)
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) { speed.Fill("3") })
		})
		e.Press("cmd+o")
		assert.False(t, e.Sees("Save your edits?"), "no folder was chosen")
		e.Outside.Folder = other
		e.Press("cmd+o")
		e.Dialog("Save your edits?", func(question *editortest.Scope) { question.Click("Cancel") })
		assert.Contains(t, e.Game.Entities(), "Square")
		e.Press("cmd+o")
		e.Dialog("Save your edits?", func(question *editortest.Scope) {
			assert.Contains(t, e.Read("scenes/main.toml"), "Speed = 2.0", "nothing is saved")
			question.Click("Don't save")
		})
		assert.Equal(t, []string{"Rock", "Rock", "Rock"}, e.Game.Entities())
	})
}

func TestStartPage(t *testing.T) {
	editortest.Run(t, nil, func(t *testing.T, e *editortest.Editor) {
		e.Press("cmd+n")
		assert.True(t, e.Sees("open a project first"))
		e.Outside.Folder = e.OtherProject(editortest.Project{"notes.txt": "hello"})
		e.Click("Open Project…")
		assert.True(t, e.Sees("is not a game"))
		assert.True(t, e.Sees("New Project…"))

		e.Outside.Folder = e.OtherProject(yard)
		e.Click("Open Project…")
		assert.False(t, e.Sees("New Project…"))
		assert.False(t, e.Sees("is not a game"))
		e.Press("cmd+n")
		assert.Len(t, e.Game.Entities(), 4)
	})
}

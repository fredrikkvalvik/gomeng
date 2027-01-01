package ui_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/editor/ui"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// threes is yard with groups in the project, lists that have a middle, and a tower and a template that nothing uses.
var threes = yard.With("data/cards.toml", `format = 1

[[entry]]
key = "shot"
next = "wall"
levels = [{ damage = 1 }, { damage = 2 }, { damage = 3 }]
parts = ["archer", "cannon", "wall"]
`).With("data/towers.toml", `format = 1

[[entry]]
key = "archer"

[[entry]]
key = "lone"

[[entry]]
key = "cannon"

[[entry]]
key = "wall"
`).With("templates/rock.toml", quarry["templates/rock.toml"]).
	With(".gomeng/editor.toml", "[scenes]\nboss = \"Fights\"\n\n[templates]\nrock = \"Stones\"\n")

// inMenuOf picks a command in the menu of a thing in threes, by the kind of it.
var inMenuOf = map[string]func(e *editortest.Editor, label string){
	"window": func(e *editortest.Editor, label string) { e.Command(label) },
	"entity": func(e *editortest.Editor, label string) {
		e.Entity("Square", func(square *editortest.Entity) { square.Choose(label) })
	},
	"entry": func(e *editortest.Editor, label string) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("lone", func(lone *editortest.Entry) { lone.Choose(label) })
		})
	},
	"row":       func(e *editortest.Editor, label string) { pickInList(e, "Levels", label) },
	"reference": func(e *editortest.Editor, label string) { pickInList(e, "Parts", label) },
	"field": func(e *editortest.Editor, label string) {
		e.Table("cards", func(cards *editortest.Table) {
			cards.Entry("shot", func(shot *editortest.Entry) {
				shot.Field("Next", func(next *editortest.Field) { next.Pick(label) })
			})
		})
	},
	"table":     func(e *editortest.Editor, label string) { pickInProject(e, "towers", label) },
	"scene":     func(e *editortest.Editor, label string) { pickInProject(e, "boss", label) },
	"scenes":    func(e *editortest.Editor, label string) { pickInProject(e, "Fights", label) },
	"template":  func(e *editortest.Editor, label string) { pickInProject(e, "rock", label) },
	"templates": func(e *editortest.Editor, label string) { pickInProject(e, "Stones", label) },
	"project":   func(e *editortest.Editor, label string) { showProject(e); e.Choose("New", label) },
	"file": func(e *editortest.Editor, label string) {
		e.Panel("Files", func(files *editortest.Scope) {
			files.Choose("Kind of file", "Images")
			files.RightClick("box.png")
		})
		e.Click(label)
	},
}

func showProject(e *editortest.Editor) {
	if e.Sees("Show the project") {
		e.Click("Show the project")
	}
}

func pickInProject(e *editortest.Editor, node, label string) {
	showProject(e)
	e.Panel("Project", func(list *editortest.Scope) { list.RightClick(node) })
	e.Click(label)
}

func pickInList(e *editortest.Editor, list, label string) {
	e.Table("cards", func(cards *editortest.Table) {
		cards.Entry("shot", func(shot *editortest.Entry) {
			shot.List(list, func(list *editortest.List) {
				list.Row(2, func(row *editortest.Row) { row.Pick(label) })
			})
		})
	})
}

// scenesAndData returns the files of a project that commands can change.
func scenesAndData(t *testing.T, e *editortest.Editor) map[paths.InGame]string {
	t.Helper()
	files := map[paths.InGame]string{"game.toml": e.Read("game.toml")}
	for _, folder := range []paths.InGame{"scenes", "templates", "data"} {
		names, err := filepath.Glob(filepath.Join(folder.OnDisk(e.Dir), "*"))
		require.NoError(t, err)
		for _, name := range names {
			file := paths.NewInGame(filepath.Base(name)).In(folder)
			files[file] = e.Read(file)
		}
	}
	return files
}

// Every command either changes nothing before the user has answered it, or is one step for Undo.
func TestUndoTakesBackEveryCommand(t *testing.T) {
	for kind, commands := range ui.CommandsOfMain() {
		require.Contains(t, inMenuOf, kind)
		for _, c := range commands {
			t.Run(kind+"/"+c.ID, func(t *testing.T) {
				editortest.Run(t, threes, func(t *testing.T, e *editortest.Editor) {
					in := inMenuOf[kind]
					if c.Stays || kind == "window" || slices.Contains([]string{"go", "uses", "workbench"}, c.ID) {
						before := scenesAndData(t, e)
						in(e, c.Label)
						assert.Equal(t, before, scenesAndData(t, e))
						return
					}
					save := func() map[paths.InGame]string {
						e.Command("Save")
						return scenesAndData(t, e)
					}
					do := func() {
						in(e, c.Label)
						if e.IsTyping() {
							e.Type("renamed")
							e.Press("enter")
						}
					}
					do()
					save() // the editor can write a file with other spaces than it had
					e.Command("Undo")
					before := save()
					do()
					assert.NotEqual(t, before, save())
					e.Command("Undo")
					assert.Equal(t, before, save())
				})
			})
		}
	}
}

// onEachSystem runs a test with the keys of each system. main is what its menus call the main key.
func onEachSystem(t *testing.T, project editortest.Project, test func(t *testing.T, e *editortest.Editor, main string)) {
	t.Helper()
	for system, main := range map[string]string{"darwin": "⌘", "windows": "Ctrl+", "linux": "Ctrl+"} {
		t.Run(system, func(t *testing.T) {
			editortest.RunOn(t, system, project, func(t *testing.T, e *editortest.Editor) { test(t, e, main) })
		})
	}
}

func TestMenusShowShortcuts(t *testing.T) {
	onEachSystem(t, yard, func(t *testing.T, e *editortest.Editor, main string) {
		e.RightClick("Square")
		assert.Equal(t, main+"D", e.Shortcut("Duplicate"))
		assert.Equal(t, map[string]string{"⌘": "⌫", "Ctrl+": "Backspace"}[main], e.Shortcut("Delete"))
		assert.Empty(t, e.Shortcut("Make Template"))
	})
}

// What has the focus is what a shortcut is about.
func TestShortcutsInTheProject(t *testing.T) {
	onEachSystem(t, threes, func(t *testing.T, e *editortest.Editor, _ string) {
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		e.Click("Show the project")
		e.Panel("Project", func(list *editortest.Scope) {
			e.Press("up")
			e.Press("cmd+d")
			e.Type("copy")
			e.Press("escape")
			assert.Len(t, e.Game.Entities(), 3, "the entity that is selected inside the scene is not meant")

			list.Click("rock")
			e.Press("backspace")
			assert.NotContains(t, list.Tree(), "    rock")

			list.Click("towers")
			e.Press("cmd+n")
		})
		e.Table("towers", func(towers *editortest.Table) { assert.Len(t, towers.InGame(), 5) })
		e.Press("cmd+n")
		e.Table("towers", func(towers *editortest.Table) { assert.Len(t, towers.InGame(), 6, "its table has the focus") })
	})
}

func TestPlainKeysAreForTextsFirst(t *testing.T) {
	onEachSystem(t, yard, func(t *testing.T, e *editortest.Editor, _ string) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Select()
			e.Click("Search the list")
			e.Type("Squ")
			e.Press("backspace")
			e.Press("cmd+backspace")
			assert.Contains(t, e.Game.Entities(), "Square")
			square.Select()
			e.Press("backspace")
			assert.NotContains(t, e.Game.Entities(), "Square")
		})
	})
}

func TestTheMenuOfACard(t *testing.T) {
	editortest.Run(t, animated.With("templates/rock.toml", quarry["templates/rock.toml"]), func(t *testing.T, e *editortest.Editor) {
		e.Panel("Files", func(files *editortest.Scope) {
			files.Choose("Kind of file", "Templates")
			files.RightClick("rock")
			e.Click("Delete")
			assert.False(t, files.Sees("rock"))

			files.Choose("Kind of file", "Sheets")
			files.RightClick("hero")
			e.Click("Duplicate")
			assert.True(t, files.Sees("hero-2"))

			files.RightClick("hero-2")
			e.Click("Rename")
			e.Press("cmd+a")
			e.Type("villain")
			e.Press("enter")
			assert.True(t, files.Sees("villain"))

			files.Choose("Kind of file", "Images")
			files.RightClick(editortest.Beside("Search for a file", 20, 60))
			assert.False(t, e.Sees("Rename"))
		})
		e.Click("Back")
		assert.True(t, e.Sees("Show the project"))
	})
}

func TestRenameAnEntity(t *testing.T) {
	onEachSystem(t, threes, func(t *testing.T, e *editortest.Editor, _ string) {
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		e.Press("cmd+r")
		e.Panel("Project", func(list *editortest.Scope) { assert.Equal(t, "Square", list.Value("Name")) })
		e.Type("Box")
		e.Press("enter")
		assert.Contains(t, e.Game.Entities(), "Box")
		e.Press("cmd+d")
		assert.Len(t, e.Game.Entities(), 4, "the list has the focus again")
		e.Command("Undo")

		e.Entity("Box", func(box *editortest.Entity) { box.Choose("Rename") })
		e.Type("Crate")
		e.Press("escape")
		assert.Contains(t, e.Game.Entities(), "Box")

		e.Command("Rename")
		e.Type("Crate")
		e.Click("Other")
		assert.Contains(t, e.Game.Entities(), "Crate", "going on to something else is enough")
	})
}

func TestWhatIsTypedInTheTreeIsSaved(t *testing.T) {
	editortest.Run(t, threes, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) { square.Choose("Rename") })
		e.Type("Box")
		e.Command("Save")
		assert.Contains(t, e.Read("scenes/main.toml"), `"Box"`)

		e.Entity("Box", func(box *editortest.Entity) { box.Choose("Rename") })
		e.Type("Crate")
		e.Close()
		assert.False(t, e.Outside.Quit)
		e.Dialog("Save your edits?", func(question *editortest.Scope) { question.Click("Save") })
		assert.Contains(t, e.Read("scenes/main.toml"), `"Crate"`)
	})
}

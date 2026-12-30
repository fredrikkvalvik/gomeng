package ui_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/editor/ui"
)

// threes is yard with lists that have a middle, and towers that nothing uses.
var threes = yard.With("data/cards.toml", `format = 1

[[entry]]
key = "shot"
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
`)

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
func scenesAndData(t *testing.T, e *editortest.Editor) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, folder := range []string{"scenes", "templates", "data"} {
		names, err := filepath.Glob(filepath.Join(e.Dir, folder, "*"))
		require.NoError(t, err)
		for _, name := range names {
			files[folder+"/"+filepath.Base(name)] = e.Read(folder + "/" + filepath.Base(name))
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
					if c.Stays || kind == "window" || c.ID == "go" {
						before := scenesAndData(t, e)
						in(e, c.Label)
						assert.Equal(t, before, scenesAndData(t, e))
						return
					}
					save := func() map[string]string {
						e.Command("Save")
						return scenesAndData(t, e)
					}
					in(e, "Duplicate")
					save() // the editor can write a file with other spaces than it had
					e.Command("Undo")
					before := save()
					in(e, c.Label)
					if e.IsTyping() {
						e.Type("renamed")
						e.Press("enter")
					}
					assert.NotEqual(t, before, save())
					e.Command("Undo")
					assert.Equal(t, before, save())
				})
			})
		}
	}
}

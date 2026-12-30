package ui_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

// These tests are about scripts that the editor makes.

// studio is yard with a package of scripts, and a file for what noted opens.
var studio = yard.With("scripts/scripts.go", "package scripts\n").With("opened.txt", "")

const nameOfScript = "Name of the new script"

// withCodeEditor runs a test in studio when the user has chosen a command that opens code.
func withCodeEditor(t *testing.T, test func(t *testing.T, e *editortest.Editor)) {
	t.Helper()
	editortest.Run(t, studio, func(t *testing.T, e *editortest.Editor) {
		e.Press("cmd+,")
		e.Dialog("Settings", func(settings *editortest.Scope) {
			settings.Fill("Command that opens scripts", noted)
			settings.Click("Save")
		})
		test(t, e)
	})
}

// makeScript lets the user make a script for an entity.
func makeScript(e *editortest.Editor, entity *editortest.Entity, name string) {
	entity.Select()
	e.Choose("Add component", "New Script…")
	e.Type(name)
	e.Press("enter")
}

func TestMakeAScript(t *testing.T) {
	withCodeEditor(t, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			makeScript(e, other, "big bird")
			assert.False(t, e.Sees(nameOfScript))
			assert.Contains(t, e.Read("scripts/bigbird.go"), "type BigBird struct")
			assert.Equal(t, "10\n", e.Read("opened.txt"), "it opens where the type is")
			assert.Equal(t, []string{"Sprite"}, other.Components(), "the game does not have it yet")

			e.Game.Reload("")
			assert.Equal(t, []string{"Sprite", "BigBird"}, other.Components())
			assert.True(t, e.Sees("Script: BigBird"))
			assert.Contains(t, e.Choices("Add component"), "Script: BigBird")

			e.Press("cmd+z")
			assert.Equal(t, []string{"Sprite"}, other.Components(), "it was one step")
			assert.Contains(t, e.Read("scripts/bigbird.go"), "BigBird", "the file stays")
			e.Game.Reload("")
			assert.Equal(t, []string{"Sprite"}, other.Components())
			e.Press("cmd+shift+z")
			assert.Equal(t, []string{"Sprite", "BigBird"}, other.Components())
		})
	})
}

func TestMakeAScriptBeforeThereIsACodeEditor(t *testing.T) {
	editortest.Run(t, studio, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			makeScript(e, other, "Bird")
			e.Game.Reload("")
			assert.Equal(t, []string{"Sprite", "Bird"}, other.Components(), "whatever the answer is")
			e.Dialog("Settings", func(settings *editortest.Scope) {
				settings.Fill("Command that opens scripts", noted)
				settings.Click("Save")
			})
			assert.Equal(t, "10\n", e.Read("opened.txt"))
		})
	})
}

func TestNamesThatAScriptCannotHave(t *testing.T) {
	withCodeEditor(t, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			makeScript(e, other, "2 birds")
			assert.True(t, e.Sees("cannot be the name of a script"))
			assert.Equal(t, "2 birds", e.Value(nameOfScript), "to correct it")
			e.Press("cmd+a")
			e.Type("Scripts")
			e.Press("enter")
			assert.True(t, e.Sees("there is a file "+filepath.Join("scripts", "scripts.go")+" already"))
			assert.Equal(t, "package scripts\n", e.Read("scripts/scripts.go"))
			e.Press("cmd+a")
			e.Type("walker")
			e.Press("enter")
			assert.True(t, e.Sees("there is a script Walker already"), "the game has it from elsewhere")
			e.Press("escape")
			assert.False(t, e.Sees("already"))
			assert.False(t, e.Sees(nameOfScript))
			assert.True(t, e.Sees("Add component"))

			makeScript(e, other, "")
			assert.False(t, e.Sees(nameOfScript), "without a name, nothing is made")
			assert.Empty(t, e.Read("opened.txt"))
		})
	})
}

func TestTheNameIsForOneEntity(t *testing.T) {
	withCodeEditor(t, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			other.Select()
			e.Choose("Add component", "New Script…")
			e.Type("Bird")
		})
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		assert.False(t, e.Sees(nameOfScript))
		assert.True(t, e.Sees("Add component"))
		e.Game.Reload("")
		assert.NotContains(t, e.Choices("Add component"), "Script: Bird")
	})
}

func TestANewScriptWhileAnotherHasAMistake(t *testing.T) {
	withCodeEditor(t, func(t *testing.T, e *editortest.Editor) {
		const mistake = "scripts/walker.go:3:1: syntax error"
		e.Entity("Other", func(other *editortest.Entity) {
			makeScript(e, other, "Bird")
			e.Game.Reload(mistake)
			assert.True(t, e.Sees("syntax error"))
			assert.Contains(t, e.Read("scripts/bird.go"), "Bird")
			makeScript(e, other, "Fish") // now it is known already
			assert.Contains(t, e.Read("scripts/fish.go"), "Fish")

			e.Game.Reload("")
			assert.False(t, e.Sees("syntax error"))
			assert.Equal(t, []string{"Sprite"}, other.Components(), "nothing comes by itself any more")
			e.Choose("Add component", "Script: Bird")
			assert.Equal(t, []string{"Sprite", "Bird"}, other.Components())
		})
	})
}

func TestGoOnWhileANewScriptLoads(t *testing.T) {
	withCodeEditor(t, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			e.Entity("Square", func(square *editortest.Entity) {
				makeScript(e, other, "Bird")
				square.Select()
				e.Game.Reload("")
				assert.Equal(t, []string{"Sprite", "Bird"}, other.Components(), "it goes where the user wanted it")
				assert.Equal(t, []string{"Sprite", "Walker"}, square.Components())

				makeScript(e, other, "Fish")
				e.Wait(time.Minute)
				e.Game.Reload("")
				assert.Equal(t, []string{"Sprite", "Bird"}, other.Components(), "nobody waits for it now")
			})
		})
	})
}

func TestLeaveWhileANewScriptLoads(t *testing.T) {
	withCodeEditor(t, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) { makeScript(e, other, "Bird") })
		e.Click("Show the project")
		e.Click("boss")
		e.Game.Reload("")
		e.Entity("Boss", func(boss *editortest.Entity) { assert.Empty(t, boss.Components()) })
		e.Click("Show the project")
		e.Click("main")
		e.Entity("Other", func(other *editortest.Entity) {
			assert.Equal(t, []string{"Sprite"}, other.Components())
			makeScript(e, other, "Fish")
			e.Entity("Other", func(*editortest.Entity) { e.Press("delete") })
		})
		assert.NotContains(t, e.Game.Entities(), "Other")
		e.Game.Reload("")
		assert.Equal(t, []string{"Square"}, e.Game.Entities())
		assert.False(t, e.Sees("no entity"), "it is no mistake")
	})
}

func TestMakeAScriptWithoutAGame(t *testing.T) {
	withCodeEditor(t, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			other.Select()
			e.Game.Crash("oops")
			makeScript(e, other, "Bird")
			assert.True(t, e.Sees("Script: Bird"), "the next game has it")
			e.Click("Run the game again")
			assert.Equal(t, []string{"Sprite", "Bird"}, other.Components())
		})
	})
}

func TestNoNewScriptForAPlacedTemplate(t *testing.T) {
	editortest.Run(t, quarry, func(t *testing.T, e *editortest.Editor) {
		e.Entities(editortest.Named("Rock"), func(rocks []*editortest.Entity) {
			rocks[0].Select()
			assert.False(t, e.Sees("Add component"))
			assert.False(t, e.Sees(nameOfScript))
		})
	})
}

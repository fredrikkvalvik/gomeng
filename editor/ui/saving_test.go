package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func TestCloseWithUnsavedEdits(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) { speed.Fill("3") })
		})

		e.Close()
		e.Dialog("Save your edits?", func(question *editortest.Scope) {
			e.Press("cmd+d")
			assert.NotContains(t, e.Game.Entities(), "Square copy", "a question is open")
			question.Click("Cancel")
		})
		assert.False(t, e.Outside.Quit)

		e.Close()
		e.Dialog("Save your edits?", func(question *editortest.Scope) { question.Click("Save") })
		assert.True(t, e.Outside.Quit)
		assert.Contains(t, e.Read("scenes/main.toml"), "Speed = 3.0")
	})
}

func TestSaveOverAFileThatChanged(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) { speed.Fill("3") })
		})
		e.Write("scenes/main.toml", yard["scenes/boss.toml"])
		e.Press("cmd+s")
		e.Dialog("Files have changed on disk", func(question *editortest.Scope) {
			assert.Contains(t, e.Read("scenes/main.toml"), "Boss")
			question.Click("Keep my edits")
		})
		assert.Contains(t, e.Read("scenes/main.toml"), "Speed = 3.0")
		assert.False(t, e.Outside.Quit)
	})
}

func TestCloseOverAFileThatChanged(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) { speed.Fill("3") })
		})
		e.Write("scenes/main.toml", yard["scenes/boss.toml"])
		e.Close()
		e.Dialog("Save your edits?", func(question *editortest.Scope) { question.Click("Save") })
		assert.False(t, e.Outside.Quit)
		e.Dialog("Files have changed on disk", func(question *editortest.Scope) { question.Click("Keep my edits") })
		assert.True(t, e.Outside.Quit, "it goes on with what the user wanted")
	})
}

func TestCloseWhileTyping(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Click()
				e.Type("x")
				e.Close()
				assert.False(t, e.Outside.Quit)
				assert.True(t, e.Sees("Speed must be a number"))

				speed.Click()
				e.Press("cmd+a")
				e.Type("3.5")
				e.Close()
				assert.Equal(t, 3.5, speed.InGame())
				e.Dialog("Save your edits?", func(question *editortest.Scope) { question.Click("Don't save") })
				assert.True(t, e.Outside.Quit)
			})
		})
	})
}

func TestLoadAFileThatChanged(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) { speed.Fill("3") })
		})
		e.Write("scenes/main.toml", yard["scenes/boss.toml"])
		e.Press("cmd+s")
		e.Dialog("Files have changed on disk", func(question *editortest.Scope) { question.Click("Load from disk") })
		assert.Equal(t, []string{"Boss"}, e.Game.Entities())
	})
}

func TestABuildThatFails(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Game.Rebuild("scripts/walker.go:7: undefined: speed")
		assert.True(t, e.Sees("undefined: speed"))

		e.Game.Rebuild("")
		assert.Equal(t, 2, e.Game.Runs())
		assert.False(t, e.Sees("undefined: speed"))
	})
}

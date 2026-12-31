package ui_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

// These tests are about the log and about code, which opens with a command of the user.

func TestTheLog(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Game.Log(slog.LevelInfo, "hello")
		e.Game.Log(slog.LevelWarn, "careful")
		assert.False(t, e.Sees("Log: 1 error"))
		e.Game.Log(slog.LevelError, "broken")
		e.Click("Log: 1 error")
		e.Panel("Log", func(log *editortest.Scope) {
			assert.True(t, log.Sees("hello"))
			log.Click("Only problems")
			assert.False(t, log.Sees("hello"))
			assert.True(t, log.Sees("careful"))
			assert.True(t, log.Sees("broken"))
			log.Click("Clear the log")
			assert.False(t, log.Sees("broken"))
			log.Click("Hide this panel")
		})
		e.Click("Log")
		assert.True(t, e.Sees("Only problems"))
	})
}

const walkerCode = `package scripts

type Walker struct{}

func (w *Walker) ScriptName() string { return "Walker" }
`

// noted is a command that writes the line it opens to a file of the project.
const noted = `sh -c "echo {line} >> {project}/opened.txt"`

func TestOpenAScript(t *testing.T) {
	editortest.Run(t, yard.With("scripts/walker.go", walkerCode).With("opened.txt", ""), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		e.Click("Open the code of Walker")
		e.Dialog("Settings", func(settings *editortest.Scope) {
			settings.Fill("Command that opens scripts", "sh -c false")
			settings.Click("Try It")
			assert.True(t, settings.Sees("the command that opens code failed"))
			settings.Fill("Command that opens scripts", noted)
			settings.Click("Try It")
			assert.False(t, settings.Sees("failed"))
			assert.Equal(t, "3\n", e.Read("opened.txt"))
			settings.Click("Cancel")
		})
		e.Click("Open the code of Walker")
		e.Dialog("Settings", func(settings *editortest.Scope) {
			assert.Empty(t, settings.Value("Command that opens scripts"), "trying is not saving")
			settings.Fill("Command that opens scripts", noted)
			settings.Click("Save")
		})
		assert.Equal(t, "3\n3\n", e.Read("opened.txt"), "what the user wanted at first")

		e.DoubleClick("Script: Walker")
		assert.True(t, e.Sees("Speed"), "it stays as it was")
		assert.Equal(t, "3\n3\n3\n", e.Read("opened.txt"))
		e.Click("Script: Walker")
		assert.False(t, e.Sees("Speed"), "one click folds")
		e.Wait(time.Second)
		e.Click("Script: Walker")
		e.Wait(time.Second)
		assert.Equal(t, "3\n3\n3\n", e.Read("opened.txt"))
		e.DoubleClick("Script: Walker")
		assert.True(t, e.Sees("Speed"), "it stays as it was")
		assert.Equal(t, "3\n3\n3\n3\n", e.Read("opened.txt"))
	})
}

func TestOpenTheCodeOfAnError(t *testing.T) {
	editortest.Run(t, yard.With("scripts/walker.go", walkerCode).With("opened.txt", ""), func(t *testing.T, e *editortest.Editor) {
		e.Press("cmd+,")
		e.Dialog("Settings", func(settings *editortest.Scope) {
			settings.Fill("Command that opens scripts", noted)
			settings.Click("Save")
		})
		assert.Empty(t, e.Read("opened.txt"))
		e.Game.Rebuild("scripts/walker.go:42:14: syntax error")
		e.Click("Open the code")
		assert.Equal(t, "42\n", e.Read("opened.txt"))
	})
}

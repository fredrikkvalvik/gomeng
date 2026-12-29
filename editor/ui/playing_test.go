package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func TestPlayAndPause(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Play")
		assert.True(t, e.Game.Playing())
		e.Click("Pause")
		assert.False(t, e.Game.Playing())
	})
}

func TestStopAndRun(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		assert.False(t, e.Sees("Run the game again"), "it runs already")
		e.Click("Play")
		e.Click("Stop")
		assert.False(t, e.Game.Playing(), "it is back at the start")

		e.Game.Crash("out of memory")
		assert.True(t, e.Sees("out of memory"))
		assert.True(t, e.IsDisabled("Play"))
		assert.True(t, e.IsDisabled("Stop"))
		e.Click("Run the game again")
		assert.Equal(t, 2, e.Game.Runs())
		assert.False(t, e.IsDisabled("Play"))
		assert.False(t, e.Sees("out of memory"))
	})
}

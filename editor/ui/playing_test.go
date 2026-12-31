package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestPlayAndPause(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Play")
		assert.True(t, e.Game.Playing())
		e.Click("Pause")
		assert.False(t, e.Game.Playing())
	})
}

func TestTheSceneStandsStillWithoutTheFocus(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			sends := func(does func()) bool {
				before := e.Game.Pictures()
				does()
				return e.Game.Pictures() > before
			}
			x := 100.0
			moves := func() { x++; square.GoTo(api.Vec2{X: x, Y: 100}) }

			square.Select()
			e.Click("Play")
			assert.True(t, sends(moves))
			e.Elsewhere(func() {
				assert.False(t, sends(moves))
				square.Field("Position X", func(field *editortest.Field) { assert.Equal(t, "102", field.Value()) })
				assert.True(t, sends(e.Game.CloseWindow), "it stands where it is now")
			})
			e.Click("Play")
			e.Elsewhere(func() { assert.False(t, sends(moves)) })
			assert.True(t, sends(moves))
			e.Elsewhere(func() {
				assert.True(t, sends(func() { e.Window("main", func() {}) }), "a fresh one at once")
			})
		})
	})
}

func TestANewVersionWithoutTheFocus(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Play")
		e.Elsewhere(func() {
			e.Game.Rebuild("")
			assert.Equal(t, 2, e.Game.Runs())
			assert.True(t, e.Game.Playing())
			before := e.Game.Pictures()
			assert.Positive(t, before)
			e.Game.GoTo("boss")
			assert.Equal(t, before, e.Game.Pictures())
		})
	})
}

func TestTheSceneMovesWhileAnotherWindowOfTheEditorHasTheFocus(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "towers", "archer")
		e.Click("Back") // to the scene
		assert.True(t, e.Game.IsWatched())
		e.Click("Play")
		e.Window("towers archer", func() {
			before := e.Game.Pictures()
			e.Game.GoTo("boss")
			assert.Greater(t, e.Game.Pictures(), before)
			e.Elsewhere(func() {
				before := e.Game.Pictures()
				e.Game.GoTo("main")
				assert.Equal(t, before, e.Game.Pictures())
			})
		})
	})
}

func TestUpdateWhileNotFocused(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		moves := func() bool {
			before := e.Game.Pictures()
			e.Game.GoTo("boss")
			return e.Game.Pictures() > before
		}
		e.Click("Play")
		for _, want := range []string{"off", "on", "off"} {
			e.Command("Settings…")
			e.Dialog("Settings", func(settings *editortest.Scope) {
				if settings.Value("Update while not focused") != want {
					settings.Click("Update while not focused")
				}
				settings.Click("Save")
			})
			assert.False(t, e.Game.StandsStill())
			e.Elsewhere(func() {
				assert.Equal(t, want == "off", e.Game.StandsStill())
				assert.Equal(t, want == "on", moves())
			})
		}
	})
}

func TestAPreviewKeepsItsPauseButton(t *testing.T) {
	inWorkbench(t, yard, "towers", "archer", func(t *testing.T, e *editortest.Editor, _ *editortest.Entry) {
		e.Elsewhere(func() {
			assert.True(t, e.Game.StandsStill())
			assert.Equal(t, 1.0, e.Game.Preview().Speed)
		})
		assert.False(t, e.Game.StandsStill())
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

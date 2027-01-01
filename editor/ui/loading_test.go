package ui_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

// openSlowly opens the yard from the start page, with a build that takes 12 seconds and a start
// that takes 3.
func openSlowly(e *editortest.Editor) {
	e.Outside.Folder = e.OtherProject(yard)
	e.Outside.BuildTakes, e.Outside.StartTakes = 12*time.Second, 3*time.Second
	e.Click("Open Project…")
}

func TestWaitingForTheFirstPicture(t *testing.T) {
	editortest.Run(t, nil, func(t *testing.T, e *editortest.Editor) {
		openSlowly(e) // the click takes half a second too
		e.Wait(5 * time.Second)
		assert.True(t, e.Sees("Building the game… 5 s"))
		e.Wait(time.Second)
		assert.True(t, e.Sees("Building the game… 6 s"))

		e.Wait(7 * time.Second)
		assert.True(t, e.Sees("Starting the game… 1 s"), "every step has a time of its own")

		e.Wait(3 * time.Second)
		assert.Equal(t, 1, e.Game.Runs())
		assert.False(t, e.Sees("Starting the game…"))
		assert.Empty(t, e.Drawing(), "nothing moves by itself")
		before := e.Frames()
		e.Wait(5 * time.Second)
		assert.Equal(t, before, e.Frames(), "nothing counts any more")
	})
}

func TestNoGameToShow(t *testing.T) {
	editortest.Run(t, nil, func(t *testing.T, e *editortest.Editor) {
		e.Outside.GoFails = "scripts/walker.go:7: undefined: speed"
		openSlowly(e)
		e.Wait(13 * time.Second)
		assert.True(t, e.Sees("undefined: speed"))
		// This fails if there are two, so the strip at the bottom does not say it as well.
		assert.False(t, e.IsDisabled("Open the code"))
		assert.Empty(t, e.Drawing(), "nothing moves by itself")

		e.Click("Try Again")
		assert.False(t, e.Sees("undefined: speed"))
		assert.True(t, e.Sees("Building the game… 0 s"))
		e.Wait(13 * time.Second)
		assert.True(t, e.Sees("undefined: speed"))

		e.Outside.GoFails = ""
		e.Click("Try Again")
		e.Wait(16 * time.Second)
		assert.Equal(t, 1, e.Game.Runs())
		assert.False(t, e.Sees("Try Again"))
	})
}

func TestNoGameBehindATable(t *testing.T) {
	editortest.Run(t, nil, func(t *testing.T, e *editortest.Editor) {
		e.Outside.GoFails = "scripts/walker.go:7: undefined: speed"
		openSlowly(e)
		e.Click("towers")
		assert.False(t, e.Sees("Building the game… "), "only the status bar says it")
		e.Wait(13 * time.Second)
		assert.False(t, e.Sees("Try Again"))
		assert.True(t, e.Sees("undefined: speed"), "the strip says it if the scene is not there")
	})
}

func TestBackToTheSceneWithoutAGame(t *testing.T) {
	editortest.Run(t, nil, func(t *testing.T, e *editortest.Editor) {
		e.Outside.GoFails = "scripts/walker.go:7: undefined: speed"
		openSlowly(e)
		e.Panel("Project", func(list *editortest.Scope) {
			before := []string{"Game settings", "Scenes", "  boss", "  main", "Data", "  towers"}
			assert.Equal(t, before, list.Tree(), "while the game is built")
			e.Wait(13 * time.Second)
			list.Click("towers")
			assert.False(t, e.Sees("Try Again"))
			list.Click("boss")
			assert.True(t, e.Sees("Try Again"))
			assert.True(t, e.Sees("undefined: speed"))
			list.Click("towers")
			list.DoubleClick("boss")
			assert.True(t, e.Sees("Try Again"))

			e.Outside.GoFails = ""
			e.Click("Try Again")
			e.Wait(16 * time.Second)
			assert.Equal(t, []string{"Boss"}, e.Game.Entities(), "the game begins with what the user has chosen")
			e.Click("Show the project")
			assert.True(t, list.IsSelected("boss"))
			assert.Equal(t, before[:5], list.Tree()[:5], "and below them, the game adds the tables that have no file")
		})
	})
}

func TestARebuildCoversNothing(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Outside.BuildTakes = 5 * time.Second
		e.Game.Rebuild("")
		e.Wait(time.Second)
		assert.True(t, e.Sees("Paused, building the new version…"))
		assert.False(t, e.Sees("Building the game…"))
		e.Wait(5 * time.Second)
		assert.Equal(t, 2, e.Game.Runs())

		e.Game.Rebuild("scripts/walker.go:7: undefined: speed")
		e.Wait(6 * time.Second)
		assert.True(t, e.Sees("undefined: speed"))
		assert.False(t, e.Sees("Try Again"))
	})
}

func TestTheLastPictureStays(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Outside.BuildTakes = 5 * time.Second
		e.Game.Crash("out of memory")
		assert.False(t, e.Sees("Try Again"))
		e.Click("Run the game again")
		e.Wait(time.Second)
		assert.False(t, e.Sees("Building the game… 1 s"))
	})
}

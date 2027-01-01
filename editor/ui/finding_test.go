package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

// These tests are about what one does to things in the finder. What it finds is in
// navigating_test.go and finder_test.go.

// find opens the finder and types in it.
func find(e *editortest.Editor, text string) {
	e.Press("cmd+p")
	e.Type(text)
}

func TestShortcutsInTheFinder(t *testing.T) {
	onEachSystem(t, threes, func(t *testing.T, e *editortest.Editor, _ string) {
		find(e, "square")
		e.Press("cmd+d")
		assert.Contains(t, e.Game.Entities(), "Square copy")
		assert.True(t, e.IsSelected("Square"), "it stays open, and on the same row")
		assert.True(t, e.Sees("Square copy"))

		e.Press("backspace")
		assert.Contains(t, e.Game.Entities(), "Square", "the text needs this key")
		e.Type("e")
		e.Press("cmd+shift+backspace")
		assert.NotContains(t, e.Game.Entities(), "Square")
		assert.True(t, e.IsSelected("Square copy"), "the next one")

		e.Press("cmd+a")
		e.Type("lone")
		e.Press("cmd+n")
		e.Press("escape")
		e.Table("towers", func(towers *editortest.Table) { assert.Len(t, towers.InGame(), 5) })
	})
}

func TestTheFinderShowsItsKeys(t *testing.T) {
	onEachSystem(t, threes, func(t *testing.T, e *editortest.Editor, main string) {
		enter, tab, remove := "Enter", "Tab", "Ctrl+Shift+Backspace"
		if main == "⌘" {
			enter, tab, remove = "↩", "⇥", "⇧⌘⌫"
		}
		find(e, "square")
		assert.True(t, e.Sees(enter+" Open, "+main+"D Duplicate, "+remove+" Delete, "+main+"R Rename, "+tab+" All"))
		e.Press("cmd+r")
		assert.True(t, e.Sees(enter+" Rename, Esc Back"))
		e.Press("escape")

		e.Press("cmd+a")
		e.Type("nothing like this")
		assert.False(t, e.Sees(enter+" Open"))
	})
}

// On macOS the menu bar gets a shortcut first.
func TestTheMenuBarWorksInTheFinder(t *testing.T) {
	editortest.Run(t, threes, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) { other.Select() })
		find(e, "square")
		e.Command("Duplicate")
		assert.Contains(t, e.Game.Entities(), "Square copy")
		assert.True(t, e.IsSelected("Square"))
		e.Command("Settings…")
		assert.False(t, e.Sees("Settings"), "that is not about the row")
	})
}

func TestTabListsCommands(t *testing.T) {
	onEachSystem(t, threes, func(t *testing.T, e *editortest.Editor, main string) {
		find(e, "square")
		e.Press("tab")
		assert.True(t, e.Sees("Add Child"))
		assert.Equal(t, main+"D", e.Shortcut("Duplicate"))
		e.Type("child")
		assert.False(t, e.Sees("Duplicate"))
		e.Press("escape")
		assert.True(t, e.IsSelected("Square"), "back to the row")
		e.Press("tab")
		e.Type("child")
		e.Press("enter")
		assert.Len(t, e.Game.Entities(), 4)
		assert.True(t, e.IsSelected("Square"))
		e.Press("escape")
		assert.False(t, e.Sees("Go to Anything"))
	})
}

func TestDeleteAFileFromTheFinder(t *testing.T) {
	editortest.Run(t, threes, func(t *testing.T, e *editortest.Editor) {
		find(e, "rock template") // or else it finds the files in assets/rocks too
		e.Press("cmd+shift+backspace")
		assert.True(t, e.Sees("Nothing has that name."))
		e.Press("cmd+a")
		e.Type("boss")
		assert.True(t, e.IsSelected("boss"), "one can go on typing")
	})
}

func TestTheFinderSaysWhyNot(t *testing.T) {
	editortest.Run(t, threes, func(t *testing.T, e *editortest.Editor) {
		find(e, "main")
		e.Press("cmd+shift+backspace")
		assert.True(t, e.Sees("main cannot go, because it is used here:"))
		e.Press("cmd+a")
		e.Type("cannon")
		e.Press("cmd+shift+backspace")
		assert.False(t, e.Sees("main cannot go, because it is used here:"))
		assert.True(t, e.IsSelected("cannon"))
		assert.Contains(t, e.Read("data/towers.toml"), "cannon")
	})
}

func TestTheFinderSaysWhereAFileIsUsed(t *testing.T) {
	editortest.Run(t, quarry, func(t *testing.T, e *editortest.Editor) {
		find(e, "rock template")
		e.Press("cmd+shift+backspace")
		assert.True(t, e.IsSelected("rock"))
		assert.Contains(t, e.Value("Search commands"), "rock")
		assert.True(t, e.Sees("rock cannot go, because it is used here:"))
	})
}

func TestOpenAWorkbenchFromTheFinder(t *testing.T) {
	onEachSystem(t, threes, func(t *testing.T, e *editortest.Editor, main string) {
		find(e, "cannon")
		assert.True(t, e.Sees(main+"E Open Workbench"))
		e.Press("cmd+e")
		assert.False(t, e.Sees("Go to Anything"))
		assert.Equal(t, "towers cannon – game – Gomeng", e.Front())
		e.Workbench("towers", "cannon", func(*editortest.Entry) {})

		find(e, "cannon")
		e.Press("cmd+e")
		assert.Len(t, e.Windows(), 2, "it is open already")
	})
}

// What is new has a row in the project, so the finder makes room for that.
func TestMakeASceneFromTheFinder(t *testing.T) {
	editortest.Run(t, threes, func(t *testing.T, e *editortest.Editor) {
		find(e, "boss")
		e.Press("cmd+d")
		assert.False(t, e.Sees("Go to Anything"))
		e.Type("boss 2")
		e.Press("enter")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities())
	})
}

func TestRenameInTheFinder(t *testing.T) {
	onEachSystem(t, threes, func(t *testing.T, e *editortest.Editor, main string) {
		find(e, "square")
		e.Press("cmd+r")
		assert.Equal(t, "Square", e.Value("Search commands"))
		e.Press("escape")
		assert.Equal(t, "square", e.Value("Search commands"), "back to the row")

		e.Press("tab")
		assert.Equal(t, main+"R", e.Shortcut("Rename"))
		e.Type("rename")
		e.Press("enter")
		e.Type("Squares") // instead of the name, which is selected
		e.Press("enter")
		assert.Contains(t, e.Game.Entities(), "Squares")
		assert.True(t, e.IsSelected("Squares"))

		e.Press("escape")
		e.Command("Undo")
		assert.Contains(t, e.Game.Entities(), "Square", "that was one step")
	})
}

// The entry is not selected, so what uses it has to be looked up.
func TestRenameAnEntryInTheFinder(t *testing.T) {
	editortest.Run(t, threes, func(t *testing.T, e *editortest.Editor) {
		find(e, "cannon")
		e.Command("Rename")
		e.Type("wall")
		e.Press("enter")
		assert.Equal(t, "wall", e.Value("Search commands"), "there is one already, so the name stays")
		e.Press("cmd+a")
		e.Type("cannon-2")
		e.Press("enter")
		e.Dialog("Rename everywhere?", func(question *editortest.Scope) { question.Click("Rename") })
		assert.True(t, e.IsSelected("cannon-2"))
		e.Press("escape")
		e.Command("Save")
		assert.Contains(t, e.Read("data/cards.toml"), "cannon-2")
	})
}

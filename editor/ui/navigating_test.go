package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func TestMakeAScene(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Show the project")
		e.Choose("New", "New Scene")
		e.Type("boss")
		e.Press("enter")
		assert.True(t, e.Sees("there is a scene boss already"), "boss is taken")

		e.Press("cmd+a")
		e.Type("cave")
		e.Press("enter")
		assert.Empty(t, e.Game.Entities())
		assert.NotEmpty(t, e.Read("scenes/cave.toml"))

		e.Click("Show the project")
		e.Choose("New", "New Scene in 3D")
		e.Type("island")
		e.Press("enter")
		assert.Contains(t, e.Read("scenes/island.toml"), "Camera3D")
	})
}

func TestMakeNoSceneAfterAll(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Press("cmd+p")
		e.Type("new scene")
		e.Press("enter")
		e.Type("cave")
		e.Press("escape")
		assert.False(t, e.Sees("cave"))
		assert.True(t, e.Sees("Square"), "back to where the user was")
	})
}

func TestBackAndForwardBetweenScenes(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Square")
		e.Click("Show the project")
		e.DoubleClick("boss")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities())

		e.Click("Back")
		assert.Contains(t, e.Game.Entities(), "Square")
		assert.Equal(t, "Square", e.Value("Name"), "each place keeps its selection")
		e.Click("Forward")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities())
	})
}

func TestGoToASceneByTyping(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Press("cmd+p")
		e.Type("bos")
		e.Press("enter")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities())

		e.Press("cmd+p")
		e.Press("enter")
		assert.Contains(t, e.Game.Entities(), "Square", "nothing typed goes to where the user was last")
	})
}

func TestSearchInTheList(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		assert.False(t, e.Sees("Child"), "groups start closed")
		e.Press("cmd+f")
		e.Type("chi")
		assert.True(t, e.Sees(editortest.In("Project", "Child")))
		assert.True(t, e.Sees(editortest.In("Project", "Other")), "with what it is under")
		assert.False(t, e.Sees(editortest.In("Project", "Square")))

		e.Press("escape")
		assert.True(t, e.Sees(editortest.In("Project", "Square")))
	})
}

func TestANewEntityEndsTheSearch(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Fill("Search the list", "chi")
		e.Press("cmd+n")
		assert.Empty(t, e.Value("Search the list"))
		assert.True(t, e.Sees(editortest.In("Project", "Square")))
	})
}

func TestShortcutsForEntities(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Square")
		e.Press("cmd+d")
		assert.Equal(t, "Square copy", e.Value("Name"), "the copy is selected")
		e.Press("cmd+z")
		assert.NotContains(t, e.Game.Entities(), "Square copy")
		e.Press("cmd+shift+z")
		assert.Contains(t, e.Game.Entities(), "Square copy")

		e.Press("shift+cmd+n")
		assert.Equal(t, "Square copy", e.Game.Parent(e.Value("Name")))
	})
}

func TestBackspaceDeletesOnlyInTheList(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Square")
		e.Click("Speed")
		e.Press("backspace")
		assert.Contains(t, e.Game.Entities(), "Square")

		e.Press("escape")
		e.Click("Square")
		e.Press("backspace")
		assert.Equal(t, []string{"Other", "Child"}, e.Game.Entities())
	})
}

func TestAViewInAnotherPanel(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Square")
		e.Choose(editortest.In("Files", "Files"), "Inspector")
		assert.True(t, e.Sees(editortest.In("Inspector", "Name")))
		assert.True(t, e.Sees("Files"), "the two have swapped")
	})
}

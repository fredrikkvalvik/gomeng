package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func TestMakeAScene(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		newScene := func(kind, name string) {
			e.Click("Show the project")
			e.Choose("New", kind)
			e.Type(name)
			e.Press("enter")
		}
		newScene("New Scene", "boss")
		assert.True(t, e.Sees("there is a scene boss already"))
		e.Press("cmd+a")
		e.Type("cave")
		e.Press("enter")
		assert.Empty(t, e.Game.Entities())
		assert.NotEmpty(t, e.Read("scenes/cave.toml"))

		newScene("New Scene in 3D", "island")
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
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		e.Click("Show the project")
		e.DoubleClick("boss")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities())

		e.Click("Back")
		e.Entity("Square", func(square *editortest.Entity) {
			assert.True(t, square.IsSelected(), "each place keeps its selection")
		})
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
		e.Panel("Project", func(list *editortest.Scope) {
			assert.False(t, list.Sees("Child"), "groups start closed")
			e.Press("cmd+f")
			e.Type("chi")
			assert.True(t, list.Sees("Child"))
			assert.True(t, list.Sees("Other"), "with what it is under")
			assert.False(t, list.Sees("Square"))

			e.Press("escape")
			assert.True(t, list.Sees("Square"))
		})
	})
}

func TestAViewInAnotherPanel(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Select()
			e.Panel("Files", func(files *editortest.Scope) { files.Choose("Files", "Inspector") })
			square.Field("Speed", func(speed *editortest.Field) { assert.Equal(t, "2", speed.Value(), "it still works there") })
		})
		e.Panel("Files", func(files *editortest.Scope) { assert.True(t, files.Sees("box.png"), "the two have swapped") })
	})
}

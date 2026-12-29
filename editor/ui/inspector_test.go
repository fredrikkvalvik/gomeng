package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func TestChangeAField(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Square")
		e.Fill("Speed", "3")
		assert.Equal(t, 3.0, e.Game.Field("Square", "Speed"))

		e.Press("cmd+z")
		assert.Equal(t, 2.0, e.Game.Field("Square", "Speed"))
		assert.Equal(t, "2", e.Value("Speed"))
	})
}

func TestTextThatIsNotANumber(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Square")
		e.Fill("Speed", "fast")
		assert.True(t, e.Sees("Speed must be a number"))
		assert.Equal(t, 2.0, e.Game.Field("Square", "Speed"))
		assert.Equal(t, "2", e.Value("Speed"))
	})
}

func TestEscapeWhileTyping(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Square")
		e.Click("Speed")
		e.Type("77")
		e.Press("escape")
		assert.Equal(t, "2", e.Value("Speed"))
		assert.Equal(t, 2.0, e.Game.Field("Square", "Speed"))
	})
}

func TestAnEditThatTheGameRefuses(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Square")
		e.Game.Refuse("no running here")
		e.Fill("Speed", "3")
		assert.True(t, e.Sees("no running here"))
		assert.Equal(t, "2", e.Value("Speed"))
	})
}

func TestPickAnImage(t *testing.T) {
	editortest.Run(t, yard.With("assets/step.wav", ""), func(t *testing.T, e *editortest.Editor) {
		e.Click("Other")
		e.Click("Choose a file for Image")
		assert.False(t, e.Sees(editortest.In("Choose Image", "step.wav")), "it is not an image")
		e.Click(editortest.In("Choose Image", "rocks"))
		e.Click(editortest.In("Choose Image", "grey.png"))
		assert.Equal(t, "assets/rocks/grey.png", e.Game.Field("Other", "Image"))

		e.Click("Choose a file for Image")
		assert.True(t, e.Sees(editortest.In("Choose Image", "grey.png")), "it begins where the file is")
		e.Click("None")
		assert.Equal(t, "", e.Game.Field("Other", "Image"))
	})
}

package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func TestChangeAField(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Fill("3")
				assert.Equal(t, 3.0, speed.InGame())

				e.Press("cmd+z")
				assert.Equal(t, 2.0, speed.InGame())
				assert.Equal(t, "2", speed.Value())
			})
		})
	})
}

func TestTextThatIsNotANumber(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Fill("fast")
				assert.True(t, e.Sees("Speed must be a number"))
				assert.Equal(t, 2.0, speed.InGame())
				assert.Equal(t, "2", speed.Value())
			})
		})
	})
}

func TestEscapeWhileTyping(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Click()
				e.Type("77")
				e.Press("escape")
				assert.Equal(t, "2", speed.Value())
				assert.Equal(t, 2.0, speed.InGame())
			})
		})
	})
}

func TestAnEditThatTheGameRefuses(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				e.Game.Refuse("no running here")
				speed.Fill("3")
				assert.True(t, e.Sees("no running here"))
				assert.Equal(t, "2", speed.Value())
			})
		})
	})
}

func TestPickAnImage(t *testing.T) {
	editortest.Run(t, yard.With("assets/step.wav", ""), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			other.Field("Image", func(image *editortest.Field) {
				image.Button("Choose a file for")
				e.Dialog("Choose Image", func(files *editortest.Scope) {
					assert.False(t, files.Sees("step.wav"), "it is not an image")
					files.Click("rocks")
					files.Click("grey.png")
				})
				assert.Equal(t, "assets/rocks/grey.png", image.InGame())

				image.Button("Choose a file for")
				e.Dialog("Choose Image", func(files *editortest.Scope) {
					assert.True(t, files.Sees("grey.png"), "it begins where the file is")
					files.Click("None")
				})
				assert.Equal(t, "", image.InGame())
			})
		})
	})
}

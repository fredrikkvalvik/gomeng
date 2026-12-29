package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func TestPickAPictureForAnEntry(t *testing.T) {
	editortest.Run(t, flagged, func(t *testing.T, e *editortest.Editor) {
		e.Table("flags", func(flags *editortest.Table) {
			assert.True(t, flags.Sees("hero 5"), "the table says it in words")
			flags.Entry("hero", func(hero *editortest.Entry) {
				hero.Field("Art", func(art *editortest.Field) {
					art.Click()
					e.Dialog("Choose Art", func(choose *editortest.Scope) {
						assert.True(t, choose.Sees("foe walk"), "it has those of all sheets")
						choose.Fill("Search for a picture", "walk") // Enter takes the first, and the sheet in use is the first
					})
					assert.True(t, e.Sees("hero walk"))
					assert.Contains(t, e.Read("data/flags.toml"), `frame = 5`, "it is not saved yet")
					e.Press("cmd+s")
					assert.Contains(t, e.Read("data/flags.toml"), `art = { animation = "walk", frame = 0 }`)

					art.Click()
					e.Dialog("Choose Art", func(choose *editortest.Scope) { choose.Click("foe 0") })
					e.Press("cmd+s")
					assert.Contains(t, e.Read("data/flags.toml"), `sheet = "foe"`)
					e.Press("cmd+z")
					assert.True(t, flags.Sees("hero walk"), "it is one step")

					e.Click("Go back to what Art starts with")
					assert.Nil(t, art.InGame())
				})
			})
			flags.Entry("foe", func(foe *editortest.Entry) {
				foe.Tool("Paint", func(*editortest.Tool) {
					e.Panel("Inspector", func(inspector *editortest.Scope) {
						assert.True(t, inspector.Sees("hero 2"), "a tool shows it too, with what it starts with")
					})
				})
			})
		})
	})
}

func TestPickAPictureForAnEntity(t *testing.T) {
	editortest.Run(t, flagged, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Hero", func(hero *editortest.Entity) {
			hero.Field("Animation", func(animation *editortest.Field) {
				e.Click("Picture")
				e.Dialog("Choose Picture", func(choose *editortest.Scope) { choose.Click("foe 0") })
				assert.Equal(t, "", animation.InGame())
				hero.Field("Sheet", func(sheet *editortest.Field) { assert.Equal(t, "foe", sheet.InGame()) })
				hero.Field("Frame", func(frame *editortest.Field) { assert.Equal(t, 0, frame.InGame()) })

				e.Press("cmd+z")
				assert.Equal(t, "walk", animation.InGame(), "it is one step")
				e.Click("Picture")
				e.Dialog("Choose Picture", func(choose *editortest.Scope) { choose.Click("None") })
				hero.Field("Sheet", func(sheet *editortest.Field) { assert.Equal(t, "", sheet.InGame()) })
			})
		})
	})
}

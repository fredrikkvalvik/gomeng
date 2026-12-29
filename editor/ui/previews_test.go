package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

// These tests are about the preview of an entry.

// inPreview selects a tower and calls test with its range.
func inPreview(t *testing.T, project editortest.Project, key string, test func(t *testing.T, e *editortest.Editor, reach *editortest.Field)) {
	t.Helper()
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry(key, func(tower *editortest.Entry) {
				tower.Field("Range", func(reach *editortest.Field) { test(t, e, reach) })
			})
		})
	})
}

func TestThePreviewFollowsTheSelection(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			assert.Equal(t, "towers archer", e.Game.Previews())
			assert.True(t, e.Sees("Preview"))
			towers.Entry("wall", func(wall *editortest.Entry) { wall.Select() })
			assert.Equal(t, "towers wall", e.Game.Previews())
		})
		e.Table("cards", func(*editortest.Table) {
			assert.Empty(t, e.Game.Previews(), "cards have no preview")
			assert.False(t, e.Sees("Preview"))
		})
		e.Table("towers", func(*editortest.Table) { assert.Equal(t, "towers wall", e.Game.Previews()) })
		e.Click("Back")
		e.Click("Back")
		e.Click("Back")
		assert.Empty(t, e.Game.Previews(), "nobody sees it next to the scene")
	})
}

func TestDragInAPreview(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		e.Hold(editortest.InPreview(2.5, 0), func(drag *editortest.Drag) {
			drag.To(editortest.InPreview(3.5, 0))
			assert.Equal(t, 2.5, reach.InGame(), "the game gets it at the end")
		})
		assert.Equal(t, 3.5, reach.InGame())
		e.Press("cmd+z")
		assert.Equal(t, 2.5, reach.InGame())

		e.Hold(editortest.InPreview(2.5, 0), func(drag *editortest.Drag) {
			drag.To(editortest.InPreview(3.5, 0))
			e.Press("escape")
		})
		assert.Equal(t, 2.5, reach.InGame())
	})
}

func TestDragWhatATowerStartsWith(t *testing.T) {
	inPreview(t, yard, "cannon", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		assert.Nil(t, reach.InGame())
		e.Drag(editortest.InPreview(3, 0), editortest.InPreview(2, 0))
		assert.Equal(t, 2.0, reach.InGame(), "it began with what a tower starts with")
	})
}

func TestDragAPreviewThatChanges(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		e.Hold(editortest.InPreview(2.5, 0), func(drag *editortest.Drag) {
			drag.To(editortest.InPreview(3, 0))
			e.Write("data/towers.toml", strings.Replace(yard["data/towers.toml"], "2.5", "4.0", 1))
			drag.To(editortest.InPreview(3.5, 0))
		})
		assert.Equal(t, 4.0, reach.InGame())
	})
}

func TestClickStartsAPreviewOver(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		for _, right := range []float64{0, 2.5} {
			before := e.Game.PreviewsBegun()
			e.Click(editortest.InPreview(right, 0))
			assert.Equal(t, before+1, e.Game.PreviewsBegun(), right)
		}
		assert.Equal(t, 2.5, reach.InGame())
	})
}

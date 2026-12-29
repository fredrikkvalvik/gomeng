package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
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

// square2 is what goes this far to all sides.
func square2(reach float64) scene.Rect {
	return scene.Rect{Min: api.Vec2{X: -reach, Y: -reach}, Max: api.Vec2{X: reach, Y: reach}}
}

func TestHowMuchThePreviewShows(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		around := e.Game.PreviewAround
		assert.Zero(t, around(), "only the thing")
		e.Click("Show all gizmos")
		assert.Equal(t, square2(2.5), around())
		e.Click("Show all gizmos")
		assert.Zero(t, around())
		e.Click("Show all gizmos")
		e.Click("Search the list")
		assert.Zero(t, around(), "the pointer has left")

		e.Click("Show all gizmos")
		e.Hold(editortest.InPreview(2.5, 0), func(drag *editortest.Drag) {
			drag.To("Search the list")
			assert.Equal(t, square2(2.5), around(), "it stays the same during a drag")
		})
		e.Click("Search the list")
		assert.Zero(t, around(), "the drag ended outside, so the preview does not hear that the pointer leaves")
		e.Press("cmd+z")

		// The user goes from the field to the preview, which takes the focus.
		reach.Click()
		assert.Equal(t, square2(2.5), around())
		e.Click(editortest.InPreview(0, 0))
		assert.False(t, e.IsTyping())
		assert.Equal(t, square2(2.5), around())
		e.Click("Search the list")
		assert.Zero(t, around())
	})
}

func TestStartingValuesDoNotWidenThePreview(t *testing.T) {
	towers := strings.Replace(yard["data/towers.toml"], "cost = 120", `cost = 120
traps = [{ kind = "wave", wide = 1.0 }]`, 1)
	inPreview(t, yard.With("data/towers.toml", towers), "cannon", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		e.Click("Show all gizmos")
		assert.Equal(t, square2(1), e.Game.PreviewAround())
		reach.Click()
		assert.Equal(t, square2(3), e.Game.PreviewAround())
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) { archer.Select() })
			assert.True(t, e.Sees("Show all gizmos"))
			e.Write("data/towers.toml", "format = 1\n\n[[entry]]\nkey = \"archer\"\n")
			assert.False(t, e.Sees("Show all gizmos"), "nothing is set")
		})
	})
}

func TestAPreviewOfWhatCannotBeRead(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		e.Write("data/towers.toml", "cost = ")
		assert.True(t, e.Sees("Read-only: "))
		e.Click("Show all gizmos")
		assert.Equal(t, square2(2.5), e.Game.PreviewAround(), "its gizmos show")
		e.Drag(editortest.InPreview(2.5, 0), editortest.InPreview(3.5, 0))
		assert.Equal(t, 2.5, reach.InGame())
	})
}

func TestDragAValueInABlock(t *testing.T) {
	towers := strings.Replace(yard["data/towers.toml"], "range = 2.5", `traps = [{ kind = "wave", wide = 1.0 }, { kind = "wave", wide = 4.0 }]`, 1)
	inPreview(t, yard.With("data/towers.toml", towers), "archer", func(t *testing.T, e *editortest.Editor, _ *editortest.Field) {
		e.Drag(editortest.InPreview(4, 0), editortest.InPreview(5, 0))
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/towers.toml"), "  { kind = \"wave\", wide = 1.0 },\n  { kind = \"wave\", wide = 5.0 },\n")
	})
}

// A file can have 2 where a field has decimals.
func TestDragAWholeNumber(t *testing.T) {
	project := yard.With("data/towers.toml", strings.Replace(yard["data/towers.toml"], "2.5", "2", 1))
	inPreview(t, project, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		e.Drag(editortest.InPreview(2, 0), editortest.InPreview(3, 0))
		assert.Equal(t, 3.0, reach.InGame())
	})
}

// The user can select another entry before the game has shown the last one.
func TestAPreviewThatComesLate(t *testing.T) {
	inPreview(t, yard, "wall", func(t *testing.T, e *editortest.Editor, _ *editortest.Field) {
		e.Table("towers", func(towers *editortest.Table) {
			e.Game.Silent(func() {
				towers.Entry("archer", func(archer *editortest.Entry) { archer.Select() })
				towers.Entry("cannon", func(cannon *editortest.Entry) {
					cannon.Select()
					e.Drag(editortest.InPreview(3, 0), editortest.InPreview(1, 0)) // the picture is that of the wall
					e.Game.AnswerOne()
					e.Drag(editortest.InPreview(3, 0), editortest.InPreview(1.5, 0)) // that was the archer
					e.Game.AnswerOne()
					e.Drag(editortest.InPreview(3, 0), editortest.InPreview(2, 0))
				})
			})
			towers.Entry("cannon", func(cannon *editortest.Entry) {
				assert.Equal(t, 2.0, cannon.InGame("Range"), "only the last drag was on its own picture")
			})
		})
	})
}

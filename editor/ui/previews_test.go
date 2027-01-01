package ui_test

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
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
			assert.True(t, e.Sees("Preview picture"))
			towers.Entry("wall", func(wall *editortest.Entry) { wall.Select() })
			assert.Equal(t, "towers wall", e.Game.Previews())
		})
		e.Table("cards", func(*editortest.Table) {
			assert.Empty(t, e.Game.Previews(), "cards have no preview")
			assert.False(t, e.Sees("Preview picture"))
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

func TestStartAPreviewOver(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		before := e.Game.PreviewsBegun()
		e.Click("Start over")
		assert.Equal(t, before+1, e.Game.PreviewsBegun())
		e.Click(editortest.InPreview(2.5, 0))
		assert.Equal(t, before+1, e.Game.PreviewsBegun())
		assert.Equal(t, 2.5, reach.InGame())
	})
}

// sees says if the preview shows a place, without a margin.
func sees(e *editortest.Editor, x, y float64) bool {
	show := e.Game.Preview()
	const unit = 16
	return math.Abs(x*unit-show.Look.Middle.X)*show.Look.Scale < float64(show.Space.X)/2 && math.Abs(y*unit-show.Look.Middle.Y)*show.Look.Scale < float64(show.Space.Y)/2
}

func TestThePreviewShowsAGizmoWhoseFieldTheUserIsIn(t *testing.T) {
	inPreview(t, yard.With("data/towers.toml", strings.Replace(yard["data/towers.toml"], "2.5", "20.0", 1)), "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		assert.False(t, sees(e, 0, 20), "at first there is only the thing")
		reach.Click()
		assert.True(t, sees(e, 0, 20))
		e.Click("Search the list")
		assert.True(t, sees(e, 0, 20), "nothing jumps when the field loses the focus")
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("wall", func(wall *editortest.Entry) { wall.Select() })
			towers.Entry("archer", func(archer *editortest.Entry) { archer.Select() })
		})
		assert.False(t, sees(e, 0, 20))
		e.Click("Preview picture")
		e.Press("shift+f")
		assert.True(t, sees(e, 0, 20))
	})
}

func TestStartingValuesDoNotWidenThePreview(t *testing.T) {
	inPreview(t, yard, "cannon", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		first := *e.Game.Preview().Look
		e.Click("Preview picture")
		e.Press("shift+f")
		assert.Equal(t, first, *e.Game.Preview().Look, "its range is not set")
	})
}

func TestLookAroundInAPreview(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		first := *e.Game.Preview().Look
		e.Drag(editortest.InPreview(0, 0), editortest.InPreview(1, 0))
		moved := *e.Game.Preview().Look
		assert.InDelta(t, first.Middle.X-16, moved.Middle.X, 0.5)
		e.Click("Zoom in (pinch, wheel or +)")
		assert.Greater(t, e.Game.Preview().Look.Scale, first.Scale)
		zoomed := *e.Game.Preview().Look
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("wall", func(wall *editortest.Entry) { wall.Select() })
		})
		assert.Equal(t, zoomed, *e.Game.Preview().Look, "it stays for the next one")
		e.Click("Fit in the window")
		assert.Equal(t, first, *e.Game.Preview().Look)
	})
}

func TestTheTimeOfAPreview(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, _ *editortest.Field) {
		assert.Equal(t, 1.0, e.Game.Preview().Speed)
		e.Click("Slower")
		assert.Equal(t, 0.2, e.Game.Preview().Speed)
		e.Click("Pause the preview")
		assert.Zero(t, e.Game.Preview().Speed)
		e.Click("Play the preview")
		e.Click("As fast as in the game")
		assert.Equal(t, 1.0, e.Game.Preview().Speed)
	})
}

func TestADragShowsInThePreviewAtOnce(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		begun := e.Game.PreviewsBegun()
		e.Hold(editortest.InPreview(2.5, 0), func(drag *editortest.Drag) {
			drag.To(editortest.InPreview(3.5, 0))
			tried, ok := e.Game.Preview().Try.(data.SetField)
			require.True(t, ok)
			assert.Equal(t, api.FieldName("Range"), tried.Field)
			assert.Equal(t, 3.5, tried.Value.Float)
			e.Press("escape")
			assert.Nil(t, e.Game.Preview().Try)
		})
		assert.Equal(t, 2.5, reach.InGame())
		e.Drag(editortest.InPreview(2.5, 0), editortest.InPreview(3.5, 0))
		assert.Nil(t, e.Game.Preview().Try)
		assert.Equal(t, 3.5, reach.InGame())
		assert.Equal(t, begun, e.Game.PreviewsBegun(), "the game itself starts it over after an edit")
	})
}

func TestDragAHandle(t *testing.T) {
	inPreview(t, yard, "wall", func(t *testing.T, e *editortest.Editor, _ *editortest.Field) {
		e.Game.HasInPreviews(api.PreviewHandle{Name: "Target", Place: api.Vec3{X: 4}})
		e.Drag(editortest.InPreview(4, 0), editortest.InPreview(2, 1))
		assert.Equal(t, []api.PreviewHandle{{Name: "Target", Place: api.Vec3{X: 2, Y: 1}}}, e.Game.Preview().Handles)
		e.Hold(editortest.InPreview(2, 1), func(drag *editortest.Drag) {
			drag.To(editortest.InPreview(3, 3))
			e.Press("escape")
		})
		assert.Equal(t, api.Vec3{X: 2, Y: 1}, e.Game.Preview().Handles[0].Place)
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("cannon", func(cannon *editortest.Entry) { cannon.Select() })
		})
		assert.Equal(t, api.Vec3{X: 2, Y: 1}, e.Game.Preview().Handles[0].Place, "it is there for the next one too")
		assert.False(t, e.Sees("Unsaved"), "it changes nothing in the game")
	})
}

func TestAPreviewIn3D(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		e.Game.HasInPreviews(api.PreviewHandle{Name: "Target", Place: api.Vec3{Z: 4}, Is3D: true})
		e.Drag(editortest.InPreviewWorld(0, 0, 4), editortest.InPreviewWorld(2, 0, 3))
		at := e.Game.Preview().Handles[0].Place
		assert.InDelta(t, 2, at.X, 0.05)
		assert.InDelta(t, 3, at.Z, 0.05)

		e.Drag(editortest.InPreviewWorld(2.5, 0, 0), editortest.InPreviewWorld(3.5, 0, 0))
		assert.InDelta(t, 3.5, reach.InGame(), 0.05, "a radius lies on the ground")

		before := *e.Game.Preview().Eye
		e.Drag(editortest.InPreviewWorld(0, 4, 0), editortest.InPreviewWorld(2, 4, 0))
		assert.NotEqual(t, before.Turn, e.Game.Preview().Eye.Turn)
		e.Press("cmd+0")
		assert.Equal(t, before, *e.Game.Preview().Eye)
	})
}

func TestThePreviewInAPanelOfItsOwn(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		small := e.Game.Preview().Space
		e.Panel("Files", func(files *editortest.Scope) { files.Click("Files") })
		e.Click("Preview")
		assert.Greater(t, e.Game.Preview().Space.X, small.X)
		e.Drag(editortest.InPreview(2.5, 0), editortest.InPreview(3.5, 0))
		assert.Equal(t, 3.5, reach.InGame())
	})
}

func TestAPreviewOfWhatCannotBeRead(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		e.Write("data/towers.toml", "cost = ")
		assert.True(t, e.Sees("Read-only: "))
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

func TestResizeThePreview(t *testing.T) {
	inPreview(t, deck, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		first := *e.Game.Preview().Look
		height := func() float64 { return float64(e.Game.Preview().Space.Y) }
		for _, by := range []float64{150, -50, -30} {
			want := height() + by
			e.StretchPreview(by)
			assert.InDelta(t, want, height(), 1)
			e.PointAt("Play")
			assert.InDelta(t, want, height(), 1, "it stays after the release")
		}
		higher := height()
		assert.Greater(t, e.Game.Preview().Look.Scale, first.Scale, "it fits the larger space")
		e.Drag(editortest.InPreview(2.5, 0), editortest.InPreview(3.5, 0))
		assert.Equal(t, 3.5, reach.InGame())

		assert.Regexp(t, `preview = \d\d`, e.Read(".gomeng/editor.local.toml"))
		e.Table("cards", func(*editortest.Table) {})
		e.Table("towers", func(*editortest.Table) { assert.InDelta(t, higher, height(), 1, "it is there again") })

		e.Click("Zoom in (pinch, wheel or +)")
		zoomed := *e.Game.Preview().Look
		e.StretchPreview(-40)
		assert.Equal(t, zoomed, *e.Game.Preview().Look, "the user has moved the view")
	})
}

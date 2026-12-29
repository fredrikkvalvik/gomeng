package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// inCurve opens the curve Grow of a card.
func inCurve(t *testing.T, card string, test func(*testing.T, *editortest.Editor, *editortest.Curve)) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Table("cards", func(cards *editortest.Table) {
			cards.Entry(card, func(card *editortest.Entry) {
				card.Field("Grow", func(grow *editortest.Field) {
					grow.Curve(func(c *editortest.Curve) { test(t, e, c) })
				})
			})
		})
	})
}

func TestACurveIsDrawnByDraggingItsPoints(t *testing.T) {
	inCurve(t, "shot", func(t *testing.T, e *editortest.Editor, c *editortest.Curve) {
		c.Drag(c.Place(0.5, 3), c.Place(0.25, 2))
		assert.Equal(t, api.Curve{{Value: 1}, {At: 0.25, Value: 2}, {At: 1, Value: -1}}, c.InGame())
		e.Press("cmd+z")
		assert.Equal(t, 0.5, c.InGame()[1].At, "a drag is one step")

		c.Hold(c.Place(0.5, 3), func(d *editortest.Drag) {
			d.To(c.Place(0.25, 2))
			e.Press("escape")
		})
		assert.Equal(t, 0.5, c.InGame()[1].At)

		c.Drag(c.Place(0, 1), c.Place(0.8, 1))
		assert.Equal(t, 0.5, c.InGame()[0].At, "it cannot pass the next one")
	})
}

func TestPointsOfACurve(t *testing.T) {
	inCurve(t, "shot", func(t *testing.T, e *editortest.Editor, c *editortest.Curve) {
		c.DoubleClick(c.Place(0.75, 0))
		assert.Equal(t, api.CurvePoint{At: 0.75}, c.InGame()[2])
		c.Button("Smooth or corner in")
		assert.True(t, c.InGame()[2].Corner, "the new one is selected")
		e.Press("backspace")
		assert.Len(t, c.InGame(), 3)

		c.Click(c.Place(0, 1))
		c.Button("Delete the point of")
		c.Click(c.Place(0.5, 3))
		c.Button("Delete the point of")
		assert.Equal(t, api.Curve{{At: 1, Value: -1}}, c.InGame())
		c.Click(c.Place(1, -1))
		e.Press("backspace")
		assert.Len(t, c.InGame(), 1, "one stays")
	})
}

func TestReadyMadeCurves(t *testing.T) {
	inCurve(t, "wall", func(t *testing.T, e *editortest.Editor, c *editortest.Curve) {
		assert.Empty(t, c.InGame())
		c.Button("Shapes for")
		c.Click("EaseOut")
		assert.Equal(t, api.Curve{{}, {At: 0.5, Value: 0.875}, {At: 1, Value: 1}}, c.InGame())
		c.Click("Go back to what Grow starts with")
		assert.Empty(t, c.InGame())
	})
}

func TestAReadyMadeCurveKeepsTheEnds(t *testing.T) {
	inCurve(t, "shot", func(t *testing.T, e *editortest.Editor, c *editortest.Curve) {
		c.Button("Shapes for")
		c.Click("Linear")
		assert.Equal(t, api.Curve{{Value: 1}, {At: 1, Value: -1}}, c.InGame())
	})
}

func TestACurveOfAScript(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Fade", func(fade *editortest.Field) {
				fade.Curve(func(c *editortest.Curve) {
					c.Drag(c.Place(1, 0), c.Place(1, 0.5))
					assert.Equal(t, api.Curve{{Value: 1}, {At: 1, Value: 0.5}}, c.InGame())
				})
			})
		})
	})
}

func TestATemplateIsChosenByName(t *testing.T) {
	editortest.Run(t, deck.With("templates/arrow.toml", "format = 1\n\n[[entity]]\nid = \"top\"\nname = \"Arrow\"\n"), func(t *testing.T, e *editortest.Editor) {
		e.Table("cards", func(cards *editortest.Table) {
			cards.Entry("shot", func(shot *editortest.Entry) {
				shot.Field("Flies", func(flies *editortest.Field) {
					flies.Button("Choose a file for")
					e.Dialog("Choose Flies", func(files *editortest.Scope) { files.Click("arrow") })
					assert.Equal(t, "arrow", flies.InGame())
				})
			})
		})
	})
}

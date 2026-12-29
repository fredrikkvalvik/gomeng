package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

// frameOn is the middle of a frame of the sheet hero, where the picture has its corner at x, y and
// this many points for a pixel.
func frameOn(n int, x, y, scale float64) editortest.Target {
	return editortest.Point("Sheet", x+scale*(20+40*float64(n%4)), y+scale*(20+40*float64(n/4)))
}

func TestLookingAtASheet(t *testing.T) {
	editortest.Run(t, animated, func(t *testing.T, e *editortest.Editor) {
		const size = "Fit in the window"
		nothing := editortest.Point("Sheet", 5, 5)
		e.Sheet("hero", func(hero *editortest.Sheet) {
			at := func(n int, target editortest.Target) {
				t.Helper()
				e.Click(target)
				assert.Equal(t, n, hero.InGame()[1].First)
				e.Press("cmd+z")
			}
			hero.Row(2, func(walk *editortest.Row) { walk.Select() })
			assert.Equal(t, "200%", e.Value(size), "whole pixels, and the animation has room next to it")
			at(3, frameOn(3, 82, 22, 2))

			e.Click(nothing)
			e.Press("=")
			assert.Equal(t, "250%", e.Value(size))
			e.Press("-")
			assert.Equal(t, "200%", e.Value(size))
			e.Press("f")
			const near = 3.25
			assert.Equal(t, "325%", e.Value(size))
			at(5, editortest.Beside("Sheet", -2, 0)) // the frames 4 to 7 are the second row
			at(6, editortest.Beside("Sheet", 2, 0))
			at(5, editortest.Beside("Sheet", -2, 2-20*near))
			at(1, editortest.Beside("Sheet", -2, -2-20*near))
			e.Sheet("foe", func(*editortest.Sheet) { assert.Equal(t, "200%", e.Value(size), "each has its own view") })
			e.Table("sheets", func(sheets *editortest.Table) {
				sheets.Entry("hero", func(hero *editortest.Entry) { hero.Select() })
			})
			assert.Equal(t, "325%", e.Value(size))
			hero.Row(2, func(walk *editortest.Row) { walk.Select() })
			e.Press("cmd+0")
			assert.Equal(t, "200%", e.Value(size))
			at(3, frameOn(3, 82, 22, 2))

			e.Click(nothing)
			e.Holding("space", func() { e.Drag(frameOn(0, 82, 22, 2), editortest.Beside(frameOn(0, 82, 22, 2), 30, 10)) })
			assert.Equal(t, 4, hero.InGame()[1].First, "that drag was not over frames")
			at(3, frameOn(3, 112, 32, 2))
			at(4, frameOn(4, 112, 32, 2))
		})
	})
}

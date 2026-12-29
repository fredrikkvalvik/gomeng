package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

// These tests are about maps of tiles: painting them, their size, and the sheet to pick from.

func TestPaintingOnAProjection(t *testing.T) {
	editortest.Run(t, slanted, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Map", func(ground *editortest.Entity) {
			ground.Field("Rows", func(rows *editortest.Field) {
				e.Click(editortest.Point("Tiles", 200, 60))
				e.Click(editortest.At(132, 82)) // the middle of the diamond of cell 1, 0
				painted := [][]int{{1, 2, 1, 1}, {1, 1, 1, 1}, {1, 1, 1, 1}}
				assert.Equal(t, painted, rows.InGame())
				e.Click(editortest.At(104, 51)) // above the first diamond, but in the box around it
				assert.Equal(t, painted, rows.InGame())
				e.Click(editortest.At(100, 53)) // in its upper corner
				assert.Equal(t, [][]int{{2, 2, 1, 1}, {1, 1, 1, 1}, {1, 1, 1, 1}}, rows.InGame())
			})
		})
	})
}

// The mouse is faster than its messages: it is over a few cells of the way only.
func TestPaintWithAFastMouse(t *testing.T) {
	wide := strings.Replace(painted["scenes/main.toml"], "[1, 1, 1, 1],", "[1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1],", 1)
	editortest.Run(t, painted.With("scenes/main.toml", wide), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Map", func(ground *editortest.Entity) {
			ground.Field("Rows", func(rows *editortest.Field) {
				e.Click(editortest.Point("Tiles", 200, 60))
				e.Drag(editortest.At(16, 16), editortest.At(16+11*32, 16))
				assert.Equal(t, []int{2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2}, rows.InGame().([][]int)[0])
			})
		})
	})
}

func TestSizeOfAMap(t *testing.T) {
	editortest.Run(t, painted, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Map", func(ground *editortest.Entity) {
			ground.Field("Rows", func(rows *editortest.Field) {
				assert.Equal(t, "4", e.Value("Size X"))
				e.Fill("Size Y", "2")
				assert.Equal(t, [][]int{{1, 1, 1, 1}, {1, 1, 1, 1}}, rows.InGame())
				e.Fill("Size X", "5")
				assert.Equal(t, [][]int{{1, 1, 1, 1, 0}, {1, 1, 1, 1, 0}}, rows.InGame())
			})
		})
	})
}

func TestGroupsOfATile(t *testing.T) {
	editortest.Run(t, gapped, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Map", func(ground *editortest.Entity) {
			ground.Component("Tilemap", func(tiles *editortest.Scope) {
				e.Click(onPalette(24.5, 2))
				assert.Equal(t, "wall", tiles.Value("Groups"))
				tiles.Fill("Groups", "water, deep")
				assert.True(t, ground.IsSelected())
				assert.Equal(t, "water, deep", tiles.Value("Groups"))
				e.Click(onPalette(13, 2))
				assert.Equal(t, "wall", tiles.Value("Groups"))
			})
			ground.Field("Rows", func(rows *editortest.Field) {
				assert.Equal(t, [][]int{{0, 0}, {0, 0}}, rows.InGame(), "that painted nothing")
			})
			e.Press("cmd+s")
			assert.Contains(t, e.Read("data/sheets.toml"), `groups = [
  { frames = [1], name = "wall" },
  { frames = [2], name = "water" },
  { frames = [2], name = "deep" },
]`)
			e.Table("sheets", func(*editortest.Table) { e.Press("cmd+z") })
			assert.True(t, e.Game.IsWatched(), "undo comes back here")
			assert.True(t, ground.IsSelected())
			e.Press("cmd+s")
			assert.Contains(t, e.Read("data/sheets.toml"), `groups = [
  { frames = [1, 2], name = "wall" },
]`)
		})
	})
}

// onPalette is a pixel of the image of gapped, which is shown 8 times as large.
func onPalette(x, y float64) editortest.Target { return editortest.Point("Tiles", 8*x, 8*y) }

func TestPalettePicksATile(t *testing.T) {
	editortest.Run(t, gapped, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Map", func(ground *editortest.Entity) { ground.Select() })
		picked := func(x, y float64, text string) {
			t.Helper()
			e.Click(onPalette(x, y))
			assert.True(t, e.Sees(text))
		}
		e.Choose("Sheet", e.Choices("Sheet")[0]) // none
		picked(1, 1, "Click a tile to paint with it")
		e.Press("cmd+z")
		picked(22.5, 12.5, "Painting tile 6")
		picked(21.5, 12.5, "Painting tile 6") // that is a gap
		picked(33.5, 12.5, "Painting tile 6") // there is no tile
		picked(0.5, 12.5, "Painting tile 4 (animated)")
		picked(9.9, 0.5, "Painting tile 1")
	})
}

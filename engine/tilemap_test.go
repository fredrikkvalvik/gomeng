package engine

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// lake is a map of 3 by 2 cells: 1 is a wall, 2 is water.
func lake() *scene.Tilemap {
	return &scene.Tilemap{Image: "tiles.png", TileSize: api.Vec2{X: 8, Y: 4}, Rows: [][]int{{0, 1, 0}, {0, 2, 0}},
		Groups: map[string][]int{"wall": {1}, "water": {2}}}
}

func TestMapsForScripts(t *testing.T) {
	h := newHand(t)
	logs := logged(t)
	h.g.images["tiles.png"] = ebiten.NewImage(16, 4)
	add(t, h.g, withScript(part(t, "map", "", lake()), "Walker"))
	h.g.step(0.1)
	require.Empty(t, h.g.ScriptProblem())
	var heard []string
	for _, v := range field(t, h.g, h.g.Entity("map"), "Heard").List {
		heard = append(heard, v.String)
	}
	assert.Equal(t, []string{
		"[{0 1} {1 1} {2 1} {2 0}] true", // through the water
		"false",
		"false",
		"[{0 1}] true",
		"[{1 0} {2 0}]",
		"{1 -1} {20 2}",
	}, heard)
	assert.Contains(t, logs.String(), "there is no tile 99")
	assert.Zero(t, scene.ComponentsOf[scene.Tilemap](h.g.Entity("map"))[0].Tile(api.Cell{X: 1}))
}

func TestClicksGoThroughEmptyCells(t *testing.T) {
	h := newHand(t)
	h.g.images["tiles.png"] = ebiten.NewImage(16, 4)
	add(t, h.g, part(t, "below", "", panel(100, 100)))
	add(t, h.g, part(t, "map", "", lake()))
	assert.Equal(t, "map", h.g.At(api.Vec2{X: 9, Y: 5}).ID())
	assert.Equal(t, "below", h.g.At(api.Vec2{X: 1, Y: 1}).ID())
	assert.Equal(t, []scene.Rect{{Max: api.Vec2{X: 24, Y: 8}}}, h.g.Areas(h.g.Entity("map")))

	paint := scene.PaintTiles{Entity: "map", Tiles: []scene.PaintedTile{{Tile: 3}}}
	assert.ErrorContains(t, h.g.Apply(paint), "there is no tile 3")
	assert.Equal(t, "below", h.g.At(api.Vec2{X: 1, Y: 1}).ID())
	paint.Tiles[0].Tile = 2
	require.NoError(t, h.g.Apply(paint))
	assert.Equal(t, "map", h.g.At(api.Vec2{X: 1, Y: 1}).ID())
}

func TestOnlyWhatIsSeenIsDrawn(t *testing.T) {
	m := &scene.Tilemap{TileSize: api.Vec2{X: 16, Y: 16}, Rows: make([][]int, 100)}
	for y := range m.Rows {
		m.Rows[y] = make([]int, 100)
	}
	v := tilemapVisual{tiles: m}
	var place ebiten.GeoM
	place.Translate(-160, 8)
	first, last := v.inside(image.Rect(0, 0, 320, 180), place)
	assert.Equal(t, [2]api.Cell{{X: 10}, {X: 30, Y: 10}}, [2]api.Cell{first, last})
	place.Translate(9999, 0)
	first, last = v.inside(image.Rect(0, 0, 320, 180), place)
	assert.Greater(t, first.X, last.X, "nothing")
}

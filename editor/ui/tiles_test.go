package ui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// newCanvas is a stage with a selected map of 4 by 3 cells of 10 pixels, at 100,
// 50 on the game's screen.
func newCanvas(t *testing.T) (*screen, session.View) {
	t.Helper()
	world := scene.NewTransform()
	world.Position = api.Vec2{X: 100, Y: 50}
	s := newStage(t, &protocol.Placement{Entity: "a", World: world.Matrix(), Areas: []scene.Rect{{Max: api.Vec2{X: 40, Y: 30}}}})
	fields, err := value.Fields(&scene.Tilemap{
		Image: "tiles.png", TileSize: api.Vec2{X: 10, Y: 10}, Rows: [][]int{{1, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 0}},
		Groups: map[string][]int{"wall": {2, 3}},
	})
	require.NoError(t, err)
	v := session.View{Phase: session.Running, SceneFile: "main.toml", Selected: &protocol.EntityState{
		ID: "a", Transform: scene.NewTransform(), Components: []protocol.ComponentState{{Type: "Tilemap", Fields: fields}},
	}}
	s.show(v)
	return s, v
}

func painted(tile int, cells ...api.Cell) scene.PaintTiles {
	edit := scene.PaintTiles{Entity: "a"}
	for _, c := range cells {
		edit.Tiles = append(edit.Tiles, scene.PaintedTile{Cell: c, Tile: tile})
	}
	return edit
}

func TestAStrokeIsOneEdit(t *testing.T) {
	s, _ := newCanvas(t)
	s.m.takeBrush(&brush{"a", 0, 2})
	s.frame()
	assert.Equal(t, "Painting tile 2", s.widget("a/0/palette/brush").Text)
	s.mouse("move", 101, 51)
	assert.Empty(t, s.r.previews)
	s.mouse("down", 101, 51)
	s.mouse("move", 125, 75) // faster than a cell at a time
	s.mouse("move", 125, 200)
	assert.Equal(t, []scene.Edit{painted(2, api.Cell{}), painted(2, api.Cell{X: 1, Y: 1}, api.Cell{X: 2, Y: 2})}, s.r.previews, "what is outside of the map does not count")
	assert.Empty(t, s.r.edits)
	s.mouse("up", 125, 200)
	assert.Equal(t, []scene.Edit{painted(2, api.Cell{}, api.Cell{X: 1, Y: 1}, api.Cell{X: 2, Y: 2})}, s.r.edits)

	s.mouse("down", 135, 55)
	s.m.panel.key(fluidui.KeyEscape, fluidui.Modifiers{})
	assert.Equal(t, painted(0, api.Cell{X: 3}), s.r.previews[len(s.r.previews)-1], "it is put back")
	s.mouse("up", 135, 55)
	assert.Len(t, s.r.edits, 1)
	s.m.panel.key(fluidui.KeyEscape, fluidui.Modifiers{})
	s.frame()
	assert.Nil(t, s.m.brush)
	s.mouse("down", 101, 51)
	assert.NotNil(t, s.r.picked, "it selects again")
}

func TestErasing(t *testing.T) {
	s, v := newCanvas(t)
	s.m.takeBrush(&brush{"a", 0, 0})
	s.mouse("down", 101, 51)
	s.mouse("move", 111, 51)
	s.mouse("up", 111, 51)
	assert.Equal(t, []scene.Edit{painted(0, api.Cell{})}, s.r.edits, "the other cell is empty already")

	v.Playing = true
	s.show(v)
	s.mouse("down", 101, 51)
	s.mouse("up", 101, 51)
	assert.Len(t, s.r.edits, 1)
	assert.Contains(t, s.m.mistake.Get(), "pause the game")

	v.Selected = &protocol.EntityState{ID: "b", Transform: scene.NewTransform()}
	s.show(v)
	assert.Nil(t, s.m.brush, "another entity is selected")
}

func TestSizeAndGroups(t *testing.T) {
	s, _ := newCanvas(t)
	size := func(i string) string { return "a/0/Rows/6/" + i }
	assert.Equal(t, "4", s.widget(size("0")).Text)
	s.typeOver(size("1"), "5")
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	assert.Equal(t, scene.ResizeTiles{Entity: "a", Columns: 4, Rows: 5}, s.r.edits[0])

	s.m.takeBrush(&brush{"a", 0, 3})
	s.frame()
	var groups string
	for _, r := range s.m.rows.Get() {
		if strings.Contains(r.key, "/Groups/3") {
			groups = r.key + "/0"
		}
	}
	assert.Equal(t, "wall", s.widget(groups).Text)
	s.typeOver(groups, "water, deep")
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	want, err := value.Of(map[string][]int{"wall": {2}, "water": {3}, "deep": {3}})
	require.NoError(t, err)
	assert.Equal(t, scene.SetField{Entity: "a", Field: "Groups", Value: want}, s.r.edits[1])
}

func TestPalettePicksATile(t *testing.T) {
	s, v := newCanvas(t)
	v.Dir = t.TempDir()
	file, err := os.Create(filepath.Join(v.Dir, "tiles.png"))
	require.NoError(t, err)
	require.NoError(t, png.Encode(file, image.NewNRGBA(image.Rect(0, 0, 35, 20)))) // 3 by 2 tiles, and some pixels
	require.NoError(t, file.Close())
	s.show(v)
	p := &palette{m: s.m, scale: 2}
	require.NoError(t, p.load(filepath.Join(v.Dir, "tiles.png")))
	r := row{entity: "a"}
	p.pointer(fluidui.SurfacePointer{Phase: "down", X: 45, Y: 25}, r)
	assert.Equal(t, &brush{"a", 0, 6}, s.m.brush)
	p.pointer(fluidui.SurfacePointer{Phase: "down", X: 65, Y: 25}, r)
	assert.Equal(t, 6, s.m.brush.tile, "there is no tile")
}

func TestPanning(t *testing.T) {
	s := newStage(t, nil)
	s.m.panel.scroll(0, 0, 10, -5) // at half size
	assert.Equal(t, api.Vec2{X: 20, Y: -10}, s.m.panel.pan)
	s.m.panel.shown.pan = s.m.panel.pan
	s.mouse("down", 100, 50)
	assert.Equal(t, api.Vec2{X: 120, Y: 40}, s.r.pickedAt)
	x, y := s.m.panel.shown.fromScreen(api.Vec2{X: 120, Y: 40})
	assert.Equal(t, [2]float64{50, 25}, [2]float64{x, y})
}

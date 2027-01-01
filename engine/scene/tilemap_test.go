package scene

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func withMap(t *testing.T, rows ...[]int) (*Scene, *Tilemap, api.EntityID) {
	s := New()
	e := s.Add("Map")
	c, err := EngineTypes().New("Tilemap")
	require.NoError(t, err)
	e.Components = append(e.Components, c)
	m := c.Data.(*Tilemap)
	m.Rows = rows
	return s, m, e.id
}

func TestPaintTiles(t *testing.T) {
	s, m, id := withMap(t, []int{1, 2, 3}, []int{4})
	before := m.Rows
	undo, err := s.Apply(PaintTiles{Entity: id, Tiles: []PaintedTile{{api.Cell{X: 0}, 7}, {api.Cell{X: 0}, 8}, {api.Cell{X: 2, Y: 1}, 9}}})
	require.NoError(t, err)
	assert.Equal(t, [][]int{{8, 2, 3}, {4, 0, 9}}, m.Rows)
	assert.Equal(t, [][]int{{1, 2, 3}, {4}}, before, "nobody else's rows change")
	redo, err := s.Apply(undo)
	require.NoError(t, err)
	assert.Equal(t, [][]int{{1, 2, 3}, {4, 0, 0}}, m.Rows)
	_, err = s.Apply(redo)
	require.NoError(t, err)
	assert.Equal(t, 8, m.Tile(api.Cell{}))

	for _, wrong := range []PaintedTile{{api.Cell{X: 3}, 1}, {api.Cell{Y: -1}, 1}, {api.Cell{}, -1}} {
		_, err = s.Apply(PaintTiles{Entity: id, Tiles: []PaintedTile{{api.Cell{}, 5}, wrong}})
		assert.Error(t, err)
		assert.Equal(t, 8, m.Tile(api.Cell{}), "all or nothing")
	}
	_, err = s.Apply(PaintTiles{Entity: id, Component: 1})
	assert.ErrorContains(t, err, "is not a Tilemap")
}

func TestResizeTiles(t *testing.T) {
	s, m, id := withMap(t, []int{1, 2, 3}, []int{4, 5, 6})
	undo, err := s.Apply(ResizeTiles{Entity: id, Columns: 2, Rows: 3})
	require.NoError(t, err)
	assert.Equal(t, [][]int{{1, 2}, {4, 5}, {0, 0}}, m.Rows)
	_, err = s.Apply(undo)
	require.NoError(t, err)
	assert.Equal(t, [][]int{{1, 2, 3}, {4, 5, 6}}, m.Rows)
	_, err = s.Apply(ResizeTiles{Entity: id, Columns: 0, Rows: 3})
	assert.Error(t, err)
}

func TestTilemapFile(t *testing.T) {
	s, m, _ := withMap(t, []int{1, 0}, []int{0, 2})
	m.Sheet = api.RefTo[api.SheetRef]("ground")
	file, err := s.Encode()
	require.NoError(t, err)
	assert.Contains(t, string(file), "sheet = \"ground\"\ncellSize = [16.0, 16.0]\nrows = [\n  [1, 0],\n  [0, 2],\n]\n")
	back, warnings, err := EngineTypes().Decode(nil, "", file)
	require.NoError(t, err)
	assert.Empty(t, warnings)
	assert.Equal(t, m, back.Entities()[0].Components[0].Data)
}

func TestNewTilemapsShareNothing(t *testing.T) {
	_, a, _ := withMap(t)
	b, err := EngineTypes().New("Tilemap")
	require.NoError(t, err)
	*a = *b.Data.(*Tilemap)
	require.NoError(t, a.SetTile(api.Cell{}, 3))
	assert.Zero(t, b.Data.(*Tilemap).Tile(api.Cell{}))
	columns, rows := a.Size()
	assert.Equal(t, [2]int{20, 12}, [2]int{columns, rows})
}

func TestTilemapCheck(t *testing.T) {
	check := func(size api.Vec2) error {
		return EngineTypes().Check(&Component{Type: "Tilemap", Data: &Tilemap{CellSize: size}})
	}
	assert.NoError(t, check(api.Vec2{X: 8, Y: 16}), "cells need not be square")
	assert.Error(t, check(api.Vec2{X: 0.5, Y: 16}))
	assert.Error(t, check(api.Vec2{X: 16.5, Y: 16}))
	assert.Error(t, check(api.Vec2{X: math.NaN(), Y: 16}))

	m := Tilemap{Sheet: api.RefTo[api.SheetRef]("ground"), Rows: [][]int{{0, 2}}}
	assert.NoError(t, m.CheckTiles(2))
	assert.EqualError(t, m.CheckTiles(1), `there is no tile 2 in the sheet "ground": it has 1 to 1`)
}

func TestOldTilemap(t *testing.T) {
	_, warnings, err := EngineTypes().Decode(nil, "", []byte(`format = 1
[[entity]]
id = "a"
name = "Map"
[[entity.component]]
type = "Tilemap"
image = "tiles.png"
rows = [[1]]
`))
	require.NoError(t, err)
	require.Len(t, warnings, 1)
	assert.Contains(t, warnings[0], "there is no field Image any more: make an entry in data/sheets.toml")
}

// Components that packages have now are kept as they are in the file.
func TestOldMusic(t *testing.T) {
	s, warnings, err := EngineTypes().Decode(nil, "", []byte(`format = 1
[[entity]]
id = "a"
name = "Look"
[[entity.component]]
type = "Theme"
buttonSound = "click.wav"
[[entity.component]]
type = "Music"
file = "tune.wav"
`))
	require.NoError(t, err)
	require.Len(t, warnings, 2)
	assert.Contains(t, warnings[0], "there is no field ButtonSound any more: add a sound.Buttons beside the Theme, from packages/sound")
	assert.Contains(t, warnings[1], "there is no component Music any more: add a sound.Music, from packages/sound")
	assert.Equal(t, api.ComponentName("Music"), s.Entities()[0].Components[1].Type)
}

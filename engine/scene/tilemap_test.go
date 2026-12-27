package scene

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func withMap(t *testing.T, rows ...[]int) (*Scene, *Tilemap, string) {
	s := New()
	e := s.Add("Map")
	c, err := NewComponent("Tilemap")
	require.NoError(t, err)
	e.Components = append(e.Components, c)
	m := c.Data.(*Tilemap)
	m.Rows = rows
	return s, m, e.ID()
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
	m.Groups = map[string][]int{"wall": {1, 2}}
	file, err := s.Encode()
	require.NoError(t, err)
	assert.Contains(t, string(file), "tileSize = [16.0, 16.0]\nrows = [\n  [1, 0],\n  [0, 2],\n]\ngroups = { wall = [1, 2] }\n")
	back, warnings, err := Decode(file)
	require.NoError(t, err)
	assert.Empty(t, warnings)
	assert.Equal(t, m, back.Entities()[0].Components[0].Data)
}

func TestNewTilemapsShareNothing(t *testing.T) {
	_, a, _ := withMap(t)
	b, err := NewComponent("Tilemap")
	require.NoError(t, err)
	*a = *b.Data.(*Tilemap)
	require.NoError(t, a.SetTile(api.Cell{}, 3))
	assert.Zero(t, b.Data.(*Tilemap).Tile(api.Cell{}))
	columns, rows := a.Size()
	assert.Equal(t, [2]int{20, 12}, [2]int{columns, rows})
}

func TestTilemapCheck(t *testing.T) {
	check := func(size api.Vec2, tile int) error {
		m := Tilemap{Image: "a.png", TileSize: size, Rows: [][]int{{tile}}}
		return m.Check(32, 16)
	}
	assert.NoError(t, check(api.Vec2{X: 16, Y: 16}, 2))
	assert.EqualError(t, check(api.Vec2{X: 16, Y: 16}, 3), "there is no tile 3 in a.png: it has 1 to 2")
	assert.NoError(t, check(api.Vec2{X: 8, Y: 16}, 4), "tiles need not be square")
	assert.Error(t, check(api.Vec2{X: 0.5, Y: 16}, 1))
	assert.Error(t, check(api.Vec2{X: 64, Y: 16}, 0))
}

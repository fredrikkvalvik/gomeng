package scene

import (
	"fmt"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Tilemap draws a grid of tiles from a sheet, an image with tiles of the same
// size. The entity is at its top left corner.
type Tilemap struct {
	Image    string   // path of a PNG file in the game's directory
	TileSize api.Vec2 // in pixels
	// Rows has the number of the tile in every cell, from the top. The tiles of the
	// sheet are counted from 1, row by row; 0 is an empty cell. Cells that are
	// missing at the end of a row are empty too.
	Rows [][]int
	// Groups has the tiles that belong together, under names that the game chooses.
	// 0 can be in a group as well.
	Groups map[string][]int
}

// mostTiles is how many cells a side of a map can have.
const mostTiles = 1000

// newTilemap is an empty map that is large enough to paint on.
func newTilemap() Tilemap {
	m := Tilemap{TileSize: api.Vec2{X: 16, Y: 16}}
	m.resize(20, 12)
	return m
}

// Size is how many columns and rows there are.
func (m *Tilemap) Size() (columns, rows int) {
	for _, row := range m.Rows {
		columns = max(columns, len(row))
	}
	return columns, len(m.Rows)
}

// Has says if a cell is on the map.
func (m *Tilemap) Has(at api.Cell) bool {
	columns, rows := m.Size()
	return at.X >= 0 && at.Y >= 0 && at.X < columns && at.Y < rows
}

// Tile returns the tile in a cell, or 0.
func (m *Tilemap) Tile(at api.Cell) int {
	if at.Y < 0 || at.Y >= len(m.Rows) || at.X < 0 || at.X >= len(m.Rows[at.Y]) {
		return 0
	}
	return m.Rows[at.Y][at.X]
}

// SetTile changes a cell of the map. The rows it had stay as they are, because
// others may use them.
func (m *Tilemap) SetTile(at api.Cell, tile int) error {
	if !m.Has(at) {
		return fmt.Errorf("the map has no cell %d, %d", at.X, at.Y)
	}
	if tile < 0 {
		return fmt.Errorf("there is no tile %d", tile)
	}
	row := slices.Clone(m.Rows[at.Y])
	if missing := at.X + 1 - len(row); missing > 0 {
		row = append(row, make([]int, missing)...)
	}
	row[at.X] = tile
	m.Rows = slices.Clone(m.Rows)
	m.Rows[at.Y] = row
	return nil
}

// resize keeps the tiles that still fit.
func (m *Tilemap) resize(columns, rows int) {
	old := *m
	m.Rows = make([][]int, rows)
	for y := range m.Rows {
		m.Rows[y] = make([]int, columns)
		for x := range columns {
			m.Rows[y][x] = old.Tile(api.Cell{X: x, Y: y})
		}
	}
}

// CellAt returns the cell at a place in pixels relative to the entity.
func (m *Tilemap) CellAt(p api.Vec2) api.Cell {
	return api.Cell{X: int(math.Floor(p.X / m.TileSize.X)), Y: int(math.Floor(p.Y / m.TileSize.Y))}
}

// Corner returns the place of the top left corner of a cell, also in pixels.
func (m *Tilemap) Corner(at api.Cell) api.Vec2 {
	return api.Vec2{X: float64(at.X) * m.TileSize.X, Y: float64(at.Y) * m.TileSize.Y}
}

// Check says what is wrong with a map whose image has a size in pixels. Without
// an image, both are 0.
func (m *Tilemap) Check(width, height int) error {
	w, h := int(m.TileSize.X), int(m.TileSize.Y)
	if w < 1 || h < 1 || float64(w) != m.TileSize.X || float64(h) != m.TileSize.Y {
		return fmt.Errorf("the size of a tile must be whole pixels, not %v by %v", m.TileSize.X, m.TileSize.Y)
	}
	if columns, rows := m.Size(); columns > mostTiles || rows > mostTiles {
		return fmt.Errorf("a map of %d by %d is too large: the most is %d", columns, rows, mostTiles)
	}
	count := math.MaxInt
	if width > 0 {
		if count = (width / w) * (height / h); count == 0 {
			return fmt.Errorf("a tile of %d by %d does not fit in %s, which is %d by %d", w, h, m.Image, width, height)
		}
	}
	for _, row := range m.Rows {
		for _, tile := range row {
			if tile < 0 || tile > count {
				return fmt.Errorf("there is no tile %d in %s: it has 1 to %d", tile, m.Image, count)
			}
		}
	}
	return nil
}

// PaintTiles changes some cells of a Tilemap.
type PaintTiles struct {
	Entity    string // an ID
	Component int    // index in Entity.Components
	Tiles     []PaintedTile
}

// PaintedTile is a cell and what is to be in it.
type PaintedTile struct {
	Cell api.Cell
	Tile int
}

func (edit PaintTiles) apply(s *Scene) (undo Edit, err error) {
	e, m, err := s.tilemap(edit.Entity, edit.Component)
	if err != nil {
		return nil, err
	}
	painted, back := *m, edit
	back.Tiles = nil
	for _, t := range edit.Tiles {
		back.Tiles = append(back.Tiles, PaintedTile{t.Cell, painted.Tile(t.Cell)})
		if err := painted.SetTile(t.Cell, t.Tile); err != nil {
			return nil, fmt.Errorf("entity %s: %w", e, err)
		}
	}
	slices.Reverse(back.Tiles) // a cell can be there twice
	*m = painted
	return back, nil
}

// ResizeTiles changes how many columns and rows a Tilemap has. What no longer
// fits is lost, but its undo brings it back.
type ResizeTiles struct {
	Entity        string // an ID
	Component     int    // index in Entity.Components
	Columns, Rows int
}

func (edit ResizeTiles) apply(s *Scene) (undo Edit, err error) {
	e, m, err := s.tilemap(edit.Entity, edit.Component)
	if err != nil {
		return nil, err
	}
	if edit.Columns < 1 || edit.Rows < 1 || edit.Columns > mostTiles || edit.Rows > mostTiles {
		return nil, fmt.Errorf("entity %s: a map must have from 1 to %d columns and rows", e, mostTiles)
	}
	old, err := replace(m, SetField{Field: "Rows", Value: api.Value{Kind: api.KindList}})
	if err != nil {
		return nil, err
	}
	back := SetField{Entity: edit.Entity, Component: edit.Component, Field: "Rows", Value: old}
	if _, err := replace(m, back); err != nil {
		return nil, err
	}
	m.resize(edit.Columns, edit.Rows)
	return back, nil
}

func (s *Scene) tilemap(id string, component int) (*Entity, *Tilemap, error) {
	e, err := s.find(id)
	if err != nil {
		return nil, nil, err
	}
	if component >= 0 && component < len(e.Components) {
		if m, ok := e.Components[component].Data.(*Tilemap); ok {
			return e, m, nil
		}
	}
	return nil, nil, fmt.Errorf("entity %s: component %d is not a Tilemap", e, component)
}

package scene

import (
	"fmt"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Tilemap draws a grid of tiles, which are the frames of a sheet. The entity is at its
// top left corner.
type Tilemap struct {
	Sheet api.SheetRef
	// CellSize is how far it is from one cell to the next, in pixels. A tile that is
	// larger stands in the middle of the lower edge of its cell.
	CellSize api.Vec2
	// Rows has the number of the tile in every cell, from the top. Tile 1 is the first
	// frame of the sheet; 0 is an empty cell. Cells that are missing at the end of a row
	// are empty too.
	Rows [][]int
}

// mostTiles is how many cells a side of a map can have.
const mostTiles = 1000

// newTilemap is an empty map that is large enough to paint on.
func newTilemap() Tilemap {
	m := Tilemap{CellSize: api.Vec2{X: 16, Y: 16}}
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
	return api.Cell{X: int(math.Floor(p.X / m.CellSize.X)), Y: int(math.Floor(p.Y / m.CellSize.Y))}
}

// Corner returns the place of the top left corner of a cell, also in pixels.
func (m *Tilemap) Corner(at api.Cell) api.Vec2 {
	return api.Vec2{X: float64(at.X) * m.CellSize.X, Y: float64(at.Y) * m.CellSize.Y}
}

// Middle returns the place of the middle of a row that is some columns wide, also in
// pixels. That is where a map is when things are sorted by depth.
func (m *Tilemap) Middle(columns, row int) api.Vec2 {
	return api.Vec2{X: float64(columns) * m.CellSize.X / 2, Y: (float64(row) + 0.5) * m.CellSize.Y}
}

// Check says what is wrong with a map by itself.
func (m *Tilemap) Check() error {
	if w, h := m.CellSize.X, m.CellSize.Y; !(w >= 1 && h >= 1) || w != math.Trunc(w) || h != math.Trunc(h) {
		return fmt.Errorf("the size of a cell must be whole pixels, not %v by %v", w, h)
	}
	if columns, rows := m.Size(); columns > mostTiles || rows > mostTiles {
		return fmt.Errorf("a map of %d by %d is too large: the most is %d", columns, rows, mostTiles)
	}
	return m.CheckTiles(math.MaxInt)
}

// CheckTiles says which tiles are not there in a sheet with a number of frames.
func (m *Tilemap) CheckTiles(frames int) error {
	for _, row := range m.Rows {
		for _, tile := range row {
			if tile < 0 || tile > frames {
				return fmt.Errorf("there is no tile %d in the sheet %q: it has 1 to %d", tile, m.Sheet, frames)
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

package engine

import (
	"cmp"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// strips divides a map into parts that are each at one depth, counted from 0 at the
// back. Without a Projection they are its rows, and in an isometric one its diagonals.
type strips struct {
	tiles       *scene.Tilemap
	grid        scene.Matrix // from the grid that the map lies on to its picture
	right, down float64      // how much lower on the picture the next cell is, in pixels
	least       float64      // the same for the corner of the cell at the back
	step        float64      // from one strip to the next
}

func stripsOf(tiles *scene.Tilemap, grid scene.Matrix) strips {
	s := strips{tiles: tiles, grid: grid, right: grid.B * tiles.CellSize.X, down: grid.D * tiles.CellSize.Y}
	columns, rows := tiles.Size()
	s.least = min(0, s.right*float64(columns-1)) + min(0, s.down*float64(rows-1))
	s.step = stepOf(math.Abs(s.right), math.Abs(s.down))
	return s
}

// stepOf returns the smaller of two distances if the other is a multiple of it. For
// others it is a pixel: nobody sees a smaller difference in depth.
func stepOf(a, b float64) float64 {
	small, large := min(a, b), max(a, b)
	if small == 0 {
		return max(large, 1)
	}
	if small >= 1 && math.Abs(math.Remainder(large, small)) < 1e-6 {
		return small
	}
	return 1
}

func (s strips) lower(at api.Cell) float64 {
	return s.right*float64(at.X) + s.down*float64(at.Y) - s.least
}

// of returns the strip that a cell is in.
func (s strips) of(at api.Cell) int { return int(math.Round(s.lower(at) / s.step)) }

// all returns the strips that have a tile, and always the first.
func (s strips) all() []int {
	columns, rows := s.tiles.Size()
	end := 0
	for _, corner := range []api.Cell{{X: columns - 1}, {Y: rows - 1}, {X: columns - 1, Y: rows - 1}} {
		end = max(end, s.of(corner))
	}
	has := make([]bool, end+1)
	has[0] = true
	for y, row := range s.tiles.Rows {
		for x, tile := range row {
			if tile != 0 {
				has[s.of(api.Cell{X: x, Y: y})] = true
			}
		}
	}
	var all []int
	for strip, ok := range has {
		if ok {
			all = append(all, strip)
		}
	}
	return all
}

// middle returns the place on the picture that says how deep a strip is, in pixels.
func (s strips) middle(strip int) api.Vec2 {
	columns, rows := s.tiles.Size()
	end := s.tiles.Corner(api.Cell{X: columns, Y: rows})
	return api.Vec2{
		X: s.grid.Apply(api.Vec2{X: end.X / 2, Y: end.Y / 2}).X,
		Y: s.least + float64(strip)*s.step + (s.right+s.down)/2,
	}
}

// cells returns the cells between two others that are in a strip, or in any of them for
// allStrips. They go from the back to the front.
func (s strips) cells(strip int, from, to api.Cell) []api.Cell {
	var found []api.Cell
	if strip == allStrips {
		for y := from.Y; y <= to.Y; y++ {
			for x := from.X; x <= to.X; x++ {
				found = append(found, api.Cell{X: x, Y: y})
			}
		}
	} else {
		found = s.within(strip, from, to)
	}
	slices.SortStableFunc(found, func(a, b api.Cell) int { return cmp.Compare(s.lower(a), s.lower(b)) })
	return found
}

// within goes through the columns, and looks only where the strip crosses each.
func (s strips) within(strip int, from, to api.Cell) (found []api.Cell) {
	for x := from.X; x <= to.X; x++ {
		first, last := from.Y, to.Y
		if s.down != 0 {
			y := (float64(strip)*s.step + s.least - s.right*float64(x)) / s.down
			around := s.step / math.Abs(s.down)
			first, last = max(first, int(math.Floor(y-around))), min(last, int(math.Ceil(y+around)))
		}
		for y := first; y <= last; y++ {
			if at := (api.Cell{X: x, Y: y}); s.of(at) == strip {
				found = append(found, at)
			}
		}
	}
	return found
}

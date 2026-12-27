package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// The groups of tiles that something can bump into. A ledge is only in the way
// from above.
const (
	solid  = "solid"
	ledge  = "ledge"
	spikes = "spikes"
)

// hair is less than anything that can be seen. What stands exactly on a tile, or
// right next to one, is not in it.
const hair = 0.001

// box is how far something reaches from its position, in pixels.
type box struct{ Side, Top, Bottom float64 }

// touches says if two boxes overlap.
func (b box) touches(at script.Vec2, other box, there script.Vec2) bool {
	return at.X-b.Side < there.X+other.Side && at.X+b.Side > there.X-other.Side &&
		at.Y-b.Top < there.Y+other.Bottom && at.Y+b.Bottom > there.Y-other.Top
}

// across moves a box sideways, until there is something solid. It looks at every
// column on the way, so nothing is too fast for a wall.
func across(tiles script.Map, b box, at script.Vec2, by float64) (to script.Vec2, hit bool) {
	top, bottom := tiles.CellAt(script.Vec2{Y: at.Y - b.Top}).Y, tiles.CellAt(script.Vec2{Y: at.Y + b.Bottom - hair}).Y
	side, step := b.Side-hair, 1
	if by < 0 {
		side, step = -b.Side, -1
	}
	edge := at.X + side
	last := tiles.CellAt(script.Vec2{X: edge + by}).X
	for x := tiles.CellAt(script.Vec2{X: edge}).X; x != last; {
		x += step
		for y := top; y <= bottom; y++ {
			if isWall(tiles, script.Cell{X: x, Y: y}) {
				middle := tiles.Center(script.Cell{X: x, Y: y}).X
				return script.Vec2{X: middle - float64(step)*(half(tiles)+b.Side), Y: at.Y}, true
			}
		}
	}
	return script.Vec2{X: at.X + by, Y: at.Y}, false
}

// along moves a box up or down in the same way. On the way down, a ledge stops
// it too.
func along(tiles script.Map, b box, at script.Vec2, by float64) (to script.Vec2, hit bool) {
	left, right := tiles.CellAt(script.Vec2{X: at.X - b.Side}).X, tiles.CellAt(script.Vec2{X: at.X + b.Side - hair}).X
	reach, step := b.Bottom-hair, 1
	if by < 0 {
		reach, step = -b.Top, -1
	}
	edge := at.Y + reach
	last := tiles.CellAt(script.Vec2{Y: edge + by}).Y
	for y := tiles.CellAt(script.Vec2{Y: edge}).Y; y != last; {
		y += step
		for x := left; x <= right; x++ {
			cell := script.Cell{X: x, Y: y}
			if !isWall(tiles, cell) && !(step > 0 && tiles.In(cell, ledge)) {
				continue
			}
			middle := tiles.Center(cell).Y
			if step > 0 {
				return script.Vec2{X: at.X, Y: middle - half(tiles) - b.Bottom}, true
			}
			return script.Vec2{X: at.X, Y: middle + half(tiles) + b.Top}, true
		}
	}
	return script.Vec2{X: at.X, Y: at.Y + by}, false
}

// isWall says if a cell is solid. So is everything to the left and right of the
// map, but one can jump out at the top and fall out at the bottom.
func isWall(tiles script.Map, at script.Cell) bool {
	columns, _ := tiles.Size()
	return at.X < 0 || at.X >= columns || tiles.In(at, solid)
}

// inSpikes says if a box is in a tile with spikes.
func inSpikes(tiles script.Map, b box, at script.Vec2) bool {
	first := tiles.CellAt(script.Vec2{X: at.X - b.Side, Y: at.Y - b.Top})
	last := tiles.CellAt(script.Vec2{X: at.X + b.Side - hair, Y: at.Y + b.Bottom - hair})
	for y := first.Y; y <= last.Y; y++ {
		for x := first.X; x <= last.X; x++ {
			if tiles.In(script.Cell{X: x, Y: y}, spikes) {
				return true
			}
		}
	}
	return false
}

// half is half the size of a tile. A map does not say it, but the middle of the
// first cell is that far from the corner.
func half(tiles script.Map) float64 { return tiles.Center(script.Cell{}).X }

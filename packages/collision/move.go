package collision

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Walls is what stops something that moves. All of it can be left out.
type Walls struct {
	// Maps are tile maps, such as the ground and what stands on it. Positions are relative
	// to their entities, so those must be at the same place.
	Maps []script.Map
	// Solid has the groups of tiles that nothing gets into.
	Solid []string
	// Ledges has the groups of tiles that only stop what comes from above.
	Ledges []string
	// Edges are the sides of the first map that nothing gets out of.
	Edges Edges
	// Boxes are other things in the way, each where it is now: Box.At moves one.
	Boxes []Box
}

// Edges are sides of a map. Add them up for more than one: Left | Right.
type Edges int

const (
	Left Edges = 1 << iota
	Right
	Top
	Bottom

	AllEdges = Left | Right | Top | Bottom
)

// Hit is how a move went.
type Hit struct {
	Position script.Vec2 // where it ends
	// Which sides of what moved ran into something.
	Left, Right, Top, Bottom bool
}

// Move moves a box until something stops it, first sideways and then up or down.
// So it slides along walls. It looks at everything on the way: nothing is too
// fast for a wall. What the box is in already does not stop it.
func Move(walls Walls, box Box, from, by script.Vec2) Hit {
	hit := Hit{Position: from}
	if by.X != 0 {
		moved, stopped := walls.slide(box.At(hit.Position), by.X, sideways)
		hit.Position.X += moved
		hit.Left, hit.Right = stopped && by.X < 0, stopped && by.X > 0
	}
	if by.Y != 0 {
		moved, stopped := walls.slide(box.At(hit.Position), by.Y, upright)
		hit.Position.Y += moved
		hit.Top, hit.Bottom = stopped && by.Y < 0, stopped && by.Y > 0
	}
	return hit
}

// InTiles says if a box at a place is in a tile of one of the groups, such as
// spikes or water.
func InTiles(tiles script.Map, box Box, at script.Vec2, groups ...string) bool {
	b, hair := box.At(at), tileSize(tiles).X*hairs
	first := tiles.CellAt(script.Vec2{X: b.Min.X + hair, Y: b.Min.Y + hair})
	last := tiles.CellAt(script.Vec2{X: b.Max.X - hair, Y: b.Max.Y - hair})
	for y := first.Y; y <= last.Y; y++ {
		for x := first.X; x <= last.X; x++ {
			if inGroups(tiles, script.Cell{X: x, Y: y}, groups) {
				return true
			}
		}
	}
	return false
}

// hairs is a part of a tile that is less than anything one can see. What stands
// exactly on a tile, or right next to one, is not in it, also after rounding.
const hairs = 1e-4

// axis is one of the two directions. Moving along it is the same code for both.
type axis struct{ upright bool }

var sideways, upright = axis{}, axis{upright: true}

// split returns the part of v along the axis, and the part across it.
func (a axis) split(v script.Vec2) (along, across float64) {
	if a.upright {
		return v.Y, v.X
	}
	return v.X, v.Y
}

func (a axis) join(along, across float64) script.Vec2 {
	if a.upright {
		return script.Vec2{X: across, Y: along}
	}
	return script.Vec2{X: along, Y: across}
}

// slide returns how far a box gets along an axis, and if something stopped it.
func (w Walls) slide(b Box, by float64, a axis) (moved float64, stopped bool) {
	moved = by
	for i, tiles := range w.Maps {
		if i > 0 {
			w.Edges = 0
		}
		if far, hit := w.slideOnMap(tiles, b, by, a); hit && (!stopped || math.Abs(far) < math.Abs(moved)) {
			moved, stopped = far, true
		}
	}
	low, lowAcross := a.split(b.Min)
	high, highAcross := a.split(b.Max)
	for _, other := range w.Boxes {
		start, startAcross := a.split(other.Min)
		end, endAcross := a.split(other.Max)
		hair := (end - start) * hairs
		if lowAcross+hair >= endAcross || highAcross-hair <= startAcross {
			continue // it goes past
		}
		if by > 0 && start >= high-hair && start-high < moved {
			moved, stopped = max(start-high, 0), true
		} else if by < 0 && end <= low+hair && end-low > moved {
			moved, stopped = min(end-low, 0), true
		}
	}
	return moved, stopped
}

// slideOnMap goes through the rows of cells in front of the box, one by one.
func (w Walls) slideOnMap(tiles script.Map, b Box, by float64, a axis) (moved float64, stopped bool) {
	size, sizeAcross := a.split(tileSize(tiles))
	low, lowAcross := a.split(b.Min)
	high, highAcross := a.split(b.Max)
	hair, hairAcross := size*hairs, sizeAcross*hairs
	front, step := high-hair, 1
	if by < 0 {
		front, step = low+hair, -1
	}
	cell := func(along, across float64) (int, int) {
		at := tiles.CellAt(a.join(along, across))
		if a.upright {
			return at.Y, at.X
		}
		return at.X, at.Y
	}
	row, first := cell(front, lowAcross+hairAcross)
	_, last := cell(front, highAcross-hairAcross)
	end, _ := cell(front+by, lowAcross)
	for row != end {
		row += step
		for i := first; i <= last; i++ {
			at := script.Cell{X: row, Y: i}
			if a.upright {
				at = script.Cell{X: i, Y: row}
			}
			if !w.stops(tiles, at, a.upright && step > 0) {
				continue
			}
			if step > 0 {
				return max(float64(row)*size-high, 0), true
			}
			return min(float64(row+1)*size-low, 0), true
		}
	}
	return by, false
}

// stops says if a cell is in the way.
func (w Walls) stops(tiles script.Map, at script.Cell, falling bool) bool {
	columns, rows := tiles.Size()
	switch {
	case at.X < 0:
		return w.Edges&Left != 0
	case at.X >= columns:
		return w.Edges&Right != 0
	case at.Y < 0:
		return w.Edges&Top != 0
	case at.Y >= rows:
		return w.Edges&Bottom != 0
	}
	return inGroups(tiles, at, w.Solid) || falling && inGroups(tiles, at, w.Ledges)
}

func inGroups(tiles script.Map, at script.Cell, groups []string) bool {
	for _, group := range groups {
		if tiles.InGroup(at, group) {
			return true
		}
	}
	return false
}

// tileSize works out how large a tile is: the middle of the first one is half of
// that from the corner of the map.
func tileSize(tiles script.Map) script.Vec2 {
	half := tiles.Center(script.Cell{})
	return script.Vec2{X: 2 * half.X, Y: 2 * half.Y}
}

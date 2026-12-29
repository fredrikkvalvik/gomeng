package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// ground remembers which cells of the map are solid. Asking the map itself for
// hundreds of enemies in every update would take longer.
type ground struct {
	columns       int
	width, height float64 // units
	solid         []bool
}

// look reads the map if that has not been done yet, and says if there is one.
func (g *ground) look(ctx script.Context) bool {
	if g.solid != nil {
		return true
	}
	entity, ok := ctx.Find("Map")
	if !ok {
		return false
	}
	tiles, ok := entity.Map()
	if !ok {
		return false
	}
	columns, rows := tiles.Size()
	g.columns = columns
	g.width, g.height = float64(columns), float64(rows) // a tile is one unit
	for y := range rows {
		for x := range columns {
			g.solid = append(g.solid, tiles.InGroup(script.Cell{X: x, Y: y}, "solid"))
		}
	}
	return true
}

// round is how far from the middle of a tree or stone an enemy stays.
const round = 0.625

// keep moves a place onto the map, and out of trees and stones for those that do
// not fly. They then slip around them.
func (g *ground) keep(at script.Vec2, flies bool) script.Vec2 {
	at.X = min(max(at.X, edge), g.width-edge)
	at.Y = min(max(at.Y, edge), g.height-edge)
	x, y := int(at.X), int(at.Y)
	if flies || !g.solid[y*g.columns+x] {
		return at
	}
	middle := script.Vec2{X: float64(x) + 0.5, Y: float64(y) + 0.5}
	off := script.Vec2{X: at.X - middle.X + 0.001, Y: at.Y - middle.Y}
	if d := math.Hypot(off.X, off.Y); d < round {
		at = script.Vec2{X: middle.X + off.X/d*round, Y: middle.Y + off.Y/d*round}
	}
	return at
}

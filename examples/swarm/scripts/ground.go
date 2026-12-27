package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// ground remembers which cells of the map are solid. Asking the map itself for
// hundreds of enemies in every update would take longer.
type ground struct {
	columns       int
	width, height float64 // pixels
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
	end := tiles.Center(script.Cell{X: columns, Y: rows})
	g.width, g.height = end.X-tileSize/2, end.Y-tileSize/2
	for y := range rows {
		for x := range columns {
			g.solid = append(g.solid, tiles.In(script.Cell{X: x, Y: y}, "solid"))
		}
	}
	return true
}

// tileSize is that of the map, in pixels.
const tileSize = 16

// keep moves a place onto the map, and out of trees and stones for those that do
// not fly. They then slip around them.
func (g *ground) keep(at script.Vec2, flies bool) script.Vec2 {
	at.X = min(max(at.X, edge), g.width-edge)
	at.Y = min(max(at.Y, edge), g.height-edge)
	x, y := int(at.X/tileSize), int(at.Y/tileSize)
	if flies || !g.solid[y*g.columns+x] {
		return at
	}
	middle := script.Vec2{X: float64(x)*tileSize + tileSize/2, Y: float64(y)*tileSize + tileSize/2}
	off := script.Vec2{X: at.X - middle.X + 0.01, Y: at.Y - middle.Y}
	if d := math.Hypot(off.X, off.Y); d < 10 {
		at = script.Vec2{X: middle.X + off.X/d*10, Y: middle.Y + off.Y/d*10}
	}
	return at
}

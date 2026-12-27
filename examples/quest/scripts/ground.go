package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// solids are the names of the entities that nobody can walk through, and that the
// hero can use.
var solids = []string{"Person", "Thing", "Chest"}

// Feet are a box in the lower half of a figure of 16 by 16 pixels.
const (
	feetWide = 5 // to each side
	feetTop  = 1
	feetEnd  = 7
)

// canStand says if there is ground everywhere below the feet of a figure.
func canStand(tiles script.Map, at script.Vec2) bool {
	for _, corner := range []script.Vec2{
		{X: at.X - feetWide, Y: at.Y + feetTop}, {X: at.X + feetWide, Y: at.Y + feetTop},
		{X: at.X - feetWide, Y: at.Y + feetEnd}, {X: at.X + feetWide, Y: at.Y + feetEnd},
	} {
		cell := tiles.CellAt(corner)
		if tiles.In(cell, "wall") || tiles.In(cell, "water") {
			return false
		}
	}
	return true
}

// inTheWay says if a figure would stand in something solid.
func inTheWay(solid []script.Entity, at script.Vec2) bool {
	for _, other := range solid {
		p := other.Position()
		if math.Abs(p.X-at.X) < feetWide+7 && math.Abs(p.Y-at.Y) < 10 {
			return true
		}
	}
	return false
}

// solidThings returns everything that is in the way now.
func solidThings(ctx script.Context) []script.Entity {
	var found []script.Entity
	for _, name := range solids {
		for _, other := range ctx.FindAll(name) {
			if !other.Hidden() {
				found = append(found, other)
			}
		}
	}
	return found
}

// stand puts a figure somewhere. What is further down is in front, so the place
// from the top is also the layer. Windows have layers above 1000.
func stand(figure script.Entity, at script.Vec2) {
	figure.SetPosition(at)
	figure.SetLayer(int(at.Y))
}

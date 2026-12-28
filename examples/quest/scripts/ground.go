package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/collision"
)

// solid is the group of the entities that nobody can walk through, and that the
// hero can use.
const solid = "solid"

// feet are a box in the lower half of a figure, and thing is what something solid
// takes up. A tile is one unit, and has 16 pixels.
var (
	feet  = collision.Box{Min: script.Vec2{X: -5. / 16, Y: 1. / 16}, Max: script.Vec2{X: 5. / 16, Y: 7. / 16}}
	thing = collision.Box{Min: script.Vec2{X: -7. / 16, Y: -3. / 16}, Max: script.Vec2{X: 7. / 16, Y: 11. / 16}}
)

// ground is what stops everybody who walks: the map, and the trees if there are any.
// It is false without a map.
func ground(ctx script.Context) (collision.Walls, bool) {
	walls := collision.Walls{Solid: []string{"wall", "water"}, Edges: collision.AllEdges}
	for _, name := range []string{mapName, "Trees"} {
		if place, ok := ctx.Find(name); ok {
			if tiles, ok := place.Map(); ok {
				walls.Maps = append(walls.Maps, tiles)
			}
		}
	}
	return walls, len(walls.Maps) > 0
}

// solidThings returns everything that is in the way now.
func solidThings(ctx script.Context) []script.Entity {
	var found []script.Entity
	for _, other := range ctx.Group(solid) {
		if !other.Hidden() {
			found = append(found, other)
		}
	}
	return found
}

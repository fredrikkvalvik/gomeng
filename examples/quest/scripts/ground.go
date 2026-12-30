package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// solid is the group of the entities that the hero cannot walk through, and can use.
const solid = "solid"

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

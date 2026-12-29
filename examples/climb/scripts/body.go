package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/collision"
)

// The groups of tiles that something can bump into. A ledge is only in the way
// from above.
const (
	solid  = "solid"
	ledge  = "ledge"
	spikes = "spikes"
)

// walls is what stops the hero. One can jump out at the top of a map and fall
// out at the bottom, but not leave it at the sides.
func walls(tiles script.Map) collision.Walls {
	return collision.Walls{Maps: []script.Map{tiles}, Solid: []string{solid}, Ledges: []string{ledge}, Edges: collision.Left | collision.Right}
}

// isWall says if a cell is solid, or beside the map.
func isWall(tiles script.Map, at script.Cell) bool {
	columns, _ := tiles.Size()
	return at.X < 0 || at.X >= columns || tiles.InGroup(at, solid)
}

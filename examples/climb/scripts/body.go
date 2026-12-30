package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// The groups of tiles that something can bump into. A ledge is only in the way
// from above.
const (
	solid  = "solid"
	ledge  = "ledge"
	spikes = "spikes"
)

// isWall says if a cell is solid, or beside the map.
func isWall(tiles script.Map, at script.Cell) bool {
	columns, _ := tiles.Size()
	return at.X < 0 || at.X >= columns || tiles.InGroup(at, solid)
}

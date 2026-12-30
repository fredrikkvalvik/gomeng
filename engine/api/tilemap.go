package api

// Cell is a place in a grid: X columns from the left and Y rows from the top,
// both counted from 0.
type Cell struct{ X, Y int }

// Map is the Tilemap of an entity, for scripts. Positions are relative to that
// entity, so they are right for what moves with the map.
type Map interface {
	// Size is how many columns and rows there are.
	Size() (columns, rows int)
	// Tile returns the number of the tile in a cell. It is 0 for an empty cell and
	// outside of the map.
	Tile(at Cell) int
	SetTile(at Cell, tile int)
	// InGroup says if the tile in a cell belongs to a group of the map's sheet. An empty
	// cell is in none.
	InGroup(at Cell, group string) bool
	// Version is another value whenever the tiles or their groups may have changed, for code
	// that works something out from the whole map. Compare it with ==.
	Version() any

	// CellAt returns the cell at a position. It can be outside of the map.
	CellAt(p Vec2) Cell
	// Center returns the position of the middle of a cell.
	Center(at Cell) Vec2

	// Path returns the cells to go through, one step at a time, without the first
	// and with the last. It is the cheapest way there is, or false if there is
	// none.
	Path(from, to Cell, rules PathRules) ([]Cell, bool)
	// Reach returns all cells that can be reached for at most that cost, the
	// cheapest first, without the one it starts from.
	Reach(from Cell, most float64, rules PathRules) []Cell
}

// PathRules says how something moves over a map. Without rules, every step
// costs 1 and nothing is in the way.
type PathRules struct {
	// Costs says what a step onto a tile of a group costs. If a tile is in more
	// than one of them, the highest counts.
	Costs map[string]float64
	// Walls has the groups that cannot be entered.
	Walls []string
	// Maps are more maps that count, with the same cells. A cell costs the most that
	// one of them says, and is a wall if one of them has a wall there.
	Maps []Map
	// Blocked has more cells that cannot be entered.
	Blocked []Cell
	// Diagonal allows steps to all eight neighbours. A diagonal one costs about 1.4
	// times as much, and does not cut the corner of something in the way.
	Diagonal bool
}

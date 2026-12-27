package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// cellSize is how large the cells of a grid are, in units.
const cellSize = 1.5

// grid sorts enemies by where they are. Without it, every shot would have to
// look at every enemy. It has their places in the list, and is only right until
// the list changes.
//
// The Space in packages/collision does this for most games. Here, every enemy
// looks at its neighbours in every update. This grid is made for that: crowd
// stops after a few of them.
type grid struct {
	columns, rows int
	cells         [][]int
}

func (g *grid) sort(foes []foe, width, height float64) {
	if g.cells == nil {
		g.columns, g.rows = int(width/cellSize)+1, int(height/cellSize)+1
		g.cells = make([][]int, g.columns*g.rows)
	}
	for i := range g.cells {
		if len(g.cells[i]) > 0 {
			g.cells[i] = g.cells[i][:0]
		}
	}
	for i := range foes {
		c := g.cell(foes[i].At)
		g.cells[c] = append(g.cells[c], i)
	}
}

// cell returns the number of the cell at a place, or of the closest one.
func (g *grid) cell(at script.Vec2) int {
	x, y := int(at.X/cellSize), int(at.Y/cellSize)
	return min(max(y, 0), g.rows-1)*g.columns + min(max(x, 0), g.columns-1)
}

// near returns the enemies in all cells that a circle touches.
func (g *grid) near(at script.Vec2, radius float64) []int {
	var all []int
	if g.cells == nil {
		return all
	}
	first := g.cell(script.Vec2{X: at.X - radius, Y: at.Y - radius})
	last := g.cell(script.Vec2{X: at.X + radius, Y: at.Y + radius})
	for y := first / g.columns; y <= last/g.columns; y++ {
		for x := first % g.columns; x <= last%g.columns; x++ {
			if cell := g.cells[y*g.columns+x]; len(cell) > 0 {
				all = append(all, cell...)
			}
		}
	}
	return all
}

// crowd returns how the enemies in the same cell push one away, in units per
// second. It looks at a few of them only: in a dense crowd, that is enough.
func (g *grid) crowd(foes []foe, f *foe) script.Vec2 {
	var push script.Vec2
	looked := 0
	for _, i := range g.cells[g.cell(f.At)] {
		x, y := f.At.X-foes[i].At.X, f.At.Y-foes[i].At.Y
		if x == 0 && y == 0 {
			continue // it is the same one
		}
		if x < apart && x > -apart && y < apart && y > -apart {
			push.X += x * 3
			push.Y += y * 3
		}
		if looked++; looked == 6 {
			break
		}
	}
	return push
}

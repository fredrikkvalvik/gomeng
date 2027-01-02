package api

import (
	"fmt"
	"math"
)

// Grid is the size of what Mesh.Grid makes. The middle of it is that of the mesh. Its columns
// go to the right, along X, and its rows toward the viewer, along Z.
type Grid struct {
	Columns, Rows int
	Square        float64 // how wide each square is
	Bottom        float64 // the height that walls go down to where there is no square next to them
}

// square is what the function of a Grid says about one.
type square struct {
	height float64
	color  Color
}

func (s square) isThere() bool { return s.color.A > 0 }

// Grid adds a surface of flat squares with walls where their heights differ. It calls look once
// for each square, to know its height and color. A square whose color is empty is a hole.
//
// To know where there are walls, it also asks for the squares just outside of the grid: for those
// at -1, and at Columns and Rows. So grids that are next to each other fit, if look says the same
// for all of them. A wall has the color of the higher square, and belongs to the grid that has it.
func (m *Mesh) Grid(g Grid, look func(column, row int) (height float64, color Color)) {
	if g.Square <= 0 {
		panic("a Grid needs a Square above 0")
	}
	wide := g.Columns + 2
	squares := make([]square, wide*(g.Rows+2)) // with those around the grid
	for row := -1; row <= g.Rows; row++ {
		for column := -1; column <= g.Columns; column++ {
			if (row < 0 || row == g.Rows) && (column < 0 || column == g.Columns) {
				continue // it only touches the grid in a corner
			}
			height, color := look(column, row)
			if math.IsNaN(height) || math.IsInf(height, 0) {
				panic(fmt.Sprintf("the height of the square %d, %d in a Grid is %v", column, row, height))
			}
			squares[(row+1)*wide+column+1] = square{height, color}
		}
	}
	half := g.Square / 2
	right, front := Vec3{X: half}, Vec3{Z: half}
	for row := range g.Rows {
		for column := range g.Columns {
			at := (row+1)*wide + column + 1
			here := squares[at]
			if !here.isThere() {
				continue
			}
			middle := Vec3{X: (float64(2*column-g.Columns) + 1) * half, Y: here.height, Z: (float64(2*row-g.Rows) + 1) * half}
			m.side(middle, front, right, here.color)
			for _, next := range [...]struct {
				square      square
				out, across Vec3 // across goes to the right, as seen from out there
			}{
				{squares[at+1], right, front.Mul(-1)},
				{squares[at-1], right.Mul(-1), front},
				{squares[at+wide], front, right},
				{squares[at-wide], front.Mul(-1), right.Mul(-1)},
			} {
				low := g.Bottom
				if next.square.isThere() {
					low = next.square.height
				}
				if low < here.height {
					up := Vec3{Y: (here.height - low) / 2}
					m.side(middle.Add(next.out).Sub(up), next.across, up, here.color)
				}
			}
		}
	}
}

// Add copies the triangles of another mesh into this one, moved by some distance.
func (m *Mesh) Add(other *Mesh, by Vec3) {
	m.change()
	first := uint32(len(m.points))
	points, corners := other.Parts()
	for _, p := range points {
		p.At = p.At.Add(by)
		m.points = append(m.points, p)
	}
	for _, corner := range corners {
		m.corners = append(m.corners, first+corner)
	}
}

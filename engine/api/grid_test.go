package api

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// area returns how large the sides of a mesh are that look in a direction.
func area(m *Mesh, out Vec3) (sum float64) {
	points, corners := m.Parts()
	for i := 0; i < len(corners); i += 3 {
		a, b, c := points[corners[i]], points[corners[i+1]], points[corners[i+2]]
		if size := b.At.Sub(a.At).Cross(c.At.Sub(a.At)); size.Unit().Dot(out) > 0.999 && a.Normal.Dot(out) > 0.999 {
			sum += size.Length() / 2
		}
	}
	return sum
}

// around are the directions of walls: to the right, to the left, to the front and to the back.
var around = [4]Vec3{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}}

func walls(m *Mesh) (areas [4]float64) {
	for i, out := range around {
		areas[i] = area(m, out)
	}
	return areas
}

// land returns a function for Grid from rows of heights, where a dot is a hole.
func land(rows ...string) func(x, y int) (float64, Color) {
	return func(x, y int) (float64, Color) {
		if y < 0 || y >= len(rows) || x < 0 || x >= len(rows[y]) || rows[y][x] == '.' {
			return 0, Color{}
		}
		return float64(rows[y][x] - '0'), moss
	}
}

func TestGridOfSquares(t *testing.T) {
	m := NewMesh()
	m.Grid(Grid{Columns: 3, Rows: 2, Square: 2}, land("133", "131"))
	assert.InDelta(t, 6*4, area(m, Vec3{Y: 1}), 1e-9)
	assert.Zero(t, area(m, Vec3{Y: -1}), "nobody sees it from below")
	// To the right: 3 at the end of the first row, 2 inside the second and 1 at its end.
	assert.Equal(t, [4]float64{2 * (3 + 2 + 1), 2 * (1 + 2 + 1 + 2), 2 * (2 + 1 + 3 + 1), 2 * (1 + 3 + 3)}, walls(m))
	points, _ := m.Parts()
	for _, p := range points {
		assert.LessOrEqual(t, math.Abs(p.At.X), 3.0)
		assert.LessOrEqual(t, math.Abs(p.At.Z), 2.0)
	}
}

func TestHolesInAGrid(t *testing.T) {
	m := NewMesh()
	m.Grid(Grid{Columns: 3, Rows: 3, Square: 1, Bottom: -1}, land("111", "1.1", "111"))
	assert.InDelta(t, 8, area(m, Vec3{Y: 1}), 1e-9)
	assert.Equal(t, [4]float64{8, 8, 8, 8}, walls(m), "3 squares outside and 1 inside, which go down to the bottom")
}

func TestGridsFitTogether(t *testing.T) {
	rows := []string{"1324", "2.13", "3312", "1234"}
	whole := NewMesh()
	whole.Grid(Grid{Columns: 4, Rows: 4, Square: 1}, land(rows...))

	pieces := NewMesh()
	for _, at := range [][2]int{{0, 0}, {2, 0}, {0, 2}, {2, 2}} {
		piece := NewMesh()
		piece.Grid(Grid{Columns: 2, Rows: 2, Square: 1}, func(x, y int) (float64, Color) { return land(rows...)(at[0]+x, at[1]+y) })
		pieces.Add(piece, Vec3{X: float64(at[0]) - 1, Z: float64(at[1]) - 1})
	}
	places := func(m *Mesh) (all []MeshPoint) {
		points, corners := m.Parts()
		for _, c := range corners {
			all = append(all, points[c])
		}
		return all
	}
	assert.ElementsMatch(t, places(whole), places(pieces))
}

func TestWhatAGridAsksFor(t *testing.T) {
	asked := map[[2]int]int{}
	NewMesh().Grid(Grid{Columns: 2, Rows: 1, Square: 1}, func(x, y int) (float64, Color) { asked[[2]int{x, y}]++; return 0, moss })
	assert.Equal(t, map[[2]int]int{{0, 0}: 1, {1, 0}: 1, {-1, 0}: 1, {2, 0}: 1, {0, -1}: 1, {1, -1}: 1, {0, 1}: 1, {1, 1}: 1}, asked)
}

func TestWrongGrids(t *testing.T) {
	flat := func(x, y int) (float64, Color) { return 0, moss }
	assert.PanicsWithValue(t, "a Grid needs a Square above 0", func() { NewMesh().Grid(Grid{Columns: 1, Rows: 1}, flat) })
	assert.PanicsWithValue(t, "the height of the square 0, -1 in a Grid is NaN", func() {
		NewMesh().Grid(Grid{Columns: 1, Rows: 1, Square: 1}, func(x, y int) (float64, Color) { return math.NaN(), moss })
	})
	m := NewMesh()
	m.Grid(Grid{Square: 1}, flat)
	_, corners := m.Parts()
	require.Empty(t, corners)
	m.Shape()
	assert.Panics(t, func() { m.Grid(Grid{Columns: 1, Rows: 1, Square: 1}, flat) })
	assert.Panics(t, func() { m.Add(NewMesh(), Vec3{}) })
}

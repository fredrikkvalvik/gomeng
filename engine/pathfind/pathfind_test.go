package pathfind

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// draw makes a grid of a picture, where # is a wall and a digit is a cost. The
// way is from a to b.
func draw(diagonal bool, lines ...string) (g *Grid, from, to api.Cell) {
	g = &Grid{Columns: len(lines[0]), Rows: len(lines), Diagonal: diagonal}
	for y, line := range lines {
		for x, r := range line {
			cost := 1.0
			switch {
			case r == '#':
				cost = Wall
			case r == 'a':
				from = api.Cell{X: x, Y: y}
			case r == 'b':
				to = api.Cell{X: x, Y: y}
			case r >= '0' && r <= '9':
				cost = float64(r - '0')
			}
			g.Costs = append(g.Costs, cost)
		}
	}
	return g, from, to
}

func (g *Grid) price(from api.Cell, path []api.Cell) (sum float64) {
	for _, c := range path {
		i, _ := g.index(c)
		if c.X != from.X && c.Y != from.Y {
			sum += g.Costs[i] * math.Sqrt2
		} else {
			sum += g.Costs[i]
		}
		from = c
	}
	return sum
}

func TestPath(t *testing.T) {
	for _, test := range []struct {
		name     string
		diagonal bool
		cost     float64
		lines    []string
	}{
		{"straight", false, 3, []string{"a..b"}},
		{"around", false, 6, []string{"a#b", ".#.", "..."}},
		{"through mud", false, 4, []string{"a2.b", "####"}},
		{"around mud", false, 5, []string{"a9.b", "...."}},
		{"free ways", false, 1, []string{"a0000b"}},
		{"diagonal", true, 2 * math.Sqrt2, []string{"a..", "...", "..b"}},
		{"not across a corner", true, 2, []string{"a#", ".b"}},
	} {
		g, from, to := draw(test.diagonal, test.lines...)
		path, ok := g.Path(from, to)
		require.True(t, ok, test.name)
		assert.Equal(t, to, path[len(path)-1], test.name)
		assert.InDelta(t, test.cost, g.price(from, path), 1e-9, test.name)
	}
}

func TestNoPath(t *testing.T) {
	g, from, to := draw(true, "a#b", "##.")
	_, ok := g.Path(from, to)
	assert.False(t, ok)
	_, ok = g.Path(from, api.Cell{X: 1})
	assert.False(t, ok, "it ends in a wall")
	_, ok = g.Path(from, api.Cell{X: 3})
	assert.False(t, ok, "it ends outside")
	path, ok := g.Path(from, from)
	assert.True(t, ok)
	assert.Empty(t, path)
}

func TestReach(t *testing.T) {
	g, from, _ := draw(false, ".a3.", "#...")
	assert.Equal(t, []api.Cell{{X: 0}, {X: 1, Y: 1}, {X: 2, Y: 1}}, g.Reach(from, 2))
	assert.Len(t, g.Reach(from, 100), 6)
	assert.Empty(t, g.Reach(from, 0))
	assert.Empty(t, g.Reach(api.Cell{X: -1}, 5))
}

// One operation is 100 ways through a map as large as a screen. The plan wants
// them in 2 ms.
func BenchmarkPaths100(b *testing.B) {
	lines := []string{"a" + strings.Repeat(".", 39)}
	for y := 1; y < 22; y++ {
		if y%4 == 2 { // walls with a gap on alternating sides
			wall := strings.Repeat("#", 36)
			if y%8 == 2 {
				lines = append(lines, wall+"....")
			} else {
				lines = append(lines, "...."+wall)
			}
		} else {
			lines = append(lines, strings.Repeat(".", 40))
		}
	}
	lines = append(lines, strings.Repeat(".", 39)+"b")
	g, from, to := draw(false, lines...)
	for b.Loop() {
		for range 100 {
			g.Path(from, to)
		}
	}
}

// Package pathfind finds the cheapest ways through a grid.
package pathfind

import (
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Wall is the cost of a cell that cannot be entered.
var Wall = math.Inf(1)

// Grid is what there is to move through.
type Grid struct {
	Columns, Rows int
	Costs         []float64 // of a step onto each cell, row by row; at least 0
	Diagonal      bool      // steps to all eight neighbours are allowed
}

func (g *Grid) index(c api.Cell) (int, bool) {
	return c.Y*g.Columns + c.X, c.X >= 0 && c.Y >= 0 && c.X < g.Columns && c.Y < g.Rows
}

func (g *Grid) cell(i int) api.Cell { return api.Cell{X: i % g.Columns, Y: i / g.Columns} }

// Path returns the cells of the cheapest way, without from. It is false if
// there is no way.
func (g *Grid) Path(from, to api.Cell) ([]api.Cell, bool) {
	start, ok := g.index(from)
	goal, there := g.index(to)
	if !ok || !there {
		return nil, false
	}
	if start == goal {
		return nil, true
	}
	if g.Costs[goal] == Wall {
		return nil, false
	}
	s := g.search(start, goal, math.Inf(1))
	if s.from[goal] < 0 {
		return nil, false
	}
	var path []api.Cell
	for at := goal; at != start; at = int(s.from[at]) {
		path = append(path, g.cell(at))
	}
	slices.Reverse(path)
	return path, true
}

// Reach returns the cells that cost at most that much to get to, the cheapest
// first, without from.
func (g *Grid) Reach(from api.Cell, most float64) []api.Cell {
	start, ok := g.index(from)
	if !ok {
		return nil
	}
	var cells []api.Cell
	for _, i := range g.search(start, -1, most).done {
		if i != start {
			cells = append(cells, g.cell(i))
		}
	}
	return cells
}

// search is what is known while looking for a way.
type search struct {
	cost []float64 // of the cheapest way to a cell so far
	from []int32   // the cell before it on that way, or -1
	done []int     // without a goal: the cells that were reached, the cheapest first
	open []step    // a heap of the cells to look at next
}

// step is a cell that can be reached.
type step struct {
	cell        int
	cost, guess float64 // guess is the cost to the goal by this way, at least
}

func (a step) before(b step) bool {
	if a.guess != b.guess {
		return a.guess < b.guess
	}
	if a.cost != b.cost {
		return a.cost > b.cost // closer to the goal
	}
	return a.cell < b.cell // so that the same grid always gives the same way
}

var neighbours = [8]api.Cell{{X: 1}, {Y: 1}, {X: -1}, {Y: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}, {X: -1, Y: -1}, {X: 1, Y: -1}}

// search goes from start until it gets to goal, or if that is -1, to
// everything that costs at most that much. This is A*.
func (g *Grid) search(start, goal int, most float64) *search {
	s := &search{cost: make([]float64, len(g.Costs)), from: make([]int32, len(g.Costs)), open: make([]step, 0, 2*(g.Columns+g.Rows))}
	for i := range s.cost {
		s.cost[i], s.from[i] = math.Inf(1), -1
	}
	// No way is cheaper than the cheapest cell for every step left.
	cheapest := 0.0
	var to api.Cell
	if goal >= 0 {
		cheapest, to = slices.Min(g.Costs), g.cell(goal)
	}
	left := func(c api.Cell) float64 {
		if cheapest == 0 {
			return 0
		}
		x, y := math.Abs(float64(to.X-c.X)), math.Abs(float64(to.Y-c.Y))
		if g.Diagonal {
			return cheapest * (max(x, y) + (math.Sqrt2-1)*min(x, y))
		}
		return cheapest * (x + y)
	}
	count := 4
	if g.Diagonal {
		count = 8
	}
	s.cost[start] = 0
	s.push(step{cell: start})
	for len(s.open) > 0 {
		at := s.pop()
		if at.cost > s.cost[at.cell] {
			continue // a cheaper way was found since
		}
		if at.cell == goal {
			break
		}
		if goal < 0 {
			s.done = append(s.done, at.cell)
		}
		here := g.cell(at.cell)
		for i, by := range neighbours[:count] {
			next := api.Cell{X: here.X + by.X, Y: here.Y + by.Y}
			cell, ok := g.index(next)
			if !ok || g.Costs[cell] == Wall {
				continue
			}
			cost := g.Costs[cell]
			if i >= 4 {
				if g.Costs[at.cell+by.X] == Wall || g.Costs[at.cell+by.Y*g.Columns] == Wall {
					continue // it would cut a corner
				}
				cost *= math.Sqrt2
			}
			if cost += at.cost; cost < s.cost[cell] && cost <= most {
				s.cost[cell], s.from[cell] = cost, int32(at.cell)
				s.push(step{cell, cost, cost + left(next)})
			}
		}
	}
	return s
}

func (s *search) push(new step) {
	s.open = append(s.open, new)
	i := len(s.open) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if !new.before(s.open[parent]) {
			break
		}
		s.open[i] = s.open[parent]
		i = parent
	}
	s.open[i] = new
}

func (s *search) pop() step {
	first, last := s.open[0], len(s.open)-1
	moved := s.open[last]
	s.open = s.open[:last]
	if last == 0 {
		return first
	}
	i := 0
	for {
		child := 2*i + 1
		if child+1 < last && s.open[child+1].before(s.open[child]) {
			child++
		}
		if child >= last || !s.open[child].before(moved) {
			s.open[i] = moved
			return first
		}
		s.open[i] = s.open[child]
		i = child
	}
}

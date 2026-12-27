package collision

import (
	"math"
	"sort"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Space remembers where many things are, and finds the ones near a place without
// looking at all of them. K is how the game knows them, such as the ID of an
// entity or a place in a list. Fill it again in every update in which things
// have moved: that is cheap.
type Space[K comparable] struct {
	cell   float64
	cells  map[script.Cell][]int // indexes in things
	things []thing[K]
	reach  float64 // how far the largest shape reaches from its position
}

type thing[K comparable] struct {
	key   K
	shape Shape
	at    script.Vec2
}

// NewSpace makes an empty space, divided into squares. A good size for them is a
// bit more than that of most things in it.
func NewSpace[K comparable](cell float64) *Space[K] {
	return &Space[K]{cell: cell, cells: map[script.Cell][]int{}}
}

// Clear takes everything out.
func (s *Space[K]) Clear() {
	for at, cell := range s.cells {
		s.cells[at] = cell[:0]
	}
	s.things, s.reach = s.things[:0], 0
}

// Add puts something in.
func (s *Space[K]) Add(key K, shape Shape, at script.Vec2) {
	b := shape.Bounds()
	s.reach = max(s.reach, -b.Min.X, -b.Min.Y, b.Max.X, b.Max.Y)
	c := s.cellAt(at.X, at.Y)
	s.cells[c] = append(s.cells[c], len(s.things))
	s.things = append(s.things, thing[K]{key, shape, at})
}

func (s *Space[K]) cellAt(x, y float64) script.Cell {
	return script.Cell{X: int(math.Floor(x / s.cell)), Y: int(math.Floor(y / s.cell))}
}

// Within returns everything whose position is at most that far from a place, the
// closest first.
func (s *Space[K]) Within(at script.Vec2, radius float64) []K {
	var found []int
	var far []float64
	s.visit(at, Circle{Radius: radius}.Bounds(), func(i int) {
		if d := Distance(at, s.things[i].at); d <= radius {
			found, far = append(found, i), append(far, d)
		}
	})
	sort.Sort(byDistance{found, far})
	keys := make([]K, len(found))
	for i, t := range found {
		keys[i] = s.things[t].key
	}
	return keys
}

// Nearest returns what is closest to a place, if anything is at most that far
// away.
func (s *Space[K]) Nearest(at script.Vec2, radius float64) (key K, ok bool) {
	closest := radius
	s.visit(at, Circle{Radius: radius}.Bounds(), func(i int) {
		if d := Distance(at, s.things[i].at); d < closest || !ok && d <= closest {
			key, closest, ok = s.things[i].key, d, true
		}
	})
	return key, ok
}

// Touching returns everything that overlaps a shape at a place, in the order in
// which it was added within each square.
func (s *Space[K]) Touching(shape Shape, at script.Vec2) []K {
	var keys []K
	b := shape.Bounds()
	b.Min.X, b.Min.Y = b.Min.X-s.reach, b.Min.Y-s.reach
	b.Max.X, b.Max.Y = b.Max.X+s.reach, b.Max.Y+s.reach
	s.visit(at, b, func(i int) {
		if t := s.things[i]; Overlap(shape, at, t.shape, t.at) {
			keys = append(keys, t.key)
		}
	})
	return keys
}

// visit calls f for everything in the squares that a box at a place covers.
func (s *Space[K]) visit(at script.Vec2, b Box, f func(i int)) {
	b = b.At(at)
	first, last := s.cellAt(b.Min.X, b.Min.Y), s.cellAt(b.Max.X, b.Max.Y)
	if (last.X-first.X+1)*(last.Y-first.Y+1) > len(s.things) {
		for i := range s.things {
			f(i) // fewer things than squares
		}
		return
	}
	for y := first.Y; y <= last.Y; y++ {
		for x := first.X; x <= last.X; x++ {
			for _, i := range s.cells[script.Cell{X: x, Y: y}] {
				f(i)
			}
		}
	}
}

// byDistance sorts indexes by how far away they are.
type byDistance struct {
	found []int
	far   []float64
}

func (b byDistance) Len() int { return len(b.found) }

func (b byDistance) Less(i, j int) bool {
	if b.far[i] != b.far[j] {
		return b.far[i] < b.far[j]
	}
	return b.found[i] < b.found[j]
}

func (b byDistance) Swap(i, j int) {
	b.found[i], b.found[j] = b.found[j], b.found[i]
	b.far[i], b.far[j] = b.far[j], b.far[i]
}

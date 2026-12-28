package collision_test

import (
	"math"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/collision"
)

type vec = script.Vec2

// tiles is a map of tiles of 1 by 1: # is solid, and - a ledge.
type tiles struct {
	script.Map
	rows []string
}

func (m tiles) Size() (columns, rows int) { return len(m.rows[0]), len(m.rows) }

func (m tiles) In(at script.Cell, group string) bool {
	columns, rows := m.Size()
	if at.X < 0 || at.Y < 0 || at.X >= columns || at.Y >= rows {
		return false
	}
	return m.rows[at.Y][at.X] == map[string]byte{"solid": '#', "ledge": '-'}[group]
}

func (m tiles) CellAt(p vec) script.Cell {
	return script.Cell{X: int(math.Floor(p.X)), Y: int(math.Floor(p.Y))}
}

func (m tiles) Center(at script.Cell) vec { return vec{X: float64(at.X) + 0.5, Y: float64(at.Y) + 0.5} }

func TestMove(t *testing.T) {
	walls := collision.Walls{
		Maps: []script.Map{tiles{rows: []string{
			"......",
			"......",
			"......",
			".--...",
			"######",
		}}, tiles{rows: []string{ // a smaller one, whose edges do not count
			"....",
			"...#",
		}}},
		Solid: []string{"solid"}, Ledges: []string{"ledge"}, Edges: collision.Left | collision.Right,
	}
	box := collision.Size(0.8, 1)
	for name, test := range map[string]struct {
		from, by vec
		want     collision.Hit
	}{
		"free":                   {vec{X: 1.5, Y: 1.5}, vec{X: 0.5, Y: 0.25}, collision.Hit{Position: vec{X: 2, Y: 1.75}}},
		"into a wall":            {vec{X: 1.5, Y: 1.5}, vec{X: 9}, collision.Hit{Position: vec{X: 2.6, Y: 1.5}, Right: true}},
		"from the other side":    {vec{X: 5.5, Y: 1.5}, vec{X: -9}, collision.Hit{Position: vec{X: 4.4, Y: 1.5}, Left: true}},
		"along the floor":        {vec{X: 4.5, Y: 3.5}, vec{X: 0.5, Y: 1}, collision.Hit{Position: vec{X: 5, Y: 3.5}, Bottom: true}},
		"onto a ledge":           {vec{X: 1.5, Y: 1.5}, vec{Y: 9}, collision.Hit{Position: vec{X: 1.5, Y: 2.5}, Bottom: true}},
		"up through a ledge":     {vec{X: 1.5, Y: 3.5}, vec{Y: -2}, collision.Hit{Position: vec{X: 1.5, Y: 1.5}}},
		"from inside a ledge":    {vec{X: 1.5, Y: 3}, vec{Y: 9}, collision.Hit{Position: vec{X: 1.5, Y: 3.5}, Bottom: true}},
		"up into something":      {vec{X: 3.5, Y: 3.5}, vec{Y: -3}, collision.Hit{Position: vec{X: 3.5, Y: 2.5}, Top: true}},
		"to the edge":            {vec{X: 1.5, Y: 0.5}, vec{X: -9}, collision.Hit{Position: vec{X: 0.4, Y: 0.5}, Left: true}},
		"out at the open top":    {vec{X: 1.5, Y: 0.5}, vec{Y: -3}, collision.Hit{Position: vec{X: 1.5, Y: -2.5}}},
		"past a corner it meets": {vec{X: 2.6, Y: 0.5}, vec{X: 2}, collision.Hit{Position: vec{X: 4.6, Y: 0.5}}},
	} {
		got := collision.Move(walls, box, test.from, test.by)
		assert.InDelta(t, test.want.Position.X, got.Position.X, 1e-9, name)
		assert.InDelta(t, test.want.Position.Y, got.Position.Y, 1e-9, name)
		got.Position = test.want.Position
		assert.Equal(t, test.want, got, name)
	}
}

func TestMoveStaysWhereItStopped(t *testing.T) {
	walls := collision.Walls{Maps: []script.Map{tiles{rows: []string{"...", "...", "###"}}}, Solid: []string{"solid"}, Edges: collision.AllEdges}
	box, at := collision.Size(0.7, 0.9), vec{X: 1.1, Y: 0.6}
	for range 100 {
		at = collision.Move(walls, box, at, vec{X: 0.13, Y: 0.17}).Position
	}
	assert.InDelta(t, 2.65, at.X, 1e-9)
	assert.InDelta(t, 1.55, at.Y, 1e-9)
}

func TestMoveBetweenBoxes(t *testing.T) {
	stone := collision.Size(2, 2).At(vec{X: 5})
	walls := collision.Walls{Boxes: []collision.Box{collision.Size(2, 2).At(vec{X: 9}), stone}}
	box := collision.Size(1, 1)
	assert.Equal(t, collision.Hit{Position: vec{X: 3.5}, Right: true}, collision.Move(walls, box, vec{}, vec{X: 20}), "the closest one counts")
	assert.Equal(t, collision.Hit{Position: vec{X: 3.5, Y: 1}, Right: true}, collision.Move(walls, box, vec{X: 3.5}, vec{X: 1, Y: 1}), "it slides along")
	assert.Equal(t, collision.Hit{Position: vec{X: 20, Y: 1.5}}, collision.Move(walls, box, vec{Y: 1.5}, vec{X: 20}), "it goes right below them")
	assert.Equal(t, collision.Hit{Position: vec{X: 6.5}}, collision.Move(walls, box, vec{X: 5}, vec{X: 1.5}), "it can get out")
}

func TestInTiles(t *testing.T) {
	m := tiles{rows: []string{"..", ".#"}}
	box := collision.Size(1, 1)
	assert.False(t, collision.InTiles(m, box, vec{X: 0.5, Y: 1.5}, "solid"), "right next to it")
	assert.True(t, collision.InTiles(m, box, vec{X: 0.6, Y: 0.6}, "ledge", "solid"))
}

func TestOverlap(t *testing.T) {
	box, ball := collision.Size(2, 2), collision.Circle{Radius: 1}
	assert.True(t, collision.Overlap(box, vec{}, box, vec{X: 1.9, Y: 1.9}))
	assert.False(t, collision.Overlap(box, vec{}, box, vec{X: 2}), "they only touch")
	assert.True(t, collision.Overlap(ball, vec{}, ball, vec{X: 1.4, Y: 1.4}))
	assert.False(t, collision.Overlap(ball, vec{}, ball, vec{X: 1.5, Y: 1.5}))
	assert.True(t, collision.Overlap(ball, vec{}, box, vec{X: 1.9}))
	assert.False(t, collision.Overlap(box, vec{}, ball, vec{X: 1.8, Y: 1.8}), "the corner is further away")
}

func TestSpace(t *testing.T) {
	s := collision.NewSpace[string](2)
	s.Add("far", collision.Circle{Radius: 1}, vec{X: -7, Y: 3})
	s.Add("near", collision.Circle{Radius: 1}, vec{X: 1, Y: 1})
	s.Add("large", collision.Size(12, 1), vec{X: 9})
	assert.Equal(t, []string{"near", "far"}, s.Within(vec{}, 8))
	assert.Empty(t, s.Within(vec{X: 100}, 5))
	key, ok := s.Nearest(vec{X: -5, Y: 3}, 3)
	assert.True(t, ok)
	assert.Equal(t, "far", key)
	_, ok = s.Nearest(vec{X: 50}, 3)
	assert.False(t, ok)
	assert.Equal(t, []string{"large"}, s.Touching(collision.Size(1, 1), vec{X: 3.4}), "although its position is far away")
	s.Clear()
	assert.Empty(t, s.Within(vec{}, 100))
}

// A space must find what looking at everything finds.
func TestSpaceFindsEverything(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	place := func() vec { return vec{X: r.Float64()*40 - 20, Y: r.Float64()*40 - 20} }
	s := collision.NewSpace[int](3)
	var at []vec
	for i := range 300 {
		at = append(at, place())
		s.Add(i, collision.Circle{Radius: 0.5}, at[i])
	}
	for range 50 {
		from, radius := place(), r.Float64()*10
		var near, touching []int
		for i, p := range at {
			if collision.Distance(from, p) <= radius {
				near = append(near, i)
			}
			if collision.Distance(from, p) < radius+0.5 {
				touching = append(touching, i)
			}
		}
		got := s.Within(from, radius)
		assert.ElementsMatch(t, near, got)
		assert.IsNonDecreasing(t, distances(from, at, got))
		assert.ElementsMatch(t, touching, s.Touching(collision.Circle{Radius: radius}, from))
		if len(got) > 0 {
			nearest, _ := s.Nearest(from, radius)
			assert.Equal(t, got[0], nearest)
		}
	}
}

func distances(from vec, at []vec, which []int) []float64 {
	far := []float64{}
	for _, i := range which {
		far = append(far, collision.Distance(from, at[i]))
	}
	return far
}

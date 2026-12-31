package physics2d_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d/testdata/yard/scripts"
)

// collider returns the only line of the overlay about an entity.
func (y yard) collider(e script.Entity) engine.OverlayLine {
	y.t.Helper()
	var found []engine.OverlayLine
	for _, l := range y.Overlay("Colliders") {
		if l.About == e.Ref() {
			found = append(found, l)
		}
	}
	require.Len(y.t, found, 1)
	return found[0]
}

func corners(t *testing.T, l engine.OverlayLine, first, last script.Vec2) {
	t.Helper()
	assert.True(t, l.Closed)
	require.Len(t, l.Places, 4)
	from, to := l.Places[0], l.Places[0]
	for _, p := range l.Places {
		from = script.Vec3{X: min(from.X, p.X), Y: min(from.Y, p.Y)}
		to = script.Vec3{X: max(to.X, p.X), Y: max(to.Y, p.Y)}
	}
	near(t, first, script.Vec2{X: from.X, Y: from.Y}, 1e-6)
	near(t, last, script.Vec2{X: to.X, Y: to.Y}, 1e-6)
}

func TestOverlay(t *testing.T) {
	y := newYard(t, "")
	block := put(y, "block", at(50, 0), func(c *physics2d.Collider) { c.Size, c.Offset = at(20, 10), at(5, 0) })
	corners(t, y.collider(block), at(45, -5), at(65, 5)) // before anything has moved

	solid := y.collider(block).Color
	alter(y, block, func(c *physics2d.Collider) { c.Sensor = true })
	assert.NotEqual(t, solid, y.collider(block).Color, "what stops nothing looks different")

	alter(y, block, func(c *physics2d.Collider) { c.Shape = physics2d.ShapeCircle })
	assert.Equal(t, 10., y.collider(block).Radius)
	assert.Equal(t, []script.Vec3{{X: 55}}, y.collider(block).Places)

	block.SetHidden(true)
	assert.Empty(t, y.Overlay("Colliders"), "nothing touches it")

	crate := y.Spawn("crate", at(0, 0))
	y.Wait(0.2)
	corners(t, y.collider(crate), crate.Position().Sub(at(8, 8)), crate.Position().Add(at(8, 8)))
}

func TestOverlayUnderParents(t *testing.T) {
	y := newYard(t, "parents")
	corners(t, y.collider(y.Find("Crate")), at(92, 12), at(108, 28))
	y.Find("Cart").SetScale(at(1, 2)) // physics keeps the circle round, and takes the larger side
	circle := y.collider(y.Find("Wheel"))
	require.Greater(t, len(circle.Places), 20)
	for _, p := range circle.Places {
		assert.InDelta(t, 16, p.Distance(script.Vec3{X: 400, Y: 40}), 1e-6)
	}
}

func TestOverlayOfTiles(t *testing.T) {
	y := newYard(t, "")
	m := y.Spawn("map", at(100, 0))
	lines := y.Overlay("Colliders")
	require.Len(t, lines, 3)
	assert.True(t, lines[0].Closed)
	assert.Len(t, lines[0].Places, 6, "around all of the ground")
	assert.Equal(t, []script.Vec3{{X: 196, Y: 32}, {X: 244, Y: 32}}, lines[1].Places, "only the top of a ledge")
	assert.Equal(t, []script.Vec3{{X: 100}, {X: 100, Y: 112}}, lines[2].Places, "the side of the map")

	tiles, _ := m.Map()
	tiles.SetTile(script.Cell{X: 5}, 1)
	assert.Len(t, y.Overlay("Colliders"), 4, "the new tile")
}

// The overlay must not change what physics does.
func TestOverlayChangesNothing(t *testing.T) {
	t.Chdir("testdata/yard")
	falls := func(look bool) script.Vec2 {
		y := gametest.StartAt(t, scripts.Host(), "pit")
		for range 30 {
			if look {
				y.Overlay("Colliders")
			}
			y.Step()
		}
		return y.Find("High").Position()
	}
	assert.Equal(t, falls(false), falls(true))
}

func BenchmarkOverlay(b *testing.B) {
	b.Chdir("testdata/yard")
	g := gametest.Start(b, scripts.Host())
	for i := range 500 {
		g.Spawn([]string{"block", "crate"}[i%2], at(float64(i%25)*20, float64(i/25)*20))
	}
	b.Run("a step without it", func(b *testing.B) {
		for b.Loop() {
			g.Step()
		}
	})
	b.Run("its lines", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			g.Overlay("Colliders")
		}
	})
}

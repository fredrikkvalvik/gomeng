package particles_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

// benchIn3D has an effect with one part, and shows it in the 3D world.
func benchIn3D(t *testing.T, p particles.Part) *bench {
	b := &bench{t: t, in3D: true, effect: particles.Effect{In3D: true, Parts: []particles.Part{p}}}
	b.act(api.ToolAct{})
	return b
}

func (b *bench) part() particles.Part { return b.effect.Parts[0] }

// mark returns a handle or a line of the section Start.
func (b *bench) mark(name string) api.ToolMark {
	b.t.Helper()
	at := slices.IndexFunc(b.look.Marks, func(m api.ToolMark) bool { return m.ID == "Part/Start/"+name })
	require.GreaterOrEqual(b.t, at, 0, "there is no %s", name)
	return b.look.Marks[at]
}

// place returns where a handle is in the world.
func (b *bench) place(handle string) script.Vec3 {
	b.t.Helper()
	m := b.mark(handle)
	if at := m.Points[0]; m.Plane != nil {
		return m.Plane.At(at.X, at.Y)
	}
	return m.Points[0]
}

// pull drags a handle to a place, or as close to it as its plane goes.
func (b *bench) pull(handle string, to script.Vec3) {
	b.t.Helper()
	if plane := b.mark(handle).Plane; plane != nil {
		x, y, ok := plane.Steps(to.Sub(plane.Middle))
		require.True(b.t, ok)
		to = script.Vec3{X: x, Y: y}
	}
	b.act(api.ToolAct{Kind: api.ToolDrag, ID: "Part/Start/" + handle, Places: []api.Vec3{to}})
}

func TestAimIn3D(t *testing.T) {
	b := benchIn3D(t, particles.Part{Lifetime: 2, Speed: 3})
	near3D(t, script.Vec3{Z: 6}, b.place("Tip"))
	for _, way := range []script.Vec3{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {Z: 1}, {Z: -1}} {
		b.pull("Tip", way.Mul(8))
		assert.Equal(t, 4., b.part().Speed, "it is there after 2 seconds")
		near3D(t, way, b.part().Direction)
		near3D(t, way.Mul(8), b.place("Tip"))
	}
	to := script.Vec3{X: -3, Y: 2, Z: 5}
	b.pull("Tip", to)
	assert.InDelta(t, 0, b.place("Tip").Distance(to), 0.1, "it stays under the pointer")

	was := b.part().Direction
	b.pull("Tip", b.place("Tip").Mul(2.5))
	assert.Equal(t, was, b.part().Direction, "only the Speed has changed")
	b.pull("Tip", script.Vec3{X: -1e-3, Y: 6})
	assert.Equal(t, "{0 1 0}", fmt.Sprint(b.part().Direction), "it has no -0")
	was = b.part().Direction
	b.pull("Tip", script.Vec3{})
	assert.Zero(t, b.part().Speed)
	assert.Equal(t, was, b.part().Direction, "it stays, for later")
}

// A small step never makes the Direction jump, also not where up is.
func TestAimingIsSmooth(t *testing.T) {
	b := benchIn3D(t, particles.Part{Lifetime: 1, Speed: 10, Direction: script.Vec3{Y: 1}})
	for i := range 40 {
		to := script.Vec3{X: -2 + 0.1*float64(i), Y: 10, Z: 0.05}
		b.pull("Tip", to)
		assert.Less(t, b.place("Tip").Distance(to), 0.15)
	}
}

func TestSpreadIn3D(t *testing.T) {
	for _, way := range []script.Vec3{{}, {Y: 1}, {Y: -1}, {X: 1}, {X: 1, Y: 2, Z: -3}} {
		b := benchIn3D(t, particles.Part{Lifetime: 1, Speed: 10, Direction: way})
		along := b.place("Tip").Unit()
		for _, side := range []string{"Side 1", "Side 2", "Side 3", "Side 4"} {
			square := b.mark(side).Plane.Y
			for _, spread := range []float64{0, 30, 90, 135, 180} {
				to := script.Vec2{X: 5}.Rotated(spread)
				b.pull(side, along.Mul(to.X).Add(square.Mul(to.Y)))
				assert.Equal(t, spread, b.part().Spread)
			}
		}
		assert.InDelta(t, 0, b.mark("Side 1").Plane.Y.Dot(b.mark("Side 3").Plane.Y), 1e-9, "one of the planes always faces the user")
		assert.Equal(t, 10., b.part().Speed)
	}
}

// What is in one place would hide something else that the user wants.
func TestHandlesIn3DAreApart(t *testing.T) {
	size := script.Vec2{X: 1, Y: 1}
	for name, p := range map[string]particles.Part{
		"a flash":            {Lifetime: 1, Size: size},
		"a point":            {Lifetime: 1, Size: size, Speed: 5},
		"all around":         {Lifetime: 1, Size: size, Speed: 5, Spread: 180},
		"a flame":            {Lifetime: 1, Size: size, Speed: 5, Spread: 10, Direction: script.Vec3{Y: 1}},
		"rain":               {Lifetime: 1, Size: size, Speed: 5, Area: script.Vec3{X: 9, Z: 9}, Direction: script.Vec3{Y: -1}},
		"a box of particles": {Lifetime: 1, Size: size, Area: script.Vec3{X: 1, Y: 1, Z: 1}},
	} {
		b := benchIn3D(t, p)
		names := []string{"Tip", "Corner"}
		if p.Speed > 0 {
			names = append(names, "Side 1", "Side 3")
		}
		for i, one := range names {
			for _, other := range names[:i] {
				assert.Greater(t, b.place(one).Distance(b.place(other)), 0.1, "%s: %s and %s", name, one, other)
			}
		}
	}
}

func TestStretchTheAreaIn3D(t *testing.T) {
	b := benchIn3D(t, particles.Part{Lifetime: 1, Speed: 4, Size: script.Vec2{X: 1, Y: 1}, Area: script.Vec3{Y: 1.2345}})
	pull := func(by script.Vec3) script.Vec3 {
		b.pull("Corner", b.place("Corner").Add(by))
		return b.part().Area
	}
	assert.Equal(t, script.Vec3{X: 2, Y: 1.2345}, pull(script.Vec3{X: 1}), "the other numbers stay exactly the same")
	assert.Equal(t, script.Vec3{X: 2, Y: 1.2345, Z: 3}, pull(script.Vec3{Z: -1.5}))
	assert.Equal(t, script.Vec3{X: 2, Y: 2.23, Z: 3}, pull(script.Vec3{Y: -0.5}))
	assert.Equal(t, script.Vec3{Y: 2.23, Z: 3}, pull(script.Vec3{X: -7}), "it does not turn inside out")
	low, high := script.Vec3{}, script.Vec3{}
	for _, m := range b.look.Marks {
		if name := strings.TrimPrefix(m.ID, "Part/Start/"); name == "Bottom" || name == "Top" {
			for _, at := range m.Points {
				low = script.Vec3{X: min(low.X, at.X), Y: min(low.Y, at.Y), Z: min(low.Z, at.Z)}
				high = script.Vec3{X: max(high.X, at.X), Y: max(high.Y, at.Y), Z: max(high.Z, at.Z)}
			}
		}
	}
	near3D(t, script.Vec3{Y: -1.115, Z: -1.5}, low)
	near3D(t, script.Vec3{Y: 1.115, Z: 1.5}, high)
}

// What is drawn is as far from the middle as a particle gets.
func TestTheConeIn3D(t *testing.T) {
	for _, spread := range []float64{0, 60, 180} {
		b := benchIn3D(t, particles.Part{Lifetime: 1, Speed: 10, Spread: spread, Direction: script.Vec3{Y: 1}})
		lowest := 10.
		for _, line := range []string{"Cone 1", "Cone 2", "Rim"} {
			for _, at := range b.mark(line).Points {
				if at.Length() > 0 {
					assert.InDelta(t, 10, at.Length(), 1e-6)
				}
				lowest = min(lowest, at.Y)
			}
		}
		assert.InDelta(t, map[float64]float64{0: 0, 60: 0, 180: -10}[spread], lowest, 1e-6)
	}
	b := benchIn3D(t, particles.Part{Lifetime: 1})
	assert.False(t, slices.ContainsFunc(b.look.Marks, func(m api.ToolMark) bool {
		return strings.HasPrefix(m.ID, "Part/Start/Cone") || strings.HasPrefix(m.ID, "Part/Start/Side")
	}), "nothing flies")
}

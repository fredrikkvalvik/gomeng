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
	return shaping(t, "Start", true, p)
}

func (b *bench) part() particles.Part { return b.effect.Parts[0] }

// mark returns a handle or a line of the section. A plane that faces the user is as for one who looks
// along the Z of the world.
func (b *bench) mark(name string) api.ToolMark {
	b.t.Helper()
	at := slices.IndexFunc(b.look.Marks, func(m api.ToolMark) bool { return m.ID == "Part/"+b.section+"/"+name })
	require.GreaterOrEqual(b.t, at, 0, "there is no %s", name)
	m := b.look.Marks[at]
	if m.Plane != nil {
		up := script.Vec3{Y: -1}
		if b.in3D {
			up.Y = 1
		}
		seen := m.Plane.Seen(script.Vec3{X: 1}, up)
		m.Plane = &seen
	}
	return m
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

// pull drags a handle to a place, or as close to it as its plane or its line goes.
func (b *bench) pull(handle string, to script.Vec3) {
	b.t.Helper()
	switch m := b.mark(handle); {
	case m.Along:
		to = script.Vec3{X: to.Sub(m.Plane.Middle).Dot(m.Plane.X)}
	case m.Plane != nil:
		plane := m.Plane
		x, y, ok := plane.Steps(to.Sub(plane.Middle))
		require.True(b.t, ok)
		to = script.Vec3{X: x, Y: y}
	}
	b.act(api.ToolAct{Kind: api.ToolDrag, ID: "Part/" + b.section + "/" + handle, Places: []api.Vec3{to}})
}

// turn drags one of the handles that turn the cone until they say an angle. away is how far from the
// middle the pointer is, compared with the handle: just outside of the circles the steps are 1 degree.
func (b *bench) turn(handle string, angle, away float64) script.Vec3 {
	b.t.Helper()
	at := b.mark(handle).Points[0]
	to := script.Vec2{X: script.Vec2{X: at.X, Y: at.Y}.Length() * away}.Rotated(angle)
	b.act(api.ToolAct{Kind: api.ToolDrag, ID: "Part/" + b.section + "/" + handle, Places: []api.Vec3{{X: to.X, Y: to.Y}}})
	return b.part().Direction
}

// pointing has a cone in a direction.
func pointing(t *testing.T, way script.Vec3) *bench {
	return benchIn3D(t, particles.Part{Lifetime: 2, Speed: 3, Direction: way})
}

var ways = []script.Vec3{{}, {X: 1}, {Z: -1}, {Y: 1}, {Y: -1}, {X: 0.612, Y: 0.5, Z: 0.612}, {X: -0.017, Y: 1}, {X: 1, Y: -2, Z: 3}}

func TestStretchTheConeIn3D(t *testing.T) {
	for _, way := range ways {
		b := pointing(t, way)
		tip := b.place("Tip")
		assert.InDelta(t, 6, tip.Length(), 1e-9, "it is there after 2 seconds")
		b.pull("Tip", tip.Unit().Mul(8))
		assert.Equal(t, 4., b.part().Speed)
		b.pull("Tip", tip.Mul(-1))
		assert.Zero(t, b.part().Speed, "it does not turn around")
		b.pull("Tip", tip.Unit().Mul(5))
		assert.Equal(t, 2.5, b.part().Speed, "it can begin at 0")
		assert.Equal(t, way, b.part().Direction, "it stays")
	}
}

func TestTurnTheConeIn3D(t *testing.T) {
	level, up := script.Vec3{X: 1}, script.Vec3{Y: 1}
	slope := script.Vec3{X: 0.707, Y: 0.707}
	for _, c := range []struct {
		from   script.Vec3
		handle string
		angle  float64
		to     string
	}{
		{level, "Up", 90, "{0 1 0}"},
		{level, "Up", 45, "{0.707 0.707 0}"},
		{level, "Up", 135, "{-0.707 0.707 0}"},
		{level, "Up", -90, "{0 -1 0}"},
		{level, "Sideways", 90, "{0 0 1}"},
		{level, "Sideways", 180, "{-1 0 0}"},
		{slope, "Up", 92, "{0 1 0}"},
		{slope, "Up", -1, "{1 0 0}"},
		{slope, "Sideways", 90, "{0 0 1}"},
		{up, "Up", 0, "{-1 0 0}"},
		{up, "Up", 180, "{1 0 0}"},
		{up, "Sideways", 90, "{0 0 -1}"},
		{up.Mul(-1), "Up", 0, "{1 0 0}"},
		{up.Mul(-1), "Sideways", -90, "{0 0 -1}"},
	} {
		b := pointing(t, c.from)
		assert.Equal(t, c.to, fmt.Sprint(b.turn(c.handle, c.angle, 1)), "%s from %v to %v", c.handle, c.from, c.angle)
		assert.Equal(t, 3., b.part().Speed)
	}
}

// degreesTo returns how far a direction is turned from another.
func degreesTo(from, to script.Vec3) float64 {
	return script.Vec2{X: from.Dot(to), Y: from.Cross(to).Length()}.Angle()
}

// The cone goes as far as the pointer, from where it was and also past straight up and down.
func TestTurningIsSmooth(t *testing.T) {
	for _, way := range ways {
		for _, handle := range []string{"Up", "Sideways"} {
			at := pointing(t, way).mark(handle).Points[0]
			begin := script.Vec2{X: at.X, Y: at.Y}.Angle()
			was := pointing(t, way).place("Tip")
			for i := 0; i <= 360; i += 5 {
				now := pointing(t, way).turn(handle, begin+float64(i), 1.3)
				if i == 0 {
					assert.Less(t, degreesTo(was, now), 0.6, "%s from %v", handle, way)
				} else {
					assert.InDelta(t, 5, degreesTo(was, now), 0.1, "%s from %v, after %d", handle, way, i)
				}
				was = now
			}
		}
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
		"half around":        {Lifetime: 1, Size: size, Speed: 5, Spread: 90, Direction: script.Vec3{Y: 1}},
		"rain":               {Lifetime: 1, Size: size, Speed: 5, Area: script.Vec3{X: 9, Z: 9}, Direction: script.Vec3{Y: -1}},
		"a box of particles": {Lifetime: 1, Size: size, Area: script.Vec3{X: 1, Y: 1, Z: 1}},
	} {
		b := benchIn3D(t, p)
		names := []string{"Tip", "Corner"}
		if p.Speed > 0 {
			names = append(names, "Side 1", "Side 3", "Up", "Sideways")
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
		return strings.HasPrefix(m.ID, "Part/Start/Cone") || strings.HasPrefix(m.ID, "Part/Start/Side") || strings.HasPrefix(m.ID, "Part/Start/Up")
	}), "nothing flies")
}

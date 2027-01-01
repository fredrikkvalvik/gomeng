package particles_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

// shaping shows an effect with one part, for the gizmos of a section.
func shaping(t *testing.T, section string, in3D bool, p particles.Part) *bench {
	b := &bench{t: t, section: section, in3D: in3D, effect: particles.Effect{In3D: in3D, Parts: []particles.Part{p}}}
	b.act(api.ToolAct{})
	return b
}

// marks returns the names of all handles and lines of the section.
func (b *bench) marks() (names []string) {
	for _, m := range b.look.Marks {
		if name, ok := strings.CutPrefix(string(m.ID), "Part/"+b.section+"/"); ok && m.Kind != api.ToolDots {
			names = append(names, name)
		}
	}
	return names
}

// paths returns the dots of the section: those of the path in the middle come first.
func (b *bench) paths() (all [][]script.Vec3) {
	for _, m := range b.look.Marks {
		if m.Kind == api.ToolDots && strings.HasPrefix(string(m.ID), "Part/"+b.section) {
			all = append(all, m.Points)
		}
	}
	return all
}

func (b *bench) end() script.Vec3 { b.t.Helper(); return last(b.paths()[0]) }

func last[T any](all []T) T { return all[len(all)-1] }

// inBothWorlds runs a test for a part in 2D and in 3D. down is where gravity pulls.
func inBothWorlds(t *testing.T, test func(t *testing.T, in3D bool, down script.Vec3)) {
	t.Run("2D", func(t *testing.T) { test(t, false, script.Vec3{Y: 1}) })
	t.Run("3D", func(t *testing.T) { test(t, true, script.Vec3{Y: -1}) })
}

// throw plays the effect whose one particle flies in a curve. It returns its part, and what moves the
// particle on to a share of its Lifetime and says where it is and how large.
func throw(t *testing.T, in3D bool) (p particles.Part, to func(share float64) (script.Vec3, script.Vec2)) {
	start, key := fair, effect("thrown")
	if in3D {
		start, key = room, effect("thrown3d")
	}
	g := start(t)
	if in3D {
		particles.PlayAt3D(g.Find("Wagon"), key, script.Vec3{}, script.Vec3{})
	} else {
		particles.PlayAt(g.Find("Clock"), key, script.Vec2{}, 0)
	}
	g.Step()
	e, _ := key.Get()
	p, lived := e.Parts[0], 0.
	return p, func(share float64) (script.Vec3, script.Vec2) {
		g.StepBy((share - lived) * p.Lifetime)
		lived = share
		if in3D {
			require.Len(t, g.Pictures3D(), 1)
			return g.Pictures3D()[0].Position, g.Pictures3D()[0].Size
		}
		require.Len(t, g.Pictures(), 1)
		one := g.Pictures()[0]
		return script.Vec3{X: one.Offset.X, Y: one.Offset.Y}, one.Size
	}
}

// almost is the end of the Lifetime: right after it, the particle is gone.
const almost = 1 - 1e-9

func TestThePathIsThatOfAParticle(t *testing.T) {
	inBothWorlds(t, func(t *testing.T, in3D bool, _ script.Vec3) {
		p, to := throw(t, in3D)
		path := shaping(t, "Movement", in3D, p).paths()[0]
		for _, share := range []float64{0.25, 0.5, almost} {
			at, _ := to(share)
			near3D(t, at, path[int(math.Round(share*float64(len(path))))-1], share)
		}
	})
}

func TestDragTheEndOfThePath(t *testing.T) {
	inBothWorlds(t, func(t *testing.T, in3D bool, down script.Vec3) {
		b := shaping(t, "Movement", in3D, particles.Part{Lifetime: 2, Speed: 50, Direction: script.Vec3{X: 1}, Gravity: 12.3456})
		assert.Equal(t, 12.3456, b.part().Gravity, "it stays without a drag")
		straight := script.Vec3{X: 100}
		for _, c := range []struct{ to, gravity float64 }{{60, 30}, {-60, -30}, {4, 0}, {-4, 0}, {6, 3}, {5000, 2500}} {
			to := straight.Add(down.Mul(c.to))
			b.pull("Pull", to.Add(script.Vec3{X: 30})) // it goes only up and down
			assert.Equal(t, c.gravity, b.part().Gravity)
			near3D(t, straight.Add(down.Mul(2*c.gravity)), b.end())
			near3D(t, b.end(), b.place("Pull"))
			assert.Equal(t, []script.Vec3{straight, b.end()}, b.mark("Straight to End").Points)
		}
		assert.Equal(t, 50., b.part().Speed)

		slow := shaping(t, "Movement", in3D, particles.Part{Lifetime: 2, Speed: 50, Slowdown: 3, Direction: script.Vec3{X: 1}})
		to := slow.end().Add(down.Mul(9))
		slow.pull("Pull", to)
		assert.InDelta(t, 0, to.Distance(slow.end()), 0.05, "it ends there with a Slowdown too")
	})
}

// The arrow points away from the path that it is at the end of, and works the same.
func TestDragTheEndOfAPathThatGoesUp(t *testing.T) {
	inBothWorlds(t, func(t *testing.T, in3D bool, down script.Vec3) {
		b := shaping(t, "Movement", in3D, particles.Part{Lifetime: 2, Speed: 50, Direction: down.Mul(-1)})
		near3D(t, down.Mul(-1), b.mark("Pull").Plane.X)
		for _, c := range []struct{ to, gravity float64 }{{-60, 20}, {-150, -25}, {30, 65}, {-97, 0}} {
			b.pull("Pull", down.Mul(c.to))
			assert.Equal(t, c.gravity, b.part().Gravity)
			near3D(t, down.Mul(2*c.gravity-100), b.end())
		}
	})
}

func TestPathsWithoutSpeedOrTime(t *testing.T) {
	inBothWorlds(t, func(t *testing.T, in3D bool, down script.Vec3) {
		b := shaping(t, "Movement", in3D, particles.Part{Lifetime: 2})
		assert.Zero(t, b.place("Pull"))
		b.pull("Pull", down.Mul(20))
		assert.Equal(t, 10., b.part().Gravity)
		near3D(t, down.Mul(20), b.end())
		b.pull("Pull", down.Mul(0.5))
		assert.Zero(t, b.part().Gravity, "it finds 0 again")

		b = shaping(t, "Movement", in3D, particles.Part{Speed: 50, Gravity: 7, Spread: 30})
		assert.Empty(t, b.marks(), "without a Lifetime there is nothing")
		assert.Empty(t, b.paths())
	})
}

// The outer paths are at the sides of the cone, and three ways apart if there are none.
func TestPathsAtTheSides(t *testing.T) {
	inBothWorlds(t, func(t *testing.T, in3D bool, _ script.Vec3) {
		sides := 2
		if in3D {
			sides = 4
		}
		for spread, angle := range map[float64]float64{0: 0, 30: 30, 90: 90, 150: 150, 180: 120} {
			b := shaping(t, "Movement", in3D, particles.Part{Lifetime: 1, Speed: 10, Direction: script.Vec3{Y: 1}, Spread: spread})
			paths := b.paths()
			if spread == 0 {
				assert.Len(t, paths, 1)
				continue
			}
			require.Len(t, paths, 1+sides)
			for i, path := range paths[1:] {
				assert.InDelta(t, angle, degreesTo(b.end(), last(path)), 1e-6)
				assert.False(t, slices.ContainsFunc(paths[1:i+1], func(other []script.Vec3) bool { return last(other).Distance(last(path)) < 1 }))
			}
		}
	})
}

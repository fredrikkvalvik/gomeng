package particles_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

// sizeOf returns how wide and high a frame is.
func (b *bench) sizeOf(frame string) script.Vec2 {
	b.t.Helper()
	at := b.mark(frame).Points
	return script.Vec2{X: at[0].Distance(at[1]), Y: at[1].Distance(at[2])}
}

func TestTheFramesAreAsLargeAsAParticle(t *testing.T) {
	inBothWorlds(t, func(t *testing.T, in3D bool, _ script.Vec3) {
		p, to := throw(t, in3D)
		b := shaping(t, "Look", in3D, p)
		near(t, p.Size, b.sizeOf("Frame"))
		near3D(t, script.Vec3{}, b.mark("Frame").Plane.Middle)
		at, size := to(almost)
		near(t, size, b.sizeOf("End Frame"))
		near3D(t, at, b.mark("End Frame").Plane.Middle)
	})
}

func TestStretchTheSize(t *testing.T) {
	inBothWorlds(t, func(t *testing.T, in3D bool, down script.Vec3) {
		b := shaping(t, "Look", in3D, particles.Part{Lifetime: 1, Speed: 50, Size: script.Vec2{X: 4.3219, Y: 6.5432}})
		assert.Equal(t, script.Vec2{X: 4.3219, Y: 6.5432}, b.part().Size, "it stays without a drag")
		// wide drags the side until it is that far from the middle.
		wide := func(far float64) { t.Helper(); b.pull("Side", script.Vec3{X: far}) }
		wide(5)
		assert.Equal(t, script.Vec2{X: 10, Y: 6.5432}, b.part().Size)
		b.pull("Top", down.Mul(-4))
		assert.Equal(t, script.Vec2{X: 10, Y: 8}, b.part().Size)
		near(t, script.Vec2{X: 10, Y: 8}, b.sizeOf("Frame"))
		wide(-3)
		assert.Equal(t, script.Vec2{Y: 8}, b.part().Size, "it does not turn inside out")
		wide(1)
		b.pull("Top", script.Vec3{})
		assert.Equal(t, script.Vec2{X: 2}, b.part().Size)
		wide(0)
		wide(3)
		assert.Equal(t, script.Vec2{X: 6}, b.part().Size, "it can begin at 0")
		assert.Empty(t, b.part().SizeOverLife)
	})
}

func TestStretchTheEnd(t *testing.T) {
	inBothWorlds(t, func(t *testing.T, in3D bool, _ script.Vec3) {
		size := script.Vec2{X: 30, Y: 10}
		b := shaping(t, "Look", in3D, particles.Part{Lifetime: 1, Speed: 50, Size: size})
		assert.Empty(t, b.part().SizeOverLife, "it stays without a drag")
		// times drags the corner until the frame is some times as large as the Size.
		times := func(times float64) {
			t.Helper()
			plane := b.mark("End").Plane
			b.pull("End", plane.Middle.Add(plane.X.Mul(times*size.Length()/2)))
		}
		times(2)
		assert.Equal(t, script.Curve{{Value: 1}, {At: 1, Value: 2}}, b.part().SizeOverLife)
		near(t, script.Vec2{X: 60, Y: 20}, b.sizeOf("End Frame"))
		times(-1)
		assert.Zero(t, b.part().SizeOverLife.At(1), "it does not turn inside out")
		times(0.5)
		assert.Equal(t, 0.5, b.part().SizeOverLife.At(1), "it can begin at 0")
		assert.Equal(t, size, b.part().Size)

		b.effect.Parts[0].SizeOverLife = script.Curve{{Value: 0.3}, {At: 0.2, Value: 3, Corner: true}, {At: 0.9, Value: 1, Corner: true}}
		times(1.5)
		assert.Equal(t, script.Curve{{Value: 0.3}, {At: 0.2, Value: 3, Corner: true}, {At: 0.9, Value: 1.5, Corner: true}}, b.part().SizeOverLife, "only the last value")
	})
}

// A curve can go below 0, where a particle cannot be seen.
func TestTheEndBelowNothing(t *testing.T) {
	b := shaping(t, "Look", false, particles.Part{Lifetime: 1, Size: script.Vec2{X: 8, Y: 6}, SizeOverLife: script.Curve{{Value: 1}, {At: 1, Value: -2}}})
	assert.Zero(t, b.sizeOf("End Frame"))
	assert.Equal(t, -2., b.part().SizeOverLife.At(1), "it stays without a drag")
	b.pull("End", script.Vec3{X: -4, Y: 3})
	assert.Equal(t, 1., b.part().SizeOverLife.At(1))
}

// A flash does not fly, so both frames are in one place. The arrows go away from each other, and
// none of them begins where another one is.
func TestFramesInOnePlace(t *testing.T) {
	inBothWorlds(t, func(t *testing.T, in3D bool, _ script.Vec3) {
		handles := []string{"Side", "Top", "End"}
		for _, size := range []script.Vec2{{X: 9, Y: 9}, {X: 30, Y: 3}, {X: 3, Y: 30}} {
			b := shaping(t, "Look", in3D, particles.Part{Lifetime: 1, Size: size})
			for i, one := range handles {
				for _, other := range handles[:i] {
					assert.Greater(t, b.place(one).Distance(b.place(other)), 1., "%s and %s", one, other)
					assert.Greater(t, degreesTo(b.mark(one).Plane.X, b.mark(other).Plane.X), 10., "%s and %s", one, other)
				}
			}
		}
		b := shaping(t, "Look", in3D, particles.Part{Lifetime: 1})
		assert.NotContains(t, b.marks(), "End", "there is nothing to compare with")
		assert.Contains(t, b.marks(), "Top")
	})
}

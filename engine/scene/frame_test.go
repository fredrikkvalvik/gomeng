package scene

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// fromTheSide sees the world from 10 above and 10 in front of the middle, with perspective.
// A length of 1 has 100 pixels at a distance of 1.
func fromTheSide() Matrix3D {
	lens := Matrix3D{{100, 0, 0, 0}, {0, -100, 0, 0}, {0, 0, 1, 0}, {0, 0, -1, 0}}
	back, _ := MoveTo(api.Vec3{Y: 10, Z: 10}).Mul(Turn(api.Vec3{X: -45})).Inverse()
	return lens.Mul(back)
}

func TestFrame(t *testing.T) {
	// The parent is turned and stretched, so a step along its X leads along -Z in the world.
	parent := MoveTo(api.Vec3{X: 1, Z: -2}).Mul(Turn(api.Vec3{Y: 90})).Mul(Stretch(api.Vec3{X: 2, Y: 2, Z: 2}))
	f := &Frame{Transform: Transform3D{Position: api.Vec3{X: 0.5, Y: 0.25, Z: -1}}, Parent: fromTheSide().Mul(parent)}
	see := func(by api.Vec3) api.Vec2 {
		at, ok := f.Parent.See(f.Transform.Position.Add(by))
		require.True(t, ok)
		return at
	}
	for _, axis := range Axes() {
		steps, ok := f.Along(axis, see(axis.Mul(1.5)))
		assert.True(t, ok)
		assert.InDelta(t, 1.5, steps, 1e-9)
		speed, _ := f.Speed(axis)
		assert.InDelta(t, speed.X, (see(axis.Mul(1e-6)).X-see(api.Vec3{}).X)*1e6, 1e-3)
	}
	want := api.Vec3{X: 1.2, Z: 0.7}
	got, ok := f.OnLevel(see(want))
	assert.True(t, ok)
	assert.InDelta(t, 0, got.Sub(f.Transform.Position.Add(want)).Length(), 1e-9)

	degrees, away, ok := f.Heading(see(Turn(api.Vec3{Y: 30}).Apply(api.Vec3{X: 2})))
	assert.True(t, ok)
	assert.InDelta(t, 30, degrees, 1e-9, "as much as the Rotation that leads there")
	assert.InDelta(t, 2, away, 1e-9)

	distance := parent.Apply(f.Transform.Position).Sub(api.Vec3{Y: 10, Z: 10}).Length()
	assert.InDelta(t, 200/distance, f.Pixels(), 0.12*f.Pixels(), "about its size at that distance")
	assert.InDelta(t, 9.5/distance, f.Level(), 1e-3, "it is 9.5 lower than the camera")

	wall := func(turn float64) Matrix3D {
		return Turn(api.Vec3{Y: turn}).Mul(Plane(api.Vec3{}, api.Vec3{X: 3}, api.Vec3{X: 1, Y: 2}))
	}
	assert.InDelta(t, math.Sqrt(0.5), fromTheSide().Facing(wall(0), api.Vec3{}), 1e-3, "however it is stretched")
	assert.InDelta(t, 0, fromTheSide().Facing(wall(90), api.Vec3{}), 1e-9)

	f.Transform.Position = api.Vec3{X: -20}
	assert.Zero(t, f.Pixels(), "it is behind the camera")
	_, ok = f.Along(api.Vec3{X: 1}, api.Vec2{})
	assert.False(t, ok)
}

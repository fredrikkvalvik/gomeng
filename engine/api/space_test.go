package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTurningTowardsAPlace(t *testing.T) {
	at := Transform3D{Position: Vec3{X: 1, Y: 1}}
	for want, place := range map[Vec3]Vec3{
		{}:               {X: 1, Y: 1, Z: -5},
		{Y: 90}:          {X: -3, Y: 1},
		{Y: -90}:         {X: 9, Y: 1},
		{X: -45}:         {X: 1, Y: -1, Z: -2},
		{X: 90}:          {X: 1, Y: 8},
		{X: 45, Y: -180}: {X: 1, Y: 3, Z: 2},
	} {
		at.LookAt(place)
		assert.InDelta(t, want.X, at.Rotation.X, 1e-9, "%v", place)
		assert.InDelta(t, want.Y, at.Rotation.Y, 1e-9, "%v", place)
	}
	at.Rotation = Vec3{X: 45}
	at.LookAt(at.Position)
	assert.Equal(t, Vec3{X: 45}, at.Rotation, "there is no way to go, so it stays")

	at.TurnTo(Vec3{X: 5, Y: 9})
	assert.Equal(t, Vec3{Y: 90}, at.Rotation, "the front of a model is where Z goes")
	at.TurnTo(Vec3{X: 1, Y: 9})
	assert.Equal(t, Vec3{Y: 90}, at.Rotation)
}

func TestVec3(t *testing.T) {
	x, y := Vec3{X: 1}, Vec3{Y: 2}
	assert.Equal(t, Vec3{Z: 2}, x.Cross(y))
	assert.Equal(t, Vec3{Y: 1}, y.Unit())
	assert.Equal(t, Vec3{}, Vec3{}.Unit())
	assert.Equal(t, Vec3{X: 1, Y: -2}, x.Sub(y))
	assert.Zero(t, x.Dot(y))
}

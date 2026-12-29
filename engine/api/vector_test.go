package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVec2(t *testing.T) {
	a, b := Vec2{X: 3, Y: 4}, Vec2{X: 1, Y: -2}
	assert.Equal(t, Vec2{X: 4, Y: 2}, a.Add(b))
	assert.Equal(t, Vec2{X: 2, Y: 6}, a.Sub(b))
	assert.Equal(t, Vec2{X: 6, Y: 8}, a.Mul(2))
	assert.Equal(t, -5.0, a.Dot(b))
	assert.Equal(t, 5.0, a.Length())
	assert.Equal(t, 5.0, a.Distance(Vec2{}))
	assert.InDelta(t, 1, a.Unit().Length(), 1e-9)
	assert.InDelta(t, 2, a.Limit(2).Length(), 1e-9)
	assert.Equal(t, a, a.Limit(5), "it is not longer than that")
	assert.Equal(t, Vec2{X: 2, Y: 1}, a.Mix(b, 0.5))

	assert.Equal(t, Vec2{}, Vec2{}.Unit())
	assert.Equal(t, Vec2{}, Vec2{}.Limit(3))
	assert.Zero(t, Vec2{}.Angle())
}

func TestVec3(t *testing.T) {
	x, y := Vec3{X: 1}, Vec3{Y: 2}
	assert.Equal(t, Vec3{Z: 2}, x.Cross(y))
	assert.Equal(t, Vec3{Y: 1}, y.Unit())
	assert.Equal(t, Vec3{}, Vec3{}.Unit())
	assert.Equal(t, Vec3{X: 1, Y: -2}, x.Sub(y))
	assert.Zero(t, x.Dot(y))
	assert.Equal(t, 3.0, Vec3{X: 1, Y: 2, Z: 2}.Distance(Vec3{}))
	assert.Equal(t, Vec3{Y: 1}, y.Limit(1))
	assert.Equal(t, Vec3{X: 0.5, Y: 1}, x.Mix(y, 0.5))
}

func TestTowardAPlace(t *testing.T) {
	to := Vec2{X: 0.1, Y: 0.7}
	at := Vec2{X: 10, Y: -3}
	steps := 0
	for ; at != to; steps++ { // it must become exactly equal
		before := at.Distance(to)
		at = at.Toward(to, 0.3)
		assert.Less(t, at.Distance(to), before)
	}
	assert.Equal(t, 36, steps, "10.6 units in steps of 0.3")
	assert.Equal(t, to, to.Toward(to, 0))
	assert.Equal(t, to, to.Toward(to, -1), "there is no direction away from it")

	assert.Equal(t, Vec3{Y: 1}, Vec3{}.Toward(Vec3{Y: 5}, 1))
	assert.Equal(t, Vec3{Y: 5}, Vec3{}.Toward(Vec3{Y: 5}, 9))
}

func TestAnglesAreClockwiseFromTheRight(t *testing.T) {
	for angle, way := range map[float64]Vec2{0: {X: 1}, 90: {Y: 1}, 180: {X: -1}, -90: {Y: -1}, 45: {X: 2, Y: 2}} {
		assert.InDelta(t, angle, way.Angle(), 1e-9)
		turned := Vec2{X: way.Length()}.Rotated(angle)
		assert.InDelta(t, way.X, turned.X, 1e-9, "%v", angle)
		assert.InDelta(t, way.Y, turned.Y, 1e-9, "%v", angle)
	}
}

func TestFrontIsWhereAModelLooks(t *testing.T) {
	at := Transform3D{Position: Vec3{X: 1, Y: 1}}
	assert.Equal(t, Vec3{Z: 1}, at.Front())
	to := Vec3{X: 4, Y: 1, Z: 1}
	at.TurnTo(to)
	assert.InDelta(t, 0, at.Front().Distance(to.Sub(at.Position).Unit()), 1e-9)
	to = Vec3{X: 3, Y: 5, Z: -2}
	at.LookAt(to)
	assert.InDelta(t, 0, at.Front().Mul(-1).Distance(to.Sub(at.Position).Unit()), 1e-9, "a camera looks the other way")
}

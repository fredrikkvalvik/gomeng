package trajectory

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func assertAt(t *testing.T, want, got script.Vec2, why ...any) {
	t.Helper()
	assert.InDelta(t, want.X, got.X, 1e-6, why...)
	assert.InDelta(t, want.Y, got.Y, 1e-6, why...)
}

var arched = Trajectory{Shape: []Point{{Along: 0.5, Arc: 0.3}}}

func TestStraightTrajectory(t *testing.T) {
	var straight Trajectory
	from, to := script.Vec2{X: 1, Y: 1}, script.Vec2{X: 5, Y: 1}
	assertAt(t, script.Vec2{X: 2, Y: 1}, straight.At(0.25, from, to))
	assertAt(t, script.Vec2{X: 1, Y: 0}, straight.Heading(0.25, from, to))
	assert.Equal(t, to, straight.At(2, from, to))
	assert.Equal(t, from, straight.At(math.NaN(), from, to))
	paced := Trajectory{Pace: script.Curve{{}, {At: 0.5, Value: 0.25, Corner: true}, {At: 1, Value: 1}}}
	assertAt(t, script.Vec2{X: 2, Y: 1}, paced.At(0.5, from, to))
}

func TestWhereAnArcGoes(t *testing.T) {
	for name, test := range map[string]struct {
		shape    Trajectory
		to, want script.Vec2
	}{
		"up, to the right":       {arched, script.Vec2{X: 10}, script.Vec2{X: 5, Y: -3}},
		"up, to the left":        {arched, script.Vec2{X: -10}, script.Vec2{X: -5, Y: -3}},
		"sideways, to the right": {Trajectory{Shape: arched.Shape, Sideways: true}, script.Vec2{X: 10}, script.Vec2{X: 5, Y: -3}},
		"sideways, to the left":  {Trajectory{Shape: arched.Shape, Sideways: true}, script.Vec2{X: -10}, script.Vec2{X: -5, Y: 3}},
		"sideways, down":         {Trajectory{Shape: arched.Shape, Sideways: true}, script.Vec2{Y: 10}, script.Vec2{X: 3, Y: 5}},
		"in units":               {Trajectory{Shape: arched.Shape, Fixed: true}, script.Vec2{X: 10}, script.Vec2{X: 5, Y: -0.3}},
	} {
		assertAt(t, test.want, test.shape.At(0.5, script.Vec2{}, test.to), name)
		assert.Equal(t, test.to, test.shape.At(1, script.Vec2{}, test.to), name)
		assertAt(t, script.Vec2{}, test.shape.At(0, script.Vec2{}, test.to), name)
	}
	assert.InDelta(t, 0, arched.Heading(0.5, script.Vec2{}, script.Vec2{X: 10}).Y, 1e-6)
	assert.Less(t, arched.Heading(0, script.Vec2{}, script.Vec2{X: 10}).Y, 0.)
}

func TestTrajectoryIn3D(t *testing.T) {
	at := arched.At3D(0.5, script.Vec3{}, script.Vec3{X: 6, Z: 8})
	assert.InDelta(t, 0, at.Distance(script.Vec3{X: 3, Y: 3, Z: 4}), 1e-6)
	sideways := Trajectory{Shape: arched.Shape, Sideways: true}
	at = sideways.At3D(0.5, script.Vec3{}, script.Vec3{X: 10})
	assert.InDelta(t, 0, at.Distance(script.Vec3{X: 5, Z: -3}), 1e-6)
	assert.Greater(t, arched.Heading3D(0.1, script.Vec3{}, script.Vec3{X: 6}).Y, 0.)
}

// The same time always takes it the same way, whatever the points are like.
func TestTrajectoryHasAnEvenPace(t *testing.T) {
	bounce := Trajectory{Shape: []Point{{Along: 0.1, Arc: 0.4}, {Along: 0.6, Corner: true}, {Along: 0.8, Arc: 0.2}, {Along: 1.3, Arc: 0.1}}}
	from, to := script.Vec2{X: 2, Y: 3}, script.Vec2{X: 12, Y: 5}
	const parts = 400
	before, all, most := from, 0., 0.
	for i := range parts {
		at := bounce.At(float64(i+1)/parts, from, to)
		all, most = all+at.Distance(before), max(most, at.Distance(before))
		assert.InDelta(t, 1, bounce.Heading(float64(i)/parts, from, to).Length(), 1e-6)
		before = at
	}
	assert.Equal(t, to, before)
	assert.Less(t, most, 1.15*all/parts, "nobody sees a difference that small")
}

func TestTrajectoryToWhereItIs(t *testing.T) {
	here := script.Vec2{X: 3, Y: 4}
	assertAt(t, here, arched.At(0.5, here, here))
	jump := Trajectory{Shape: []Point{{Along: 0.5, Arc: 2, Corner: true}}, Fixed: true}
	assertAt(t, script.Vec2{X: 3, Y: 2}, jump.At(0.5, here, here), "it can jump on the spot")
	twice := Trajectory{Shape: []Point{{Along: 0.5}, {Along: 0.5}}}
	for i := range 11 {
		at := twice.At(float64(i)/10, script.Vec2{}, script.Vec2{X: 1})
		assertAt(t, script.Vec2{X: float64(i) / 10}, at)
	}
}

func BenchmarkTrajectory(b *testing.B) {
	t := Trajectory{Shape: []Point{{Along: 0.3, Arc: 0.3}, {Along: 0.6, Arc: 0.3}}, Pace: script.Curve{{}, {At: 0.5, Value: 0.2}, {At: 1, Value: 1}}}
	for b.Loop() {
		t.At(0.4, script.Vec2{}, script.Vec2{X: 10})
	}
}

func TestHowLongATrajectoryTakes(t *testing.T) {
	arc := arched
	assert.Zero(t, arc.Time(script.Vec2{}, script.Vec2{X: 10}), "without a speed, it is there at once")
	arc.Speed = 4
	assert.Equal(t, 2.5, arc.Time(script.Vec2{}, script.Vec2{X: 6, Y: 8}), "an arc takes as long as the straight way")
	assert.Equal(t, 0.75, arc.Time3D(script.Vec3{X: 1}, script.Vec3{X: 2, Y: 2, Z: 2}))
	assert.Zero(t, arc.Time(script.Vec2{X: 1}, script.Vec2{X: 1}))
}

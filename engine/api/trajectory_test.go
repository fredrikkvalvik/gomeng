package api

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func assertAt(t *testing.T, want, got Vec2, why ...any) {
	t.Helper()
	assert.InDelta(t, want.X, got.X, 1e-6, why...)
	assert.InDelta(t, want.Y, got.Y, 1e-6, why...)
}

var arched = Trajectory{Shape: []TrajectoryPoint{{Along: 0.5, Arc: 0.3}}}

func TestStraightTrajectory(t *testing.T) {
	var straight Trajectory
	from, to := Vec2{1, 1}, Vec2{5, 1}
	assertAt(t, Vec2{2, 1}, straight.At(0.25, from, to))
	assertAt(t, Vec2{1, 0}, straight.Heading(0.25, from, to))
	assert.Equal(t, to, straight.At(2, from, to))
	assert.Equal(t, from, straight.At(math.NaN(), from, to))
	paced := Trajectory{Pace: Curve{{}, {At: 0.5, Value: 0.25, Corner: true}, {At: 1, Value: 1}}}
	assertAt(t, Vec2{2, 1}, paced.At(0.5, from, to))
}

func TestWhereAnArcGoes(t *testing.T) {
	for name, test := range map[string]struct {
		shape    Trajectory
		to, want Vec2
	}{
		"up, to the right":       {arched, Vec2{X: 10}, Vec2{5, -3}},
		"up, to the left":        {arched, Vec2{X: -10}, Vec2{-5, -3}},
		"sideways, to the right": {Trajectory{Shape: arched.Shape, Sideways: true}, Vec2{X: 10}, Vec2{5, -3}},
		"sideways, to the left":  {Trajectory{Shape: arched.Shape, Sideways: true}, Vec2{X: -10}, Vec2{-5, 3}},
		"sideways, down":         {Trajectory{Shape: arched.Shape, Sideways: true}, Vec2{Y: 10}, Vec2{3, 5}},
		"in units":               {Trajectory{Shape: arched.Shape, Fixed: true}, Vec2{X: 10}, Vec2{5, -0.3}},
	} {
		assertAt(t, test.want, test.shape.At(0.5, Vec2{}, test.to), name)
		assert.Equal(t, test.to, test.shape.At(1, Vec2{}, test.to), name)
		assertAt(t, Vec2{}, test.shape.At(0, Vec2{}, test.to), name)
	}
	assert.InDelta(t, 0, arched.Heading(0.5, Vec2{}, Vec2{X: 10}).Y, 1e-6)
	assert.Less(t, arched.Heading(0, Vec2{}, Vec2{X: 10}).Y, 0.)
}

func TestTrajectoryIn3D(t *testing.T) {
	at := arched.At3D(0.5, Vec3{}, Vec3{X: 6, Z: 8})
	assert.InDelta(t, 0, at.Distance(Vec3{X: 3, Y: 3, Z: 4}), 1e-6)
	sideways := Trajectory{Shape: arched.Shape, Sideways: true}
	at = sideways.At3D(0.5, Vec3{}, Vec3{X: 10})
	assert.InDelta(t, 0, at.Distance(Vec3{X: 5, Z: -3}), 1e-6)
	assert.Greater(t, arched.Heading3D(0.1, Vec3{}, Vec3{X: 6}).Y, 0.)
}

// The same time always takes it the same way, whatever the points are like.
func TestTrajectoryHasAnEvenPace(t *testing.T) {
	bounce := Trajectory{Shape: []TrajectoryPoint{{Along: 0.1, Arc: 0.4}, {Along: 0.6, Corner: true}, {Along: 0.8, Arc: 0.2}, {Along: 1.3, Arc: 0.1}}}
	from, to := Vec2{2, 3}, Vec2{12, 5}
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
	here := Vec2{3, 4}
	assertAt(t, here, arched.At(0.5, here, here))
	jump := Trajectory{Shape: []TrajectoryPoint{{Along: 0.5, Arc: 2, Corner: true}}, Fixed: true}
	assertAt(t, Vec2{3, 2}, jump.At(0.5, here, here), "it can jump on the spot")
	twice := Trajectory{Shape: []TrajectoryPoint{{Along: 0.5}, {Along: 0.5}}}
	for i := range 11 {
		at := twice.At(float64(i)/10, Vec2{}, Vec2{X: 1})
		assertAt(t, Vec2{X: float64(i) / 10}, at)
	}
}

func TestPieceOfATrajectory(t *testing.T) {
	two := Trajectory{Shape: []TrajectoryPoint{{Along: 0.3, Arc: 0.1}, {Along: 0.6, Arc: 0.1}}}
	from, to := Vec3{}, Vec3{X: 10}
	for along, want := range map[float64]int{0: 0, 0.2: 0, 0.45: 1, 0.8: 2, 1: 2} {
		assert.Equal(t, want, two.PieceAt(along, from, to, two.Across3D(from, to)), along)
	}
}

func TestTrajectoryProblem(t *testing.T) {
	assert.Empty(t, arched.Problem())
	assert.NotEmpty(t, Trajectory{Pace: Curve{{}, {At: 1, Value: 0.5}}}.Problem())
	own := arched.Clone()
	own.Shape[0].Arc = 7
	assert.Equal(t, 0.3, arched.Shape[0].Arc)
}

func BenchmarkTrajectory(b *testing.B) {
	t := Trajectory{Shape: []TrajectoryPoint{{Along: 0.3, Arc: 0.3}, {Along: 0.6, Arc: 0.3}}, Pace: Curve{{}, {At: 0.5, Value: 0.2}, {At: 1, Value: 1}}}
	for b.Loop() {
		t.At(0.4, Vec2{}, Vec2{X: 10})
	}
}

func TestHowLongATrajectoryTakes(t *testing.T) {
	arc := arched
	assert.Zero(t, arc.Time(Vec2{}, Vec2{X: 10}), "without a speed, it is there at once")
	arc.Speed = 4
	assert.Equal(t, 2.5, arc.Time(Vec2{}, Vec2{X: 6, Y: 8}), "an arc takes as long as the straight way")
	assert.Equal(t, 0.75, arc.Time3D(Vec3{X: 1}, Vec3{X: 2, Y: 2, Z: 2}))
	assert.Zero(t, arc.Time(Vec2{X: 1}, Vec2{X: 1}))
}

package script

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMix(t *testing.T) {
	assert.Equal(t, 7.5, Mix(10, 0, 0.25))
	assert.Equal(t, 0.25, Part(10, 0, 7.5))
	assert.Equal(t, 1.5, Part(0, 2, 3), "beyond the end")
	assert.Zero(t, Part(2, 2, 3))
	assert.Equal(t, Color{R: 1, G: 1, B: 1, A: 0.5}, White().Mix(Color{R: 1, G: 1, B: 1}, 0.5))
}

func TestClamp(t *testing.T) {
	assert.Equal(t, 3, Clamp(7, 0, 3))
	assert.Equal(t, 0.0, Clamp(-0.5, 0, 1))
	assert.Equal(t, 0.5, Clamp(0.5, 0, 1))
	assert.Equal(t, 2.0, Clamp(9.0, 3, 1), "the middle, as there is nothing between them")
}

func TestWrap(t *testing.T) {
	assert.Equal(t, 0, Wrap(3, 0, 3))
	assert.Equal(t, 2, Wrap(-1, 0, 3))
	assert.Equal(t, 1, Wrap(-5, 0, 3))
	assert.Equal(t, 1, Wrap(4, 1, 4))
	assert.InDelta(t, 10.0, Wrap(370.0, 0, 360), 1e-9)
	assert.InDelta(t, -170.0, Wrap(190.0, -180, 180), 1e-9)
	assert.Equal(t, 0.0, Wrap(-1e-20, 0, 360), "never the end itself")
	assert.Equal(t, 4, Wrap(9, 4, 4))
}

func TestToward(t *testing.T) {
	assert.Equal(t, 3.0, Toward(1, 9, 2))
	assert.Equal(t, 1.0, Toward(1.5, 1, 2))
	assert.Equal(t, -1.0, Toward(1, -9, 2))
}

func TestTurning(t *testing.T) {
	assert.Equal(t, 20.0, ShortestTurn(350, 10))
	assert.Equal(t, -20.0, ShortestTurn(10, 350))
	angle, steps := 350.0, 0
	for ; angle != 20; steps++ {
		angle = RotateToward(angle, 20, 12)
	}
	assert.Equal(t, 3, steps)
	assert.Equal(t, -2.0, RotateToward(10, 350, 12))
}

func TestCloserIsTheSameAtAnyRate(t *testing.T) {
	left := func(updates int) float64 {
		at := 1.0
		for range updates {
			at = Mix(at, 0, Closer(5, 1/float64(updates)))
		}
		return at
	}
	assert.InDelta(t, left(30), left(144), 1e-9)
	assert.Zero(t, Closer(5, 0))
}

func TestFromAngle(t *testing.T) {
	assert.Equal(t, Vec2{X: 1}, FromAngle(0))
	assert.InDelta(t, 30, FromAngle(30).Angle(), 1e-9)
}

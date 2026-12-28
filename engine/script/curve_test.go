package script

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCurves(t *testing.T) {
	for name, curve := range map[string]func(float64) float64{
		"Linear": Linear, "EaseIn": EaseIn, "EaseOut": EaseOut, "EaseInOut": EaseInOut, "Overshoot": Overshoot,
	} {
		assert.InDelta(t, 0, curve(0), 1e-9, name)
		assert.InDelta(t, 1, curve(1), 1e-9, name)
	}
	assert.Less(t, EaseIn(0.5), 0.5)
	assert.Greater(t, EaseOut(0.5), 0.5)
	assert.InDelta(t, 0.5, EaseInOut(0.5), 1e-9)
	assert.Greater(t, Overshoot(0.8), 1.0)
}

func TestMix(t *testing.T) {
	assert.Equal(t, 7.5, Mix(10, 0, 0.25))
	assert.Equal(t, Vec2{X: 1, Y: 5}, MixVec2(Vec2{Y: 10}, Vec2{X: 2}, 0.5))
	assert.Equal(t, Vec3{X: 1, Y: 5, Z: 2}, MixVec3(Vec3{Y: 10, Z: 2}, Vec3{X: 2, Z: 2}, 0.5))
	assert.Equal(t, Color{R: 1, G: 1, B: 1, A: 0.5}, MixColor(White(), Color{R: 1, G: 1, B: 1}, 0.5))
}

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

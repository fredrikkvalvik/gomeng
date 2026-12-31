package script

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseColor(t *testing.T) {
	c, err := ParseColor("#ff0033")
	assert.NoError(t, err)
	assert.Equal(t, Color{R: 1, B: 0.2, A: 1}, c)
	c, err = ParseColor("#00000033")
	assert.NoError(t, err)
	assert.Equal(t, Color{A: 0.2}, c)
	for _, wrong := range []string{"", "red", "ff0033", "#ff003", "#ff00"} {
		_, err = ParseColor(wrong)
		assert.ErrorContains(t, err, "a color must look like #ffcc00", wrong)
	}
}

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

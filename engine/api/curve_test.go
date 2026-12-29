package api

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCurve(t *testing.T) {
	var empty Curve
	assert.Equal(t, 0.3, empty.At(0.3))
	assert.Equal(t, 1.0, empty.At(2))

	one := Curve{{At: 0.5, Value: 4}}
	assert.Equal(t, 4.0, one.At(0))
	assert.Equal(t, 4.0, one.At(1))

	line := Curve{{At: 0.2, Value: 1}, {At: 0.6, Value: 3}}
	assert.InDelta(t, 2, line.At(0.4), 1e-9)
	assert.Equal(t, 1.0, line.At(0))
	assert.Equal(t, 3.0, line.At(1))
	assert.Equal(t, 1.0, line.At(math.NaN()))

	corners := Curve{{At: 0}, {At: 0.5, Value: 1, Corner: true}, {At: 1}}
	assert.InDelta(t, 0.5, corners.At(0.25), 1e-9)
	assert.InDelta(t, 0.5, corners.At(0.75), 1e-9)

	jump := Curve{{At: 0}, {At: 0.5}, {At: 0.5, Value: 1}, {At: 1, Value: 1}}
	assert.Equal(t, 0.0, jump.At(0.499))
	assert.Equal(t, 1.0, jump.At(0.5))
	assert.Equal(t, 7.0, Curve{{}, {Value: 7}, {At: 1}}.At(0), "it can jump at once")
}

// It never leaves the values of the two points that it is between.
func TestCurveNeverSwingsPast(t *testing.T) {
	for _, c := range []Curve{
		{{At: 0}, {At: 0.1, Value: 1}, {At: 0.9, Value: 1.01}, {At: 1, Value: 5}},
		{{At: 0, Value: 1}, {At: 0.5, Value: -2}, {At: 0.51, Value: 3}, {At: 1, Value: 3}},
		{{At: 0}, {At: 0.7, Value: 0.1, Corner: true}, {At: 1, Value: 1}},
	} {
		for i := range len(c) - 1 {
			low, high := min(c[i].Value, c[i+1].Value), max(c[i].Value, c[i+1].Value)
			before := c[i].Value
			for step := range 101 {
				v := c.At(c[i].At + (c[i+1].At-c[i].At)*float64(step)/100)
				assert.GreaterOrEqual(t, v, low-1e-9)
				assert.LessOrEqual(t, v, high+1e-9)
				assert.GreaterOrEqual(t, (v-before)*(c[i+1].Value-c[i].Value), -1e-9, "it does not go back either")
				before = v
			}
		}
	}
}

func TestCurveOutOfOrder(t *testing.T) {
	c := Curve{{At: 0.8, Value: 1}, {At: 0.2, Value: 2}, {At: 1, Value: 3}}
	assert.NotEmpty(t, c.Problem())
	for step := range 101 {
		assert.False(t, math.IsNaN(c.At(float64(step)/100)))
	}
	assert.NotEmpty(t, Curve{{At: 2}}.Problem())
	assert.Empty(t, Curve{{}, {At: 0.5}, {At: 0.5}, {At: 1}}.Problem())
}

package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTheCloserTheLargerTheSteps(t *testing.T) {
	for name, c := range map[string]struct{ away, want float64 }{
		"near the middle": {20, 0},
		"inside the ring": {70, 45},
		"on the ring":     {100, 40},
		"far away":        {200, 41.3},
	} {
		assert.Equal(t, c.want, turnTo(41.3, c.away, 100), name)
	}
	assert.Equal(t, 90., turnTo(46, 20, 100))
	assert.Equal(t, 41.33, turnTo(41.333, 2000, 100), "far out, a point is less than a degree")
}

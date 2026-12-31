package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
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

// The circles are around the middle of the plane, and the marks on them begin at its X.
func TestTheDialOfAHandleThatTurns(t *testing.T) {
	flat := toolSpace{flat: scene.Matrix{A: 2, D: 2, X: 100, Y: 50}} // of the preview
	up := api.Plane{Middle: api.Vec3{X: 10}, X: api.Vec3{Y: -1}, Y: api.Vec3{X: 1}}
	g := grip{gizmo: gizmo{turns: true, value: valueOf(api.Vec2{X: 0, Y: 20}), at: flat.on(up)}}
	d := g.dial(g.at, placedPicture{scale: 3})
	assert.InDelta(t, 20*2*3, d.radius, 1e-9, "the handle is on it, in points")
	assert.Zero(t, d.zero(33))

	degrees, away, ok := d.heading(api.Vec2{X: 120, Y: 10}) // 20 above the middle, in units
	assert.True(t, ok)
	assert.InDelta(t, 0, degrees, 1e-9)
	assert.InDelta(t, d.radius, away, 1e-9)
	degrees, _, _ = d.heading(api.Vec2{X: 160, Y: 50})
	assert.InDelta(t, 90, degrees, 1e-9)
	assert.Equal(t, valueOf(45.), g.turnedTo(valueOf(api.Vec2{X: 10, Y: 11})), "what the user reads")
	g.value = valueOf(api.Vec2{X: 20}.Rotated(12))
	assert.Equal(t, valueOf(12.), g.turnedTo(g.value), "nobody has dragged it")
}

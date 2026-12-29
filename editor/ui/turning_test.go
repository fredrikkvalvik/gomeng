package ui

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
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

func TestTurnByZonesIn2D(t *testing.T) {
	sprite := protocol.ComponentState{Type: "Sprite"}
	turned := func(away float64) scene.Edit {
		v, at := foe(sprite)
		s := showGrips(t, v, at)
		sin, cos := math.Sincos(-52 * math.Pi / 180) // 38 degrees on from straight up
		s.dragIn(api.Vec2{X: 192, Y: 160 - 56}, api.Vec2{X: 192 + away*cos, Y: 160 + away*sin})
		if len(s.r.edits) == 0 {
			return nil
		}
		return s.r.edits[0]
	}
	assert.Nil(t, turned(15), "0 is closer than 90, so nothing changes")
	assert.Equal(t, fieldEdit(scene.TransformIndex, "Rotation", 45.), turned(40))
	assert.Equal(t, fieldEdit(scene.TransformIndex, "Rotation", 40.), turned(60))
	assert.Equal(t, fieldEdit(scene.TransformIndex, "Rotation", 38.), turned(130))
}

func TestTurnByZonesIn3D(t *testing.T) {
	turned := func(away float64) scene.Edit {
		s := newHandles(t)
		// Two pixels for a point: the ring is 192 pixels wide to each side, and lower along Z.
		sin, cos := math.Sincos(38 * math.Pi / 180)
		s.dragTo(392, 100, 200+2*away*cos, 100-2*away*sin*0.6)
		require.Len(t, s.r.edits, 1)
		return s.r.edits[0]
	}
	assert.Equal(t, set3D("Rotation", place3D(0, 45, 0)), turned(60))
	assert.Equal(t, set3D("Rotation", place3D(0, 40, 0)), turned(96))
	assert.Equal(t, set3D("Rotation", place3D(0, 38, 0)), turned(150))
}

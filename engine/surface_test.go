package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func TestSurfaceIn3D(t *testing.T) {
	h := newRoom(t,
		part(t, "land", "", in3D(20, 0, 0), boxOfSize(2, "#ff0000")), // its top is at a height of 1
		part(t, "tree", "land", in3D(0, 3, 0), boxOfSize(1, "#00ff00")),
	)
	above := &scene.Eye{Middle: api.Vec3{X: 20}, Distance: 20, Tilt: 89.999}
	places := h.g.Surface("land", []api.Vec2{{X: 100, Y: 50}, {X: 100, Y: 95}}, above)
	require.Len(t, places, 2)
	assert.InDelta(t, 1, places[0].Y, 1e-3, "it is on the land, through what is under that")
	assert.InDelta(t, 0, places[0].X, 1e-2)
	assert.InDelta(t, 0, places[1].Y, 1e-3, "beside it is its ground")
	assert.Greater(t, places[1].Z, 2.0)

	level := &scene.Eye{Middle: api.Vec3{X: 20, Y: 50}, Distance: 20}
	assert.Empty(t, h.g.Surface("land", []api.Vec2{{X: 100, Y: 5}}, level), "there is only sky")
	assert.Empty(t, h.g.Surface("gone", []api.Vec2{{}}, nil))
}

func TestSurfaceIn2D(t *testing.T) {
	map2D := placed(part(t, "map", "", &scene.Panel{}), 3, 4)
	map2D.Transform.Scale = api.Vec2{X: 2, Y: 2}
	h := newRoom(t, map2D) // a unit is 10 pixels
	assert.Equal(t, []api.Vec3{{X: 1, Y: -0.5}}, h.g.Surface("map", []api.Vec2{{X: 50, Y: 30}}, nil))
}

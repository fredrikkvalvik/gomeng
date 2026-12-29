package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// box is an entity in the 3D world, as the picture shows it.
func box() *protocol.Placement {
	return &protocol.Placement{Entity: "a", Outline: &scene.Outline{Seen: true, Middle: api.Vec3{X: 7, Y: 1}, Size: 2, At: api.Vec2{X: 50, Y: 50}}}
}

func TestPaintingAMapIn3D(t *testing.T) {
	// From above, one pixel of the map is two of the screen, 10 to the right.
	at := &protocol.Placement{Grid: scene.Matrix{A: 1, D: 1}, Outline: &scene.Outline{Plane: scene.Projective{{2, 0, 10}, {0, 2, 0}, {0, 0, 1}}}}
	on, ok := at.FromMap(api.Vec2{X: 3, Y: 4})
	assert.True(t, ok)
	assert.Equal(t, api.Vec2{X: 16, Y: 8}, on)
	back, ok := at.ToMap(on)
	assert.True(t, ok)
	assert.Equal(t, api.Vec2{X: 3, Y: 4}, back)
}

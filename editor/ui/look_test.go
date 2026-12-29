package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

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

package engine

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

func in3D(x, y, z float64) *scene.Transform3D {
	return &scene.Transform3D{Position: api.Vec3{X: x, Y: y, Z: z}, Scale: api.Vec3{X: 1, Y: 1, Z: 1}}
}

func TestScriptMovesIn3D(t *testing.T) {
	logs := logged(t)
	h := newHand(t, withScript(part(t, "climber", "", in3D(1, 2, 3)), "Climber"))
	step, err := value.Of(api.Vec3{Y: 0.5})
	require.NoError(t, err)
	h.sets("climber", "Step", step)
	h.moves(0, 0)
	h.moves(0, 0)
	e := h.g.Entity("climber")
	place := scene.ComponentsOf[scene.Transform3D](e)[0]
	assert.Equal(t, api.Vec3{X: 1, Y: 3, Z: 3}, place.Position)
	assert.Equal(t, api.Vec3{Y: 90}, place.Rotation)
	assert.Equal(t, scene.NewTransform(), e.Transform, "2D does not count")
	var steps []api.Vec3
	h.seen("climber", "Steps", &steps)
	assert.Equal(t, []api.Vec3{{X: 1, Y: 2.5, Z: 3}, {X: 1, Y: 3, Z: 3}}, steps)
	assert.Equal(t, 1, strings.Count(logs.String(), "turns or scales"), logs.String())
	assert.Equal(t, 1, strings.Count(logs.String(), "moves an entity"))
}

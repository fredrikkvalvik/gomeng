package engine

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Once scripts have changed what runs, edits are adapted to that.
func TestUndoOfAMoveIn3D(t *testing.T) {
	for _, strayed := range []bool{false, true} {
		t.Run(fmt.Sprintf("strayed %t", strayed), func(t *testing.T) {
			h := newRoom(t,
				part(t, "p", "", &scene.Transform3D{Rotation: api.Vec3{Y: 45}, Scale: api.Vec3{X: 3, Y: 1, Z: 1}}),
				part(t, "c", "", &scene.Transform3D{Position: api.Vec3{X: 1}, Rotation: api.Vec3{Y: 20}, Scale: api.Vec3{X: 1, Y: 1, Z: 1}}))
			w, c := h.g.current, h.g.Entity("c")
			w.strayed = strayed
			flat, before := c.Transform, *scene.ComponentsOf[scene.Transform3D](c)[0]
			move, err := w.scene.Move("c", scene.Destination{Parent: "p"})
			require.NoError(t, err)
			require.NoError(t, h.g.Apply(move))
			last := len(w.scene.Entities()) - 1
			require.NoError(t, h.g.Apply(scene.MoveEntity{Entity: "c", At: []int{last}, Transform: &flat, Transform3D: &before}))
			assert.Equal(t, before, *scene.ComponentsOf[scene.Transform3D](h.g.Entity("c"))[0])
		})
	}
}

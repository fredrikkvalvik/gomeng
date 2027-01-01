package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// inCamp opens a tool of a camp that has a hill behind its middle, 2 high and from 1 to 3 on X.
func inCamp(t *testing.T, tool string, test func(*editortest.Editor, *editortest.Tool, func() Camp)) {
	editortest.Run(t, armed, func(t *testing.T, e *editortest.Editor) {
		e.Game.HasInPreviews(api.PreviewHandle{Name: "Far", Place: api.Vec3{X: -4, Z: -4}, Is3D: true})
		e.Game.HasAHill(scene.Box{Min: api.Vec3{X: 1, Z: -3}, Max: api.Vec3{X: 3, Y: 2, Z: -1}})
		e.Table("camps", func(camps *editortest.Table) {
			camps.Entry("north", func(north *editortest.Entry) {
				north.Tool(tool, func(open *editortest.Tool) {
					test(e, open, func() (c Camp) {
						if v, ok := north.InGame("Tent").(api.Value); ok {
							require.NoError(t, value.Into(v, &c.Tent))
						} else if at, ok := north.InGame("Tent").(api.Vec3); ok {
							c.Tent = at
						}
						if v, ok := north.InGame("Path").(api.Value); ok {
							require.NoError(t, value.Into(v, &c.Path))
						}
						return c
					})
				})
			})
		})
	})
}

func near(t *testing.T, want, is api.Vec3) {
	t.Helper()
	assert.InDelta(t, 0, want.Sub(is).Length(), 0.06, "%v is not at %v", is, want)
}

func TestDragOntoAHill(t *testing.T) {
	inCamp(t, "Pitch", func(e *editortest.Editor, pitch *editortest.Tool, camp func() Camp) {
		pitch.Drag(pitch.Handle("Tent"), editortest.InPreviewWorld(2, 2, -2))
		near(t, api.Vec3{X: 2, Y: 2, Z: -2}, camp().Tent)
		e.Press("cmd+z")
		assert.Zero(t, camp().Tent, "a drag is one step")
		pitch.Drag(pitch.Handle("Tent"), editortest.InPreviewWorld(-2, 0, 1))
		near(t, api.Vec3{X: -2, Z: 1}, camp().Tent)
	})
}

// The place on a side is exactly between what is on the hill and what is beside it.
func TestDragOntoTheSideOfAHill(t *testing.T) {
	for _, from := range []float64{0, 90, 180, 270} {
		t.Run(fmt.Sprint(from), func(t *testing.T) {
			inCamp(t, "Pitch", func(e *editortest.Editor, pitch *editortest.Tool, camp func() Camp) {
				lookFrom(e, from, 20)
				eye := e.Game.Preview().Eye.Place().Origin()
				side := api.Vec3{X: 2, Y: 1, Z: -2} // the middle of the side that is seen best
				if x, z := eye.X-2, eye.Z+2; x*x > z*z {
					side.X += x / max(x, -x)
				} else {
					side.Z += z / max(z, -z)
				}
				pitch.Drag(pitch.Handle("Tent"), editortest.InPreviewWorld(side.X, side.Y, side.Z))
				tent := camp().Tent
				near(t, side, tent)
				assert.True(t, tent.X > 1 && tent.X < 3 && tent.Z > -3 && tent.Z < -1, "%v is beside the hill, from %v", tent, from)
			})
		})
	}
}

func TestEscapeWhileDraggingOverAHill(t *testing.T) {
	inCamp(t, "Pitch", func(e *editortest.Editor, pitch *editortest.Tool, camp func() Camp) {
		pitch.Hold(pitch.Handle("Tent"), func(d *editortest.Drag) {
			d.To(editortest.InPreviewWorld(2, 2, -2))
			assert.NotNil(t, e.Game.Preview().Try, "the preview already shows it")
			e.Press("escape")
		})
		assert.Zero(t, camp().Tent)
		assert.Nil(t, e.Game.Preview().Try)
	})
}

func TestDrawOverAHill(t *testing.T) {
	inCamp(t, "Walk", func(_ *editortest.Editor, walk *editortest.Tool, camp func() Camp) {
		walk.Drag(editortest.InPreviewWorld(-1, 0, 1), editortest.InPreviewWorld(2, 2, -2))
		path := camp().Path
		require.NotEmpty(t, path)
		near(t, api.Vec3{X: -1, Z: 1}, path[0])
		near(t, api.Vec3{X: 2, Y: 2, Z: -2}, path[len(path)-1])
	})
}

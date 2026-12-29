package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// inFlight opens the trajectory of a shot, which goes from the left to the right in a 2D
// preview: 8 units long.
func inFlight(t *testing.T, shot string, test func(*testing.T, *editortest.Editor, *editortest.Trajectory)) {
	flyBetween(t, shot, api.PreviewHandle{Name: "From", Place: api.Vec3{X: -4}}, api.PreviewHandle{Name: "To", Place: api.Vec3{X: 4}}, test)
}

func flyBetween(t *testing.T, shot string, from, to api.PreviewHandle, test func(*testing.T, *editortest.Editor, *editortest.Trajectory)) {
	editortest.Run(t, armed, func(t *testing.T, e *editortest.Editor) {
		e.Game.FliesInPreviews(from, to)
		e.Table("shots", func(shots *editortest.Table) {
			shots.Entry(shot, func(shot *editortest.Entry) {
				shot.Trajectory("Flight", func(w *editortest.Trajectory) { test(t, e, w) })
			})
		})
	})
}

func TestDragAPointOfATrajectory(t *testing.T) {
	inFlight(t, "stone", func(t *testing.T, e *editortest.Editor, w *editortest.Trajectory) {
		e.Drag(w.Place(0.5, 0.25), w.Place(0.25, 0.375))
		assert.Equal(t, []api.TrajectoryPoint{{Along: 0.25, Arc: 0.375}}, w.InGame().Shape)
		e.Press("cmd+z")
		assert.Equal(t, 0.5, w.InGame().Shape[0].Along, "a drag is one step")

		e.Hold(w.Place(0.5, 0.25), func(d *editortest.Drag) {
			d.To(w.Place(0.25, 0.125))
			assert.NotNil(t, e.Game.Preview().Try, "the game already shows it")
			assert.Equal(t, 0.5, w.InGame().Shape[0].Along)
			e.Press("escape")
		})
		assert.Equal(t, 0.5, w.InGame().Shape[0].Along)
		assert.Nil(t, e.Game.Preview().Try)
	})
}

func TestPointsOfATrajectory(t *testing.T) {
	inFlight(t, "arrow", func(t *testing.T, e *editortest.Editor, w *editortest.Trajectory) {
		assert.Empty(t, w.InGame().Shape)
		e.DoubleClick(w.Place(0.25, 0))
		e.DoubleClick(w.Place(0.75, 0))
		require.Len(t, w.InGame().Shape, 2)
		assert.InDelta(t, 0.25, w.InGame().Shape[0].Along, 0.02)
		assert.InDelta(t, 0.75, w.InGame().Shape[1].Along, 0.02)
		w.Button("Smooth or corner in")
		assert.True(t, w.InGame().Shape[1].Corner, "the new one is selected")
		e.Drag(w.Place(0.25, 0), w.Place(0.25, 0.25))
		w.Button("Delete the point of")
		require.Len(t, w.InGame().Shape, 1)
		assert.True(t, w.InGame().Shape[0].Corner)
		assert.True(t, w.IsDisabled("Delete the point of Flight"))
		e.Click(w.Place(0.75, 0))
		e.Press("backspace")
		assert.Empty(t, w.InGame().Shape)
	})
}

func TestReadyMadeTrajectories(t *testing.T) {
	inFlight(t, "arrow", func(t *testing.T, e *editortest.Editor, w *editortest.Trajectory) {
		w.Become("Bounce")
		assert.Len(t, w.InGame().Shape, 3)
		w.Become("Straight")
		assert.Empty(t, w.InGame().Shape)
		e.Press("cmd+s")
		assert.Equal(t, 1, strings.Count(e.Read("data/shots.toml"), "flight"), "a straight one says nothing")
	})
}

func TestTheOtherPartsOfATrajectory(t *testing.T) {
	inFlight(t, "stone", func(t *testing.T, e *editortest.Editor, w *editortest.Trajectory) {
		w.Part("Sideways", func(sideways *editortest.Field) { sideways.Click() })
		assert.True(t, w.InGame().Sideways)
		assert.Len(t, w.InGame().Shape, 1)
		w.Part("Speed", func(speed *editortest.Field) { speed.Fill("7.5") })
		assert.Equal(t, 7.5, w.InGame().Speed)
		w.Part("Pace", func(pace *editortest.Field) {
			pace.Curve(func(c *editortest.Curve) {
				c.DoubleClick(c.Place(0.5, 0.5))
				c.Drag(c.Place(0.5, 0.5), c.Place(0.5, 0.25))
				c.Drag(c.Place(1, 1), c.Place(1, 0.5))
			})
		})
		pace := w.InGame().Pace
		require.Len(t, pace, 3)
		assert.InDelta(t, 0.25, pace[1].Value, 0.02)
		assert.Equal(t, 1.0, pace[2].Value, "it always arrives")
	})
}

func TestATrajectoryIn3D(t *testing.T) {
	from, to := api.PreviewHandle{Name: "From", Is3D: true, Place: api.Vec3{X: -3}}, api.PreviewHandle{Name: "To", Is3D: true, Place: api.Vec3{X: 3}}
	flyBetween(t, "stone", from, to, func(t *testing.T, e *editortest.Editor, w *editortest.Trajectory) {
		e.Drag(w.Place(0.5, 0.25), w.Place(0.25, 0.4))
		assert.InDelta(t, 0.25, w.InGame().Shape[0].Along, 0.02)
		assert.InDelta(t, 0.4, w.InGame().Shape[0].Arc, 0.02)
	})
}

func TestMoveTheEndOfATrajectory(t *testing.T) {
	inFlight(t, "stone", func(t *testing.T, e *editortest.Editor, w *editortest.Trajectory) {
		e.Drag(editortest.InPreview(4, 0), editortest.InPreview(2, 2))
		e.Drag(w.Place(0.5, 0.25), w.Place(0.5, 0.5))
		assert.InDelta(t, 0.5, w.InGame().Shape[0].Arc, 0.02)
	})
}

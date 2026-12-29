package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestSnapIn2D(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Snap to steps")
		e.Entity("Square", func(square *editortest.Entity) {
			square.DragTo(api.Vec2{X: 121, Y: 100})
			assert.Equal(t, api.Vec2{X: 128, Y: 100}, square.Place(), "only what changes snaps")
			e.Press("left")
			assert.Equal(t, api.Vec2{X: 112, Y: 100}, square.Place())
			e.Press("down")
			assert.Equal(t, api.Vec2{X: 112, Y: 112}, square.Place(), "to the next step")
			e.Fill("Step", "10")
			e.Click(editortest.At(112, 112))
			e.Press("right")
			assert.Equal(t, api.Vec2{X: 120, Y: 112}, square.Place())
		})
		e.Click("Snap to steps")
		e.Click(editortest.At(120, 112))
		e.Press("right")
		e.Entity("Square", func(square *editortest.Entity) {
			assert.Equal(t, api.Vec2{X: 121, Y: 112}, square.Place(), "it is off")
		})
	})
}

func TestSnapUnderATurnedParent(t *testing.T) {
	editortest.Run(t, turned, func(t *testing.T, e *editortest.Editor) {
		e.Click("Snap to steps")
		e.Entity("Square", func(square *editortest.Entity) {
			at := square.Place()
			square.DragTo(api.Vec2{X: at.X + 21, Y: at.Y})
			assert.Equal(t, api.Vec2{X: 50, Y: -128}, square.Transform().Position, "-121 is closest to that")
		})
	})
}

func TestSnapIn3D(t *testing.T) {
	odd := valley.With("scenes/main.toml", "format = 1\n\n[[entity]]\nid = \"ball\"\nname = \"Ball\"\n\n[[entity.component]]\ntype = \"Transform3D\"\nposition = [1.0, 0.3, 0.7]\n")
	editortest.Run(t, odd, func(t *testing.T, e *editortest.Editor) {
		e.Click("Snap to steps")
		e.Fill("Step in metres", "2")
		e.Entity("Ball", func(ball *editortest.Entity) {
			ball.Handle("along X", by(2.4, 0))
			assert.Equal(t, api.Vec3{X: 4, Y: 0.3, Z: 0.7}, ball.Place3D(), "Y and Z stay off the steps")
			e.Click(editortest.InWorld(4, 0.3, 0.7))
			e.Press("right")
			assert.Equal(t, api.Vec3{X: 6, Y: 0.3, Z: 0.7}, ball.Place3D())
			e.Click("Snap to steps")
			e.Click(editortest.InWorld(6, 0.3, 0.7))
			e.Press("right")
			assert.Equal(t, api.Vec3{X: 6.1, Y: 0.3, Z: 0.7}, ball.Place3D())
		})
	})
}

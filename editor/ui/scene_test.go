package ui

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// square is an entity at 100, 50 whose parent is turned a quarter to the right,
// so that right in the scene is up for the entity.
func square() *protocol.Placement {
	parent := scene.NewTransform()
	parent.Rotation = 90
	at := api.Vec2{X: 50, Y: -100}
	world := scene.NewTransform()
	world.Position = at
	return &protocol.Placement{
		Entity: "a", Transform: world, Parent: parent.Matrix(), Look: parent.Matrix().Mul(world.Matrix()),
		Areas: []scene.Rect{{Min: api.Vec2{X: -10, Y: -10}, Max: api.Vec2{X: 10, Y: 10}}},
	}
}

// newStage returns a paused game whose picture shows at half its size, from the
// corner of the panel.
func newStage(t *testing.T, selected *protocol.Placement) *screen {
	t.Helper()
	s := newScreen(t)
	s.show(session.View{Phase: session.Running, SceneFile: "main.toml", Selected: &protocol.EntityState{ID: "a", Transform: scene.Transform{Position: api.Vec2{X: 50, Y: -100}}}})
	s.m.panel.take(protocol.Picture{Size: image.Pt(200, 100), Screen: image.Pt(400, 200), Scale: 0.5, Selected: selected})
	s.resize(sceneID, 200, 100)
	return s
}

// mouse sends events to the panel. The coordinates are in the scene.
func (s *screen) mouse(phase string, x, y float64) {
	s.t.Helper()
	s.m.panel.pointer(fluidui.SurfacePointer{Phase: phase, X: x / 2, Y: y / 2})
	s.frame()
}

func TestPlace(t *testing.T) {
	picture := &protocol.Picture{Size: image.Pt(800, 400), Screen: image.Pt(400, 200), Scale: 2}
	shown := place(picture, 401, 300, 2)
	assert.Equal(t, fluidui.Rect{X: 0.5, Y: 50, W: 400, H: 200}, shown.bounds, "one pixel of the picture is one on the screen")
	x, y := shown.fromScreen(api.Vec2{X: 100, Y: 20})
	assert.Equal(t, api.Vec2{X: 100, Y: 20}, shown.toScreen(x, y))

	// Pictures are smaller than the panel while things move.
	small := &protocol.Picture{Size: image.Pt(640, 360), Screen: image.Pt(320, 180), Scale: 2, Corner: api.Vec2{X: 7}}
	shown = place(small, 640, 360, 2)
	assert.Equal(t, placedPicture{bounds: fluidui.Rect{W: 640, H: 360}, scale: 2, pan: api.Vec2{X: 7}}, shown)

	// A picture from before the panel became smaller is made to fit.
	assert.Equal(t, 200.0, place(picture, 200, 300, 2).bounds.W)
	assert.Zero(t, place(nil, 401, 300, 2))
}

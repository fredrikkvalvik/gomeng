package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// box is an entity in the 3D world, as the picture shows it.
func box() *protocol.Placement {
	return &protocol.Placement{Entity: "a", Outline: &scene.Outline{Seen: true, Middle: api.Vec3{X: 7, Y: 1}, Size: 2, At: api.Vec2{X: 50, Y: 50}}}
}

// newWorld is newStage for a scene that has something in the 3D world.
func newWorld(t *testing.T) (*screen, session.View) {
	t.Helper()
	s := newStage(t, box())
	v := session.View{
		Phase: session.Running, SceneFile: "main.toml", Entities: []session.Entity{{ID: "a", Name: "Box", Is3D: true}},
		Selected: &protocol.EntityState{ID: "a", Transform: scene.NewTransform(), Components: []protocol.ComponentState{
			{Type: "Transform3D", Fields: []api.Field{
				{Name: "Position", Value: api.Value{Kind: api.KindList, List: []api.Value{float(7), float(1), float(0)}}},
			}},
		}},
	}
	s.show(v)
	return s, v
}

// eyeAsked returns the eye that the panel asks pictures from.
func (s *screen) eyeAsked() *scene.Eye {
	s.t.Helper()
	s.frame()
	return s.r.eye
}

func TestZoomingIn3DNeverStops(t *testing.T) {
	s, _ := newWorld(t)
	s.eyeAsked()
	eye := func() api.Vec3 { return s.eyeAsked().Place().Origin() }
	way := home.Place().Axis(2).Unit().Mul(-1)
	for range 60 {
		before := eye()
		s.press(sceneID + "/in")
		assert.Greater(t, eye().Sub(before).Dot(way), 0.1)
	}
}

func TestClickIn3DSelects(t *testing.T) {
	s, v := newWorld(t)
	s.mouse("down", 100, 50)
	s.mouse("up", 102, 50)
	assert.Equal(t, api.Vec2{X: 102, Y: 50}, s.r.pickedAt)
	s.answer(box())
	assert.Equal(t, "a", s.r.selected)

	s.m.ownEye.Set(false)
	s.show(v)
	s.mouse("down", 100, 50)
	s.answer(box())
	s.mouse("move", 200, 50)
	s.mouse("up", 200, 50)
	assert.Empty(t, s.r.previews, "what is in the 3D world cannot be dragged")
	s.m.panel.key(fluidui.KeyLeft, fluidui.Modifiers{})
	assert.Empty(t, s.r.edits)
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

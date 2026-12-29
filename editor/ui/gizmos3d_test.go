package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// newHandles shows a box that is seen from in front and above, at 200, 100 on the screen.
// X goes to the right with 10 pixels for a metre, Y up with 8 and Z down with 6.
func newHandles(t *testing.T) *screen {
	t.Helper()
	s, v := newWorld(t)
	at := box()
	at.Outline.Frame = &scene.Frame{
		Transform: scene.Transform3D{Position: api.Vec3{X: 7, Y: 1}, Scale: api.Vec3{X: 1, Y: 1, Z: 1}},
		Parent:    scene.Matrix3D{{10, 0, 0, 130}, {0, -8, 6, 108}, {0, 0, 0, 0}, {0, 0, 0, 1}},
	}
	s.m.panel.newest.Selected = at
	s.show(v)
	return s
}

func place3D(x, y, z float64) api.Value { return valueOf(api.Vec3{X: x, Y: y, Z: z}) }

func set3D(field string, v api.Value) scene.SetField {
	return scene.SetField{Entity: "a", Component: 0, Field: field, Value: v}
}

func (s *screen) dragTo(x, y, toX, toY float64) {
	s.t.Helper()
	s.mouse("down", x, y)
	s.mouse("move", toX, toY)
	s.mouse("up", toX, toY)
}

func TestMoveIn3D(t *testing.T) {
	for name, c := range map[string]struct {
		from, to [2]float64
		want     api.Value
	}{
		"level":              {[2]float64{200, 100}, [2]float64{220, 130}, place3D(9, 1, 5)},
		"along X, not aside": {[2]float64{250, 100}, [2]float64{270, 130}, place3D(9, 1, 0)},
		"up":                 {[2]float64{200, 50}, [2]float64{230, 34}, place3D(7, 3, 0)},
		"along Z":            {[2]float64{200, 150}, [2]float64{200, 162}, place3D(7, 1, 2)},
	} {
		s := newHandles(t)
		eye := s.eyeAsked()
		s.dragTo(c.from[0], c.from[1], c.to[0], c.to[1])
		require.Len(t, s.r.edits, 1, name)
		assert.Equal(t, set3D("Position", c.want), s.r.edits[0], name)
		assert.Equal(t, s.r.edits[0], s.r.previews[len(s.r.previews)-1], name)
		assert.Equal(t, eye, s.eyeAsked(), "the view stays")
	}
}

func TestTurnIn3D(t *testing.T) {
	s := newHandles(t)
	// The ring is 192 pixels wide to each side, and lower in the direction of Z.
	s.dragTo(392, 100, 200, 100-192*0.6)
	require.Len(t, s.r.edits, 1)
	assert.Equal(t, set3D("Rotation", place3D(0, 90, 0)), s.r.edits[0], "from X to -Z is to the left")
}

func TestHandlesIn3DLeaveTheViewAlone(t *testing.T) {
	s := newHandles(t)
	eye := s.eyeAsked()
	s.mouse("down", 200, 100)
	s.mouse("move", 220, 130)
	s.m.panel.zoomEye(2)
	assert.Equal(t, eye, s.eyeAsked(), "what is dragged would jump")
	s.m.panel.key(fluidui.KeyEscape, fluidui.Modifiers{})
	assert.Equal(t, set3D("Position", place3D(7, 1, 0)), s.r.previews[len(s.r.previews)-1])
	s.mouse("up", 220, 130)
	assert.Empty(t, s.r.edits)

	s.dragTo(300, 180, 320, 180)
	assert.NotEqual(t, eye, s.eyeAsked(), "beside the handles, a drag turns the view")
	s.mouse("down", 200, 100)
	s.mouse("up", 200, 100)
	assert.Equal(t, api.Vec2{X: 200, Y: 100}, s.r.pickedAt, "a click on a handle is for what is below it")
}

func TestHandlesThatWouldJump(t *testing.T) {
	kinds := func(level float64) (moves, turns int) {
		f := &scene.Frame{Parent: scene.Matrix3D{{10, 0, 0, 0}, {0, -10, level, 0}, {0, 0, 0, 0}, {0, 0, 0, 1}}}
		shown := placedPicture{scale: 1}
		at := &protocol.Placement{Outline: &scene.Outline{Frame: f}}
		return len(gizmo{kind: gizmoMove3D}.grips(at, shown)), len(gizmo{kind: gizmoTurn3D}.grips(at, shown))
	}
	moves, turns := kinds(5)
	assert.Equal(t, []int{4, 1}, []int{moves, turns})
	moves, turns = kinds(0.2)
	assert.Equal(t, []int{2, 0}, []int{moves, turns}, "from the side, one can only see X and Y")
}

func TestArrowKeysIn3D(t *testing.T) {
	s := newHandles(t)
	eye := s.eyeAsked()
	for _, c := range []struct {
		key   fluidui.Key
		shift bool
		want  api.Value
	}{
		{fluidui.KeyRight, false, place3D(7.1, 1, 0)},
		{fluidui.KeyUp, false, place3D(7, 1, -0.1)},
		{fluidui.KeyLeft, true, place3D(6, 1, 0)},
	} {
		s.m.panel.key(c.key, fluidui.Modifiers{Shift: c.shift})
		assert.Equal(t, set3D("Position", c.want), s.r.edits[len(s.r.edits)-1])
	}
	// From the right side, X leads away from the user.
	s.m.panel.newest.Selected.Outline.Frame.Parent = scene.Matrix3D{{0, 0, -10, 0}, {-6, -8, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 1}}
	s.m.panel.key(fluidui.KeyRight, fluidui.Modifiers{})
	assert.Equal(t, set3D("Position", place3D(7, 1, -0.1)), s.r.edits[3])
	s.m.panel.key(fluidui.KeyUp, fluidui.Modifiers{})
	assert.Equal(t, set3D("Position", place3D(7.1, 1, 0)), s.r.edits[4])
	assert.Equal(t, eye, s.eyeAsked())

	s.m.panel.newest.Selected = nil
	s.m.panel.key(fluidui.KeyUp, fluidui.Modifiers{})
	assert.Len(t, s.r.edits, 5)
	assert.NotEqual(t, eye, s.eyeAsked(), "with nothing selected, they move the view")
}

// A model of 4 by 2 by 2 metres that stands on the ground.
func newModelBox(t *testing.T, components ...protocol.ComponentState) *screen {
	t.Helper()
	s := newHandles(t)
	f := s.m.panel.newest.Selected.Outline.Frame
	f.Own = f.Parent.Mul(scene.MoveTo(f.Transform.Position))
	f.Covers = &scene.Box{Min: api.Vec3{X: -4, Z: -4}, Max: api.Vec3{X: 4, Y: 5, Z: 4}}
	s.m.state.Components[0].Fields = append(s.m.state.Components[0].Fields, api.Field{Name: "Scale", Value: place3D(1, 1, 1)})
	s.m.state.Components = append(s.m.state.Components, components...)
	return s
}

// gripOn returns where the grip is on the screen that stretches from a place on the box.
func (s *screen) gripOn(part api.Vec3) (x, y float64) {
	s.t.Helper()
	p := s.m.panel
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, g := range p.selectedGrips() {
		if g.kind == gizmoStretch3D && g.part == part {
			return 2 * g.line[0].X, 2 * g.line[0].Y
		}
	}
	require.Fail(s.t, "no such grip", part)
	return 0, 0
}

func TestStretchIn3D(t *testing.T) {
	s := newModelBox(t)
	x, y := s.gripOn(api.Vec3{X: 4})
	s.dragTo(x, y, x+20, y+7)
	assert.Equal(t, set3D("Scale", place3D(1.5, 1, 1)), s.r.edits[0], "a side goes one way")

	s = newModelBox(t)
	corner := api.Vec3{X: 4, Y: 5, Z: 4}
	x, y = s.gripOn(corner)
	s.dragTo(x, y, x+40, y-16) // where the corner of a box twice as large is
	assert.Equal(t, set3D("Scale", place3D(2, 2, 2)), s.r.edits[0], "a corner keeps the proportions")

	s = newModelBox(t)
	x, y = s.gripOn(corner)
	s.dragTo(x, y, x-400, y)
	for _, v := range s.r.edits[0].(scene.SetField).Value.List {
		assert.Positive(t, v.Float, "it cannot be mirrored or vanish")
	}
	p := s.m.panel
	for _, g := range p.selectedGrips() {
		assert.False(t, g.kind == gizmoStretch3D && g.part == api.Vec3{}, "the lower side is where the entity is")
	}
}

func TestAShapeChangesItsSize(t *testing.T) {
	s := newModelBox(t, protocol.ComponentState{Type: "Shape", Fields: []api.Field{{Name: "Size", Value: place3D(8, 5, 8)}}})
	x, y := s.gripOn(api.Vec3{X: 4})
	s.dragTo(x, y, x+20, y)
	assert.Equal(t, scene.SetField{Entity: "a", Component: 1, Field: "Size", Value: place3D(12, 5, 8)}, s.r.edits[0])
}

// Something 2D that moves with a 3D entity has the grips of 2D, on its plane.
func TestFlatThingsIn3D(t *testing.T) {
	s, v := newWorld(t)
	at := box()
	at.Areas = []scene.Rect{{Min: api.Vec2{X: -20, Y: -20}, Max: api.Vec2{X: 20, Y: 20}}}
	at.Outline.Beside = scene.Projective{{20, 0, 200}, {0, 10, 100}, {0, 0, 1}}
	at.Outline.Plane = scene.Projective{{4, 0, 200}, {0, 2, 100}, {0, 0, 1}}
	at.Transform = scene.NewTransform()
	v.Selected = &protocol.EntityState{ID: "a", Transform: scene.NewTransform()}
	s.m.panel.newest.Selected = at
	s.show(v)
	s.dragTo(200, 100, 240, 110)
	require.Len(t, s.r.edits, 1)
	assert.Equal(t, moveTo("a", api.Vec2{X: 2, Y: 1}), s.r.edits[0])
	s.dragTo(200, 100-40-2*turnGap, 200+80+2*turnGap, 100)
	require.Len(t, s.r.edits, 2)
	assert.Equal(t, "Rotation", s.r.edits[1].(scene.SetField).Field)
	s.m.panel.key(fluidui.KeyRight, fluidui.Modifiers{})
	require.Len(t, s.r.edits, 3)
	assert.Equal(t, moveTo("a", api.Vec2{X: 0.01}), s.r.edits[2])
}

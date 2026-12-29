package ui

import (
	"image"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// foe is a view of an entity at 6, 5 in units of 16 pixels, with these components. It
// covers 32 by 32 pixels around 96, 80 on the game's screen.
func foe(components ...protocol.ComponentState) (session.View, *protocol.Placement) {
	transform := scene.NewTransform()
	transform.Position = api.Vec2{X: 6, Y: 5}
	field := func(name, gizmo string, vec bool) api.FieldShape {
		shape := api.Shape{Kind: api.KindFloat}
		if vec {
			shape = api.Shape{Kind: api.KindList, Vec2: true}
		}
		return api.FieldShape{Name: name, Shape: shape, Gizmo: gizmo}
	}
	return session.View{
		Phase: session.Running, SceneFile: "main.toml",
		Types: api.Types{Scripts: []api.ScriptType{{Name: "Foe", Fields: []api.FieldShape{
			field("Sight", api.GizmoRadius, false), field("Reach", api.GizmoBox, true), field("Home", api.GizmoPoint, true), field("Speed", "", false),
		}}}},
		Selected: &protocol.EntityState{ID: "a", Transform: transform, Components: components},
	}, &protocol.Placement{
		Entity: "a", Transform: transform, Parent: scene.Matrix{A: 16, D: 16}, Look: scene.Matrix{A: 1, D: 1, X: 96, Y: 80},
		Areas: []scene.Rect{{Min: api.Vec2{X: -16, Y: -16}, Max: api.Vec2{X: 16, Y: 16}}},
	}
}

func script(fields ...api.Field) protocol.ComponentState {
	return protocol.ComponentState{Type: "Script", Script: "Foe", Fields: fields}
}

// showGrips shows the picture with two points for a pixel of the game.
func showGrips(t *testing.T, v session.View, at *protocol.Placement) *screen {
	t.Helper()
	s := newStage(t, nil)
	s.show(v)
	s.m.panel.take(protocol.Picture{Size: image.Pt(400, 200), Screen: image.Pt(200, 100), Scale: 2, Selected: at})
	s.frame()
	s.m.panel.shown = placedPicture{bounds: fluidui.Rect{W: 400, H: 200}, scale: 2}
	return s
}

// dragIn sends a whole drag, in points.
func (s *screen) dragIn(from, to api.Vec2) {
	s.t.Helper()
	s.pointer("down", from)
	s.pointer("move", to)
	s.pointer("up", to)
}

func (s *screen) pointer(phase string, at api.Vec2) {
	s.t.Helper()
	s.m.panel.pointer(fluidui.SurfacePointer{Phase: phase, X: at.X, Y: at.Y})
	s.frame()
	s.m.panel.shown = placedPicture{bounds: fluidui.Rect{W: 400, H: 200}, scale: 2} // the frame has placed it again
}

func fieldEdit(component int, field string, v any) scene.Edit {
	return scene.SetField{Entity: "a", Component: component, Field: field, Value: valueOf(v)}
}

func TestDragGizmos(t *testing.T) {
	vec := func(x, y float64) api.Vec2 { return api.Vec2{X: x, Y: y} }
	sight := script(api.Field{Name: "Sight", Value: valueOf(2.)})
	reach := script(api.Field{Name: "Reach", Value: valueOf(vec(2, 1.5))})
	home := script(api.Field{Name: "Home", Value: valueOf(vec(1.5, 0))})
	panel := protocol.ComponentState{Type: "Panel", Fields: []api.Field{{Name: "Size", Value: valueOf(vec(32, 32))}}}
	image := protocol.ComponentState{Type: "Panel", Fields: []api.Field{{Name: "Size", Value: valueOf(vec(0, 0))}}}
	sprite := protocol.ComponentState{Type: "Sprite"}
	// The entity is at 192, 160 in the panel, and a unit is 32 points.
	for name, test := range map[string]struct {
		component protocol.ComponentState
		from, to  api.Vec2
		want      scene.Edit
	}{
		"radius":                 {sight, vec(192+64, 160), vec(192+96, 160), fieldEdit(0, "Sight", 3.)},
		"radius anywhere":        {sight, vec(192, 160-64), vec(192, 160-32), fieldEdit(0, "Sight", 1.)},
		"radius is rounded":      {sight, vec(192+64, 160), vec(192+75.3, 160), fieldEdit(0, "Sight", 2.35)},
		"a grab beside the line": {sight, vec(192+61, 160), vec(192+93, 160), fieldEdit(0, "Sight", 3.)},
		"radius has an end":      {sight, vec(192+4, 160+64), vec(192+4, 160), fieldEdit(0, "Sight", 0.12)},
		"side of a box":          {reach, vec(192-64, 170), vec(192-96, 199), fieldEdit(0, "Reach", vec(3, 1.5))},
		"corner of a box":        {reach, vec(192+64, 160+48), vec(192+96, 160+16), fieldEdit(0, "Reach", vec(3, 0.5))},
		"point":                  {home, vec(192+48, 160), vec(192+48-32, 160+64), fieldEdit(0, "Home", vec(0.5, 2))},
		"side of a size":         {panel, vec(192+38, 160), vec(192+48, 163), fieldEdit(0, "Size", vec(42, 32))},
		"corner of a size":       {panel, vec(192-38, 160-38), vec(192-48, 160-28), fieldEdit(0, "Size", vec(42, 22))},
		"size of the image":      {image, vec(192, 160+38), vec(192, 160+48), fieldEdit(0, "Size", vec(0, 42))},
		"side of a scale":        {sprite, vec(192+38, 160), vec(192+70, 160), fieldEdit(scene.TransformIndex, "Scale", vec(2, 1))},
		"corner of a scale":      {sprite, vec(192+38, 160+38), vec(192+54, 160+54), fieldEdit(scene.TransformIndex, "Scale", vec(1.5, 1.5))},
		"a scale cannot mirror":  {sprite, vec(192+38, 160), vec(192-99, 160), fieldEdit(scene.TransformIndex, "Scale", vec(0.01, 1))},
		"rotation":               {sprite, vec(192, 160-56), vec(192+50, 160-50), fieldEdit(scene.TransformIndex, "Rotation", 45.)},
		"rotation in between":    {sprite, vec(192, 160-56), vec(192+22, 160-60), fieldEdit(scene.TransformIndex, "Rotation", 20.)},
		"rotation stops near 15": {sprite, vec(192, 160-56), vec(192+17, 160-60), fieldEdit(scene.TransformIndex, "Rotation", 15.)},
	} {
		t.Run(name, func(t *testing.T) {
			s := showGrips(t, onlyView(foe(test.component)), onlyPlacement(foe()))
			s.dragIn(test.from, test.to)
			require.Equal(t, []scene.Edit{test.want}, s.r.edits)
			assert.Equal(t, s.r.edits, s.r.previews)
			assert.Nil(t, s.r.picked)
		})
	}
}

func onlyView(v session.View, _ *protocol.Placement) session.View              { return v }
func onlyPlacement(_ session.View, at *protocol.Placement) *protocol.Placement { return at }

func TestCancelAGizmo(t *testing.T) {
	v, at := foe(script(api.Field{Name: "Sight", Value: valueOf(2.)}))
	s := showGrips(t, v, at)
	s.pointer("down", api.Vec2{X: 256, Y: 160})
	s.pointer("move", api.Vec2{X: 288, Y: 160})
	require.True(t, s.m.panel.cancel())
	s.pointer("up", api.Vec2{X: 288, Y: 160})
	assert.Equal(t, []scene.Edit{fieldEdit(0, "Sight", 3.), fieldEdit(0, "Sight", 2.)}, s.r.previews)
	assert.Empty(t, s.r.edits)
	assert.False(t, s.m.panel.cancel())
}

func TestClickThroughAGizmo(t *testing.T) {
	v, at := foe(script(api.Field{Name: "Sight", Value: valueOf(2.)}))
	s := showGrips(t, v, at)
	s.pointer("down", api.Vec2{X: 256, Y: 160})
	assert.Nil(t, s.r.picked)
	s.pointer("up", api.Vec2{X: 257, Y: 160})
	require.NotNil(t, s.r.picked)
	assert.Equal(t, api.Vec2{X: 128, Y: 80}, s.r.pickedAt)
	other := square()
	other.Entity = "b"
	s.answer(other)
	assert.Equal(t, "b", s.r.selected)
	assert.Empty(t, s.r.edits)
	assert.Nil(t, s.m.panel.press)
}

func TestWhichGizmos(t *testing.T) {
	sight := script(api.Field{Name: "Sight", Value: valueOf(2.)})
	panel := protocol.ComponentState{Type: "Panel", Fields: []api.Field{{Name: "Size", Value: valueOf(api.Vec2{X: 32, Y: 32})}}}
	for name, test := range map[string]struct {
		components []protocol.ComponentState
		change     func(*session.View, *protocol.Placement)
		want       []string
	}{
		"a sprite":         {components: []protocol.ComponentState{{Type: "Sprite"}}, want: []string{"Scale", "Rotation"}},
		"a panel":          {components: []protocol.ComponentState{panel}, want: []string{"Size"}},
		"a panel and area": {components: []protocol.ComponentState{panel, {Type: "Area", Fields: panel.Fields}}, want: []string{"Size"}},
		"a script too":     {components: []protocol.ComponentState{sight, panel}, want: []string{"Sight", "Size"}},
		"a map":            {components: []protocol.ComponentState{{Type: "Tilemap"}}},
		"a camera":         {components: []protocol.ComponentState{{Type: "Camera"}}},
		"nothing to see":   {change: func(_ *session.View, at *protocol.Placement) { at.Areas = nil }},
		"in a stack": {
			components: []protocol.ComponentState{sight, {Type: "Sprite"}},
			change:     func(_ *session.View, at *protocol.Placement) { at.Placed = true }, want: []string{"Sight"},
		},
		"playing": {
			components: []protocol.ComponentState{sight, panel},
			change:     func(v *session.View, _ *protocol.Placement) { v.Playing = true }, want: []string{"Sight"},
		},
		"another picture": {
			components: []protocol.ComponentState{sight},
			change:     func(_ *session.View, at *protocol.Placement) { at.Entity = "b" },
		},
	} {
		t.Run(name, func(t *testing.T) {
			v, at := foe(test.components...)
			if test.change != nil {
				test.change(&v, at)
			}
			var got []string
			for _, g := range showGrips(t, v, at).m.gizmos(at) {
				got = append(got, g.field)
			}
			assert.Equal(t, test.want, got)
		})
	}
}

func TestTinyThingsHaveNoGrips(t *testing.T) {
	v, at := foe(protocol.ComponentState{Type: "Sprite"})
	s := showGrips(t, v, at)
	count := func(scale float64) int {
		s.m.panel.shown.scale = scale
		return len(s.m.panel.selectedGrips())
	}
	assert.Equal(t, 9, count(2))
	assert.Equal(t, 5, count(1), "no room in the middle of the sides")
	assert.Zero(t, count(0.4))
}

func TestHoverShowsTheValue(t *testing.T) {
	v, at := foe(script(api.Field{Name: "Sight", Value: valueOf(2.)}))
	s := showGrips(t, v, at)
	s.pointer("move", api.Vec2{X: 256, Y: 160})
	require.NotNil(t, s.m.panel.hovered)
	assert.Equal(t, "Sight", s.m.panel.hovered.field)
	s.pointer("leave", api.Vec2{})
	assert.Nil(t, s.m.panel.hovered)
	assert.Empty(t, s.r.previews)
}

// While the game plays, the entity can move away under the pointer.
func TestDragAGizmoOfWhatMoves(t *testing.T) {
	v, at := foe(script(api.Field{Name: "Sight", Value: valueOf(2.)}))
	v.Playing = true
	s := showGrips(t, v, at)
	s.pointer("down", api.Vec2{X: 256, Y: 160})
	moved := *at
	moved.Transform.Position.X++
	s.m.panel.take(protocol.Picture{Size: image.Pt(400, 200), Screen: image.Pt(200, 100), Scale: 2, Selected: &moved})
	s.pointer("move", api.Vec2{X: 256 + 32 + 32, Y: 160})
	assert.Equal(t, []scene.Edit{fieldEdit(0, "Sight", 3.)}, s.r.previews)
}

func TestLinesEndAtThePanel(t *testing.T) {
	panel := fluidui.Rect{X: 100, Y: 100, W: 200, H: 100} // and 20 around it
	type line = [][2]float64
	nan := math.NaN()
	for name, test := range map[string]struct {
		line line
		want []line
	}{
		"inside":          {line{{110, 110}, {200, 150}, {210, 160}}, []line{{{110, 110}, {200, 150}, {210, 160}}}},
		"far away":        {line{{200, 150}, {1e9, 150}}, []line{{{200, 150}, {320, 150}}}},
		"through":         {line{{-1e9, 150}, {1e9, 150}}, []line{{{80, 150}, {320, 150}}}},
		"outside":         {line{{0, 0}, {1000, 0}}, nil},
		"beside":          {line{{0, 150}, {0, 160}}, nil},
		"out and back in": {line{{200, 150}, {200, 1000}, {210, 1000}, {210, 150}}, []line{{{200, 150}, {200, 220}}, {{210, 220}, {210, 150}}}},
		"no number":       {line{{200, 150}, {nan, nan}}, nil},
	} {
		got := within(panel, test.line)
		require.Len(t, got, len(test.want), name)
		for i := range got {
			require.Len(t, got[i], len(test.want[i]), name)
			for j := range got[i] {
				assert.InDeltaSlice(t, test.want[i][j][:], got[i][j][:], 1e-6, name)
			}
		}
	}
}

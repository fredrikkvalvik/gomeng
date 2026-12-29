package ui

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	require.Positive(t, s.widget(sceneID).Bounds.W)
	s.m.panel.shown = placedPicture{bounds: fluidui.Rect{W: 200, H: 100}, scale: 0.5}
	return s
}

// mouse sends events to the panel. The coordinates are in the scene.
func (s *screen) mouse(phase string, x, y float64) {
	s.t.Helper()
	s.m.panel.pointer(fluidui.SurfacePointer{Phase: phase, X: x / 2, Y: y / 2})
	s.frame()
}

func (s *screen) answer(hit *protocol.Placement) {
	s.t.Helper()
	s.r.picked(hit)
	s.frame()
}

func TestClickSelects(t *testing.T) {
	s := newStage(t, nil)
	s.mouse("down", 100, 50)
	assert.Equal(t, api.Vec2{X: 100, Y: 50}, s.r.pickedAt)
	s.mouse("move", 102, 50) // a hand is never quite still
	s.mouse("up", 102, 50)
	s.answer(square())
	assert.Equal(t, "a", s.r.selected)
	assert.Empty(t, s.r.previews)
	assert.Empty(t, s.r.edits)

	s.mouse("down", 300, 50)
	s.answer(nil)
	assert.Empty(t, s.r.selected)
	s.mouse("up", 300, 50)
}

func TestDragMovesAsOneEdit(t *testing.T) {
	s := newStage(t, nil)
	s.mouse("down", 100, 50)
	s.mouse("move", 110, 50)
	assert.Empty(t, s.r.previews, "nobody knows yet what is there")
	s.answer(square())
	s.mouse("move", 130, 70)
	want := func(x, y float64) scene.Edit { return moveTo("a", api.Vec2{X: x, Y: y}) }
	assert.Equal(t, []scene.Edit{want(50, -110), want(70, -130)}, s.r.previews, "the parent is turned")
	assert.Empty(t, s.r.edits)
	s.mouse("up", 130, 70)
	assert.Equal(t, []scene.Edit{want(70, -130)}, s.r.edits)

	// The button can be up again before the game has answered.
	s.mouse("down", 100, 50)
	s.mouse("up", 120, 50)
	s.answer(square())
	assert.Equal(t, want(50, -120), s.r.edits[1])

	// Back where it was is no edit.
	s.mouse("down", 100, 50)
	s.answer(square())
	s.mouse("move", 130, 50)
	s.mouse("up", 100, 50)
	assert.Len(t, s.r.edits, 2)
}

func TestDraggingWhatSomethingElsePlaces(t *testing.T) {
	s := newStage(t, nil)
	placed := square()
	placed.Placed = true
	s.mouse("down", 100, 50)
	s.answer(placed)
	s.mouse("move", 130, 50)
	assert.Empty(t, s.r.previews, "it stays")
	s.mouse("up", 130, 50)
	assert.Len(t, s.r.edits, 1, "the session refuses it and says why")
}

func TestEscapeCancelsADrag(t *testing.T) {
	s := newStage(t, nil)
	s.mouse("down", 100, 50)
	s.answer(square())
	s.mouse("move", 130, 50)
	require.NoError(t, s.ui.Focus(sceneID))
	require.NoError(t, s.ui.KeyDownWithModifiers(fluidui.KeyEscape, fluidui.Modifiers{}))
	s.frame()
	assert.Equal(t, moveTo("a", api.Vec2{X: 50, Y: -100}), s.r.previews[len(s.r.previews)-1])
	s.mouse("move", 150, 50)
	s.mouse("up", 150, 50)
	assert.Len(t, s.r.previews, 2)
	assert.Empty(t, s.r.edits)
}

func TestWhilePlayingOnlySelectingWorks(t *testing.T) {
	s := newStage(t, square())
	s.m.playing.Set(true)
	s.mouse("down", 100, 50)
	s.answer(square())
	s.mouse("move", 130, 50)
	s.mouse("up", 130, 50)
	assert.Equal(t, "a", s.r.selected)
	s.arrow(fluidui.KeyRight, false)
	assert.Empty(t, s.r.previews)
	assert.Empty(t, s.r.edits)
}

func (s *screen) arrow(key fluidui.Key, shift bool) {
	s.t.Helper()
	require.NoError(s.t, s.ui.Focus(sceneID))
	require.NoError(s.t, s.ui.KeyDownWithModifiers(key, fluidui.Modifiers{Shift: shift}))
	s.frame()
}

func TestArrowKeysMove(t *testing.T) {
	s := newStage(t, square())
	s.arrow(fluidui.KeyRight, false)
	s.arrow(fluidui.KeyDown, true)
	assert.Equal(t, []scene.Edit{moveTo("a", api.Vec2{X: 50, Y: -101}), moveTo("a", api.Vec2{X: 60, Y: -100})}, s.r.edits)
	s.arrow(fluidui.KeyDelete, false)
	assert.Equal(t, scene.RemoveEntity{Entity: s.m.selected.Get()}, s.r.edits[2])
}

func TestAMarkerCanBeDragged(t *testing.T) {
	empty := square()
	empty.Areas = nil
	s := newStage(t, empty)
	s.mouse("down", 104, 50)
	assert.Nil(t, s.r.picked, "the game cannot see it")
	s.mouse("move", 124, 50)
	s.mouse("up", 124, 50)
	assert.Equal(t, []scene.Edit{moveTo("a", api.Vec2{X: 50, Y: -120})}, s.r.edits)

	s.mouse("down", 150, 50)
	assert.NotNil(t, s.r.picked)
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

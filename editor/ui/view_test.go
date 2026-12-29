package ui

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// lookAsked returns the look that the panel asks pictures of, on a display with two pixels
// for each point.
func (s *screen) lookAsked() scene.Look {
	s.t.Helper()
	s.m.density = 2
	s.frame()
	require.NotNil(s.t, s.r.look)
	return *s.r.look
}

// middleOf returns the middle of a widget in the window.
func (s *screen) middleOf(id string) (x, y float64) {
	s.t.Helper()
	b, ok := s.ui.Bounds(id)
	require.True(s.t, ok)
	return b.X + b.W/2, b.Y + b.H/2
}

func (s *screen) scroll(x, y, dx, dy float64, exact, command bool) {
	s.t.Helper()
	s.ui.HandleScroll(fluidui.ScrollInput{X: x, Y: y, DeltaX: dx, DeltaY: dy, Precise: exact, Modifiers: fluidui.Modifiers{Meta: command}})
	s.frame()
}

func TestZoomAroundThePointer(t *testing.T) {
	s := newStage(t, nil)
	fits := s.lookAsked()
	assert.Equal(t, api.Vec2{X: 200, Y: 100}, fits.Middle)
	bounds, _ := s.ui.Bounds(sceneID)
	x, y := bounds.X+30, bounds.Y+40
	under := func() api.Vec2 { return s.m.panel.shown.toScreen(30, 40) }

	was := under()
	for name, zoom := range map[string]func(){
		"pinch":        func() { require.True(t, s.ui.Pinch(x, y, 2)) },
		"wheel":        func() { s.scroll(x, y, 0, -100, false, false) },
		"with Command": func() { s.scroll(x, y, 0, -20, true, true) },
	} {
		before := s.lookAsked().Scale
		zoom()
		assert.Greater(t, s.lookAsked().Scale, before, name)
		assert.InDelta(t, was.X, under().X, 1/before, name)
		assert.InDelta(t, was.Y, under().Y, 1/before, name)
	}

	for range 100 {
		s.ui.Pinch(x, y, 2)
	}
	assert.InDelta(t, most, s.lookAsked().Scale, 0)
	for range 100 {
		s.ui.Pinch(x, y, 0.5)
	}
	assert.InDelta(t, least, s.lookAsked().Scale, 0)
	assert.Equal(t, "5%", s.percent())
	s.press(sceneID + "/percent")
	assert.Equal(t, fits, s.lookAsked())
}

func (s *screen) percent() string {
	s.t.Helper()
	s.m.panel.changed()
	return s.m.panel.controls.percent.Get()
}

// While a picture of a moment before is on screen, it is where things are now.
func TestAnOldPictureMovesAlong(t *testing.T) {
	view := flatView{whole: scene.Look{Middle: api.Vec2{X: 200, Y: 100}, Scale: 2}, space: image.Pt(800, 400), density: 2}
	old := &protocol.Picture{Size: view.space, Scale: 2, Corner: view.now().Corner(view.space)}
	assert.Equal(t, fluidui.Rect{W: 400, H: 200}, view.placed(view.now()).areaOf(old, 2))
	view.zoomBy(2, api.Vec2{})
	assert.Equal(t, fluidui.Rect{W: 800, H: 400}, view.placed(view.now()).areaOf(old, 2))
	view.moveBy(api.Vec2{X: 7, Y: -3})
	assert.Equal(t, fluidui.Rect{X: 7, Y: -3, W: 800, H: 400}, view.placed(view.now()).areaOf(old, 2))
}

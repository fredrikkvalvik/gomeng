package ui

import (
	"image"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// lookAsked returns the look that the panel asks pictures of, on a display with two pixels
// for each point.
func (s *screen) lookAsked() scene.Look {
	s.t.Helper()
	bounds := s.widget(sceneID).Bounds
	s.m.panel.ask(fluidui.Rect{W: bounds.W, H: bounds.H}, 2)
	s.m.panel.shown = s.m.panel.here().placed(s.m.panel.here().now())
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
	assert.False(t, s.widget(sceneID+"/hint").Hidden)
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
	assert.True(t, s.widget(sceneID+"/hint").Hidden, "the user knows how")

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

func TestMoveTheView(t *testing.T) {
	s := newStage(t, nil)
	before := s.lookAsked()
	x, y := s.middleOf(sceneID)
	s.scroll(x, y, 10, -5, true, false)
	after := s.lookAsked()
	assert.InDelta(t, before.Middle.X+10*2/before.Scale, after.Middle.X, 1e-9)
	assert.InDelta(t, before.Middle.Y-5*2/before.Scale, after.Middle.Y, 1e-9)
	assert.InDelta(t, before.Scale, after.Scale, 0)

	// With Space, a drag is for the view, and what is under it does not notice.
	require.NoError(t, s.ui.Focus(sceneID))
	drag := func() {
		s.ui.PointerMove(x, y)
		s.ui.PointerDown(x, y)
		s.ui.PointerMove(x+20, y+8)
		s.ui.PointerUp(x+20, y+8)
		s.frame()
	}
	s.ui.KeyDown(fluidui.KeySpace, false)
	drag()
	moved := s.lookAsked()
	assert.InDelta(t, after.Middle.X-20*2/after.Scale, moved.Middle.X, 1e-9)
	assert.InDelta(t, after.Middle.Y-8*2/after.Scale, moved.Middle.Y, 1e-9)
	assert.Nil(t, s.r.picked)
	s.ui.KeyUp(fluidui.KeySpace, false)
	drag()
	assert.Equal(t, moved, s.lookAsked())
	assert.NotNil(t, s.r.picked, "it is for the scene again")
}

func TestKeysAndButtonsOfTheView(t *testing.T) {
	s := newStage(t, square())
	s.m.selected.Set("a")
	fits := s.lookAsked()
	require.NoError(t, s.ui.Focus(sceneID))
	s.ui.TextInput("+")
	assert.InDelta(t, fits.Scale/(1-zoomStep), s.lookAsked().Scale, 1e-9)
	s.press(sceneID + "/out")
	assert.InDelta(t, fits.Scale, s.lookAsked().Scale, 1e-9)

	// The square is 20 by 20 at 100, 50.
	require.NoError(t, s.ui.Focus(treeID))
	s.ui.KeyDown(fluidui.KeyF, false)
	assert.NotEqual(t, treeID, s.ui.Focused(), "the list would take the letter for a name")
	s.ui.KeyUp(fluidui.KeyF, false)
	assert.Equal(t, treeID, s.ui.Focused())
	at := s.lookAsked()
	assert.InDelta(t, 100, at.Middle.X, 1e-9)
	assert.InDelta(t, 50, at.Middle.Y, 1e-9)
	bounds := s.widget(sceneID).Bounds
	assert.InDelta(t, 0.85*2*min(bounds.W, bounds.H)/20, at.Scale, 0.1)

	require.NoError(t, s.ui.Focus(sceneID))
	s.ui.KeyDown(fluidui.KeyF, true)
	require.NotNil(t, s.r.measured)
	s.r.measured(scene.Extent{Screen: scene.Rect{Min: api.Vec2{X: -1000}, Max: api.Vec2{X: 1000, Y: 100}}})
	s.frame()
	assert.Equal(t, api.Vec2{Y: 50}, s.lookAsked().Middle)

	s.m.panel.controls.back()
	assert.Equal(t, fits, s.lookAsked())
	assert.Empty(t, s.r.edits, "looking changes nothing")
}

func TestEverySceneHasItsView(t *testing.T) {
	s := newStage(t, nil)
	fits := s.lookAsked()
	x, y := s.middleOf(sceneID)
	s.ui.Pinch(x, y, 2)
	near := s.lookAsked()
	open := func(file string) {
		s.show(session.View{Phase: session.Running, SceneFile: file})
	}
	open("menu.toml")
	assert.Equal(t, fits, s.lookAsked())
	open("main.toml")
	assert.Equal(t, near, s.lookAsked())
	s.show(session.View{Phase: session.Building, SceneFile: "main.toml"})
	open("main.toml")
	assert.Equal(t, near, s.lookAsked(), "the game has started over")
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

func TestTheHintGoesAwayByItself(t *testing.T) {
	var kept []int
	h, now := newViewHint(), time.Now()
	h.load(1, func(times int) { kept = append(kept, times) })
	h.seen(now)
	h.seen(now.Add(hintTime / 2))
	assert.True(t, h.on.Get())
	h.seen(now.Add(hintTime + 1))
	assert.False(t, h.on.Get())
	assert.Equal(t, []int{2}, kept)
	h.load(2, h.keep)
	assert.False(t, h.on.Get(), "twice is enough")

	h = newViewHint()
	h.load(0, func(times int) { kept = append(kept, times) })
	h.seen(now)
	h.learned()
	assert.False(t, h.on.Get())
	assert.Equal(t, []int{2, 1, hintTimes}, kept, "who has done it needs no second time")
}

package ui

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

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

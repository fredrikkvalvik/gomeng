package ui

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func animation(fields ...api.Field) api.Value {
	return api.Value{Kind: api.KindStruct, Fields: fields}
}

func called(name string) api.Field { return api.Field{Name: "Name", Value: text(name)} }

// sheetsView has a sheet with two animations, and one without any. A Sprite shows
// the first.
func sheetsView(t *testing.T) session.View {
	t.Helper()
	sprite, err := value.Fields(&scene.Sprite{Sheet: "hero", Animation: "walk"})
	require.NoError(t, err)
	v := view(5)
	v.SceneFile = "main.toml"
	v.Selected = &protocol.EntityState{ID: "a", Transform: scene.NewTransform(), Components: []protocol.ComponentState{{Type: "Sprite", Fields: sprite}}}
	v.Tables = []session.Table{{
		Name: api.SheetTable,
		Fields: []api.FieldShape{
			{Name: "Image", Shape: api.Shape{Kind: api.KindString}},
			{Name: "FrameSize", Shape: api.Shape{Kind: api.KindList, Vec2: true}},
			{Name: "Animations", Shape: api.Shape{Kind: api.KindList, Item: &api.Shape{Kind: api.KindStruct}}},
		},
		Entries: []api.DataEntry{
			{Key: "hero", Fields: []api.Field{
				{Name: "Image", Value: text("hero.png")},
				{Name: "FrameSize", Value: list(float(10), float(10))},
				{Name: "Animations", Value: list(
					animation(called("stand"), whole("Frames", 1)),
					animation(called("walk"), whole("First", 4), whole("Frames", 4), api.Field{Name: "Rate", Value: float(8)}),
				)},
			}},
			{Key: "foe", Fields: []api.Field{{Name: "Animations", Value: list(animation(called("walk")))}}},
			{Key: "box"},
		},
	}}
	return v
}

// newSheetScreen has the sheet of the hero open, with a picture of 4 by 2 frames
// that is drawn twice as large.
func newSheetScreen(t *testing.T) *screen {
	t.Helper()
	s := newScreen(t)
	s.show(sheetsView(t))
	s.m.openTable(api.SheetTable)
	s.m.entry.Set("hero")
	s.frame()
	s.m.sheets.size, s.m.sheets.scale = image.Pt(40, 20), 2
	s.m.sheets.where = fluidui.Rect{X: 12, Y: 12, W: 80, H: 40}
	return s
}

func setAnimations(all ...api.Value) data.Edit {
	return data.SetField{Table: api.SheetTable, Key: "hero", Field: "Animations", Value: list(all...)}
}

func (s *screen) dragFrames(points ...[2]float64) {
	s.m.sheets.pointer(fluidui.SurfacePointer{Phase: "down", X: points[0][0], Y: points[0][1]})
	for _, p := range points[1:] {
		s.m.sheets.pointer(fluidui.SurfacePointer{Phase: "move", X: p[0], Y: p[1]})
	}
	end := points[len(points)-1]
	s.m.sheets.pointer(fluidui.SurfacePointer{Phase: "up", X: end[0], Y: end[1]})
}

func TestAnAnimationPlaysInTheEditor(t *testing.T) {
	s := newSheetScreen(t).m.sheets
	a := api.Animation{Frames: 3, Rate: 10, Once: true}
	var frames []int
	for range 14 {
		s.play(a, 0.1)
		frames = append(frames, s.playing.Frame)
	}
	assert.Equal(t, []int{1, 2, 2}, frames[:3])
	assert.Contains(t, frames[3:], 0, "it begins again after a while")
}

func TestProblemsOfAnimations(t *testing.T) {
	v := sheetsView(t)
	v.Tables[0].Problems = []data.Problem{
		{Table: api.SheetTable, Key: "hero", Path: []string{"Animations", "item 2", "Rate"}},
		{Table: api.SheetTable, Key: "foe", Path: []string{"Animations", "item 1", "First"}},
	}
	s := newScreen(t)
	s.show(v)
	s.m.openTable(api.SheetTable)
	s.m.entry.Set("hero")
	s.frame()
	assert.True(t, s.m.sheets.hasProblem("2", "Rate"))
	assert.False(t, s.m.sheets.hasProblem("1", "First"))
}

func TestLookingAtASheet(t *testing.T) {
	s := newSheetScreen(t)
	sheets := s.m.sheets
	surface := fluidui.Rect{W: 400, H: 200}
	look := func() scene.Look {
		here := sheets.here()
		here.fit(sheets.size, surface, 2, sheetMargin, playingSide)
		return here.now()
	}
	fits := look()
	assert.InDelta(t, 12, fits.Scale, 0, "whole pixels: 244 points for 40 pixels, on two pixels a point")
	x, _ := sheets.here().placed(fits).fromScreen(api.Vec2{X: 40})
	assert.LessOrEqual(t, x, 400.-playingSide-2*sheetMargin, "the animation plays next to it")

	require.NoError(t, s.ui.Focus(sheetID))
	s.ui.TextInput("+")
	assert.InDelta(t, fits.Scale/(1-zoomStep), look().Scale, 1e-9)
	s.m.sheets.entry.Set("2")
	s.ui.KeyDown(fluidui.KeyF, false)
	assert.Equal(t, api.Vec2{X: 20, Y: 15}, look().Middle, "the second row has the frames 4 to 7")
	s.m.entry.Set("foe")
	assert.Nil(t, sheets.here().look)
	s.m.entry.Set("hero")
	assert.NotNil(t, sheets.here().look)
	s.m.act("center")
	assert.Equal(t, fits, look())

	s.ui.KeyDown(fluidui.KeySpace, false)
	s.dragFrames([2]float64{15, 15}, [2]float64{25, 15})
	s.ui.KeyUp(fluidui.KeySpace, false)
	assert.Empty(t, s.r.data)
	assert.InDelta(t, fits.Middle.X-10*2/fits.Scale, look().Middle.X, 1e-9)
}

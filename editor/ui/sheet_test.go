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

func TestTheSheetEditorIsForSheets(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	assert.False(t, s.shown("sheet-pane"))
	s = newSheetScreen(t)
	assert.True(t, s.shown("sheet-pane"))
	rows := s.m.sheets.grid.Visible()
	require.Len(t, rows, 2)
	assert.Equal(t, []string{"2", "walk", "4", "4", "8", "", ""}, rows[1].Cells)
	s.press("table-back")
	assert.False(t, s.shown("sheet-pane"))
}

func TestDraggingOverFrames(t *testing.T) {
	s := newSheetScreen(t)
	stand := animation(called("stand"), whole("Frames", 1))
	rate := api.Field{Name: "Rate", Value: float(8)}
	s.m.sheets.entry.Set("2")
	s.dragFrames([2]float64{75, 40}, [2]float64{200, 40}, [2]float64{35, 40}) // backwards, and over the edge
	s.dragFrames([2]float64{15, 15})
	assert.Equal(t, []data.Edit{
		setAnimations(stand, animation(called("walk"), rate, whole("First", 5), whole("Frames", 3))),
		setAnimations(stand, animation(called("walk"), rate, whole("First", 0), whole("Frames", 1))),
	}, s.r.data, "one edit for each drag")

	s.dragFrames([2]float64{300, 15})
	s.m.entry.Set("box")
	s.dragFrames([2]float64{15, 15})
	assert.Len(t, s.r.data, 2)

	s.m.entry.Set("hero")
	s.m.sheets.pointer(fluidui.SurfacePointer{Phase: "down", X: 15, Y: 15})
	s.m.sheets.pointer(fluidui.SurfacePointer{Phase: "cancel"})
	s.m.sheets.pointer(fluidui.SurfacePointer{Phase: "up", X: 15, Y: 15})
	assert.Len(t, s.r.data, 2)
}

func TestEditingAnimations(t *testing.T) {
	s := newSheetScreen(t)
	stand := animation(called("stand"), whole("Frames", 1))
	walk := animation(called("walk"), whole("First", 4), whole("Frames", 4), api.Field{Name: "Rate", Value: float(8)})
	require.NoError(t, s.m.sheets.grid.EditCell("1", "Name"))
	s.frame()
	assert.True(t, s.m.typingInCell())
	s.typeOver(animationsID+"::cell-editor", "idle")
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	assert.Error(t, s.m.sheets.grid.EditCell("1", keyColumn), "that is only its place")

	s.press("animations-add")
	s.m.sheets.entry.Set("1")
	s.frame()
	s.press("animations-duplicate")
	s.m.sheets.entry.Set("1")
	s.frame()
	s.press("animations-down")
	assert.Equal(t, "2", s.m.sheets.entry.Get())
	require.NoError(t, s.ui.Focus(s.m.sheets.rowsID()))
	s.ui.KeyDown(fluidui.KeyBackspace, false)
	assert.Equal(t, []data.Edit{
		setAnimations(animation(whole("Frames", 1), called("idle")), walk),
		setAnimations(stand, walk, animation(called("new"), whole("Frames", 1))),
		setAnimations(stand, stand, walk),
		setAnimations(walk, stand),
		setAnimations(stand),
	}, s.r.data)
}

func TestDeletingTheLastAnimation(t *testing.T) {
	s := newSheetScreen(t)
	s.m.entry.Set("foe")
	s.frame()
	s.press("animations-delete")
	assert.Equal(t, []data.Edit{data.SetField{Table: api.SheetTable, Key: "foe", Field: "Animations"}}, s.r.data)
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

func TestTheMenusOfASprite(t *testing.T) {
	s := newScreen(t)
	s.show(sheetsView(t))
	optionsOf := func(label string) (values []string) {
		for _, r := range s.m.rows.Get() {
			if r.label == label {
				for _, o := range r.options {
					values = append(values, o.Value)
				}
			}
		}
		return values
	}
	assert.Equal(t, []string{noChoice, "hero", "foe", "box"}, optionsOf("Sheet"))
	assert.Equal(t, []string{noChoice, "stand", "walk"}, optionsOf("Animation"))

	choose := func(label, choice string) {
		for _, r := range s.m.rows.Get() {
			if r.label == label {
				s.m.field(r.key).commitChoice(choice)
			}
		}
	}
	set := func(field, to string) scene.SetField {
		return scene.SetField{Entity: "a", Field: field, Value: text(to)}
	}
	choose("Sheet", "foe")
	choose("Sheet", "box")
	choose("Animation", "stand")
	assert.Equal(t, []scene.Edit{
		set("Sheet", "foe"), // it has a walk too
		scene.SetFields{Fields: []scene.SetField{set("Sheet", "box"), set("Animation", "")}},
		set("Animation", "stand"),
	}, s.r.edits)
}

func TestEscapeEndsADragOverFrames(t *testing.T) {
	s := newSheetScreen(t)
	s.m.sheets.pointer(fluidui.SurfacePointer{Phase: "down", X: 15, Y: 15})
	s.m.sheets.pointer(fluidui.SurfacePointer{Phase: "move", X: 35, Y: 40})
	assert.True(t, s.m.sheets.key(fluidui.KeyEscape, fluidui.Modifiers{}))
	s.m.sheets.pointer(fluidui.SurfacePointer{Phase: "up", X: 35, Y: 40})
	assert.Empty(t, s.r.data)
	assert.False(t, s.m.sheets.key(fluidui.KeyEscape, fluidui.Modifiers{}), "there is nothing to end")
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
	s.m.perform(viewActions[3])
	assert.Equal(t, fits, look())

	s.ui.KeyDown(fluidui.KeySpace, false)
	s.dragFrames([2]float64{15, 15}, [2]float64{25, 15})
	s.ui.KeyUp(fluidui.KeySpace, false)
	assert.Empty(t, s.r.data)
	assert.InDelta(t, fits.Middle.X-10*2/fits.Scale, look().Middle.X, 1e-9)
}

package ui

import (
	"image"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// newPreviewStage shows a tower in its preview, with two points for a pixel of the game
// and its middle at 200, 100. A unit is 16 pixels. The archer has a range of 2.5, and
// the wall starts with one of 3.
func newPreviewStage(t *testing.T, entry string) *screen {
	t.Helper()
	s := newScreen(t)
	s.show(rangedView())
	s.m.table.Set("towers")
	s.m.entry.Set(entry)
	s.frame()
	s.takePreview(entry)
	return s
}

func rangedView() session.View {
	v := towersView()
	v.Phase = session.Running
	t := &v.Tables[1]
	t.Preview = true
	t.Fields = append([]api.FieldShape{}, t.Fields...)
	t.Fields[2].Gizmo = api.GizmoRadius
	return v
}

func (s *screen) takePreview(entry string) {
	s.t.Helper()
	p := s.m.shownEntry
	p.takeEntry(protocol.EntryPicture{Table: "towers", Key: entry, Picture: protocol.Picture{
		Size: image.Pt(400, 200), Screen: image.Pt(200, 100), Corner: api.Vec2{X: 20, Y: 30}, Scale: 2, Pixels: make([]byte, 4*400*200),
		Selected: &protocol.Placement{Entity: "x", Transform: scene.NewTransform(), Parent: scene.Matrix{A: 16, D: 16, X: 120, Y: 80}, Look: scene.Matrix{A: 1, D: 1, X: 120, Y: 80}},
	}})
	p.size = fluidui.Rect{W: 400, H: 200}
	p.space = image.Pt(400, 200)
	p.shown = placedPicture{bounds: p.size, scale: 2, pan: api.Vec2{X: 20, Y: 30}}
}

func (s *screen) inPreview(phase string, x, y float64) {
	s.t.Helper()
	s.m.shownEntry.pointer(fluidui.SurfacePointer{Phase: phase, X: x, Y: y})
}

func square2(reach float64) scene.Rect {
	return scene.Rect{Min: api.Vec2{X: -reach, Y: -reach}, Max: api.Vec2{X: reach, Y: reach}}
}

func TestDragTheRangeOfAnEntry(t *testing.T) {
	s := newPreviewStage(t, "archer")
	s.inPreview("move", 280, 100)
	require.NotNil(t, s.m.shownEntry.hovered)
	s.inPreview("down", 280, 100)
	s.inPreview("move", 312, 100)
	assert.Empty(t, s.r.data, "the game gets it at the end")
	assert.Equal(t, 3.5, s.m.shownEntry.held.now.Float)
	s.inPreview("up", 312, 100)
	assert.Equal(t, []data.Edit{setTower("archer", "Range", float(3.5))}, s.r.data)
}

func TestDragAStartingValue(t *testing.T) {
	s := newPreviewStage(t, "wall")
	s.inPreview("down", 200+96, 100)
	s.inPreview("move", 200+64, 100)
	s.inPreview("up", 200+64, 100)
	assert.Equal(t, []data.Edit{setTower("wall", "Range", float(2))}, s.r.data)
}

func TestCancelInThePreview(t *testing.T) {
	s := newPreviewStage(t, "archer")
	p := s.m.shownEntry
	s.inPreview("down", 280, 100)
	s.inPreview("move", 312, 100)
	assert.True(t, p.key(fluidui.KeyEscape, fluidui.Modifiers{}))
	s.inPreview("up", 312, 100)
	assert.Empty(t, s.r.data)
	assert.False(t, p.key(fluidui.KeyEscape, fluidui.Modifiers{}))

	// Something else changes the value.
	s.inPreview("down", 280, 100)
	v := rangedView()
	v.Tables[1].Entries[0].Fields = []api.Field{{Name: "Range", Value: float(4)}}
	s.show(v)
	s.inPreview("move", 312, 100)
	s.inPreview("up", 312, 100)
	assert.Empty(t, s.r.data)
}

func TestClickStartsThePreviewOver(t *testing.T) {
	s := newPreviewStage(t, "archer")
	s.m.shownEntry.follow()
	for name, x := range map[string]float64{"beside a grip": 200, "on a grip": 280} {
		before := len(s.r.entries)
		s.inPreview("down", x, 100)
		assert.Len(t, s.r.entries, before, name)
		s.inPreview("up", x, 100)
		require.Len(t, s.r.entries, before+1, name)
		assert.Equal(t, s.r.entries[before-1], s.r.entries[before], name)
	}
	assert.Empty(t, s.r.data)
}

func TestReadOnlyEntriesOnlyShowGizmos(t *testing.T) {
	s := newPreviewStage(t, "archer")
	v := rangedView()
	v.Tables[1].ReadOnly = "towers.toml cannot be read"
	s.show(v)
	s.takePreview("archer")
	s.inPreview("move", 280, 100)
	assert.NotNil(t, s.m.shownEntry.hovered)
	s.inPreview("down", 280, 100)
	assert.Nil(t, s.m.shownEntry.held)
}

func TestHowMuchThePreviewShows(t *testing.T) {
	s := newPreviewStage(t, "archer")
	p := s.m.shownEntry
	assert.Zero(t, p.around(), "only the thing")
	p.toggle()
	assert.Equal(t, square2(2.5), p.around())
	assert.True(t, p.changed())
	p.follow()
	assert.Equal(t, square2(2.5), s.r.entries[len(s.r.entries)-1].around)
	assert.False(t, p.around() != p.askedAround)

	// It stays the same during a drag.
	s.inPreview("down", 280, 100)
	s.inPreview("move", 500, 100)
	assert.Equal(t, square2(2.5), p.around())
	s.inPreview("up", 500, 100)
	p.changed()
	assert.Zero(t, p.around(), "the drag ended outside")

	// The button is in the preview, so on the way to it the pointer leaves.
	at, ok := s.ui.Bounds(wideID)
	require.True(t, ok)
	s.ui.PointerMove(at.X+at.W/2, at.Y+at.H/2)
	require.Equal(t, wideID, s.ui.Hovered())
	p.toggle()
	p.changed()
	assert.Equal(t, square2(2.5), p.around())
	p.toggle()
	p.changed()
	assert.Zero(t, p.around())
	p.toggle()
	s.ui.PointerMove(1, 1)
	p.changed()
	assert.Zero(t, p.around())

	// The user goes from the field to the preview, which takes the focus.
	field := s.m.field("data/towers/archer/Range/" + strconv.Itoa(int(floatRow)))
	require.NotNil(t, field)
	s.m.enterField(field, 0)
	assert.Equal(t, square2(2.5), p.around())
	s.inPreview("move", 200, 100)
	s.m.leaveField()
	assert.Equal(t, square2(2.5), p.around())
	s.inPreview("leave", 0, 0)
	p.changed()
	assert.Zero(t, p.around())
}

func TestStartingValuesDoNotWidenThePreview(t *testing.T) {
	s := newPreviewStage(t, "wall")
	p := s.m.shownEntry
	p.toggle()
	assert.Zero(t, p.around())
	s.m.enterField(s.m.field("data/towers/wall/Range/"+strconv.Itoa(int(floatRow))), 0)
	assert.Equal(t, square2(3), p.around())
}

func TestDragAValueInABlock(t *testing.T) {
	reach := func(r float64) api.Field { return api.Field{Name: "Reach", Value: float(r)} }
	types := blockTypes
	types.Structs = append([]api.StructShape{}, types.Structs...)
	types.Structs[0].Fields = append([]api.FieldShape{{Name: "Reach", Gizmo: api.GizmoRadius, Shape: api.Shape{Kind: api.KindFloat}}}, types.Structs[0].Fields...)
	v := blockView(api.Value{}, blockWith("draw", reach(1)), blockWith("draw", reach(2)))
	v.Phase = session.Running
	v.Tables[0].Types, v.Tables[0].Preview = &types, true
	s := newScreen(t)
	s.show(v)
	s.m.openTable("cards")
	s.m.entry.Set("feast")
	s.frame()

	all := s.m.entryGizmos(s.m.opened.Get(), "feast")
	require.Len(t, all, 2)
	assert.NotEqual(t, all[0].id, all[1].id)
	assert.NotNil(t, s.m.field(all[1].id+"/"+strconv.Itoa(int(floatRow))), "the form knows it by the same name")
	all[1].change(float(3))
	assert.Equal(t, []data.Edit{effectsAre(blockWith("draw", reach(1)), blockWith("draw", reach(3)))}, s.r.data)
}

// A file can have 2 where a field has decimals.
func TestDragAWholeNumber(t *testing.T) {
	s := newPreviewStage(t, "archer")
	v := rangedView()
	v.Tables[1].Entries[0].Fields[2].Value = number(2)
	s.show(v)
	s.takePreview("archer")
	s.inPreview("down", 264, 100)
	s.inPreview("move", 296, 100)
	s.inPreview("up", 296, 100)
	assert.Equal(t, []data.Edit{setTower("archer", "Range", float(3))}, s.r.data)
	assert.Equal(t, api.Vec2{X: 2, Y: 1}, vectorOf(inFloats(list(number(2), number(1)))))
}

//go:build dev

package engine

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/scripts"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// board is the surface of an entry whose function uses Show.
type board struct {
	t *testing.T
	g *game
	v *viewer
	p *previewer
}

func openBoard(t *testing.T) *board {
	t.Helper()
	g, v := previewed(t, "testdata/world")
	v.ask("boards", "one")
	v.wants.Surface = true
	waitForPreview(t, g)
	return &board{t, g, v, g.previews.of(0)}
}

func (b *board) edit(field api.FieldName, to any) data.Edit {
	b.t.Helper()
	v, err := value.Of(to)
	require.NoError(b.t, err)
	return data.SetField{Table: "boards", Key: "one", Field: field, Value: v}
}

// store changes the entry, as an edit in the editor does.
func (b *board) store(field api.FieldName, to any) {
	b.t.Helper()
	require.NoError(b.t, b.g.EditData(b.edit(field, to)))
	b.change(func(w *editorlink.Preview) { w.Data++ })
}

func (b *board) change(how func(*editorlink.Preview)) {
	next := *b.v.wants // it is another one for every message
	how(&next)
	b.v.wants = &next
	b.g.previews.update(b.g)
}

func (b *board) tiles() (all []*scene.Entity) {
	for _, e := range b.p.game.current.scene.Entities() {
		if e.Name == "Tile" {
			all = append(all, e)
		}
	}
	return all
}

// A preview that asks for it has black behind it, and another one what every preview has.
func TestADarkPreview(t *testing.T) {
	skipIfShort(t)
	b := openBoard(t)
	corner := func() [4]byte {
		t.Helper()
		b.p.moved = true
		require.True(t, window.Do(func() { b.g.previews.draw(b.g) }))
		require.NotEmpty(t, b.p.pixels)
		return [4]byte(b.p.pixels)
	}
	assert.Zero(t, corner(), "the editor has its own color there")
	b.store("Night", true)
	assert.Equal(t, [4]byte{0, 0, 0, 255}, corner())

	b.store("Around", api.Vec3{X: 1, Y: 1, Z: 1})
	b.store("Tiles", []scripts.BoardTile{{Name: "a", Crate: true}})
	require.NotNil(t, b.p.first.World)
	assert.Less(t, corner()[2], byte(3), "in 3D too")
	b.store("Night", false)
	assert.Greater(t, corner()[2], byte(100), "the sky")
}

func TestShowKeepsWhatIsThere(t *testing.T) {
	skipIfShort(t)
	b := openBoard(t)
	two := []scripts.BoardTile{{Name: "a", Place: api.Vec2{X: 10}, Says: "first"}, {Name: "b", Place: api.Vec2{X: 50}}}
	b.store("Tiles", two)
	require.Len(t, b.tiles(), 2)
	a, other := b.tiles()[0], b.tiles()[1]
	first := b.p.first
	for range 30 {
		b.g.previews.update(b.g)
	}
	age := field(t, b.p.game, a, "Age").Float
	heard := field(t, b.p.game, a, "Heard").Int
	assert.Equal(t, "first", field(t, b.p.game, a, "Text").String)

	b.change(func(w *editorlink.Preview) {
		w.Try = b.edit("Tiles", []scripts.BoardTile{{Name: "a", Place: api.Vec2{X: 12}, Says: "second"}, two[1]})
	})
	require.Equal(t, []*scene.Entity{a, other}, b.tiles(), "they are the same ones during a drag")
	assert.Equal(t, 12., a.Transform.Position.X)
	assert.Equal(t, "second", field(t, b.p.game, a, "Text").String)
	assert.Equal(t, heard+1, field(t, b.p.game, a, "Heard").Int)
	assert.Greater(t, field(t, b.p.game, a, "Age").Float, age, "nothing has started over")

	b.change(func(w *editorlink.Preview) { w.Selected = []api.MarkName{"gone", "a"} })
	assert.Equal(t, "second selected", field(t, b.p.game, a, "Text").String)
	b.change(func(w *editorlink.Preview) { w.Selected = nil })
	assert.Equal(t, "second", field(t, b.p.game, a, "Text").String)

	b.change(func(w *editorlink.Preview) { w.Try = nil })
	assert.Equal(t, 10., a.Transform.Position.X, "it is taken back")
	b.store("Tiles", two[:1])
	assert.Equal(t, []*scene.Entity{a}, b.tiles(), "what is not shown goes away")
	assert.Equal(t, first, b.p.first, "the view stays")
	b.change(func(w *editorlink.Preview) {
		w.Handles = []api.PreviewHandle{{Name: "Handle", Place: api.Vec3{X: 7}}}
	})
	assert.Len(t, b.p.script.Handles, 1)

	two[0].Crate = true
	b.store("Tiles", two[:1])
	assert.Empty(t, b.tiles(), "another template is another entity")
	assert.NotNil(t, named(b.p.game, "Crate"))
	assert.Empty(t, b.v.problems)
}

func TestShowBringsBackWhatIsGone(t *testing.T) {
	skipIfShort(t)
	b := openBoard(t)
	b.store("Tiles", []scripts.BoardTile{{Name: "a"}})
	was := b.tiles()
	require.Len(t, was, 1)
	b.change(func(w *editorlink.Preview) {
		w.Try = b.edit("Tiles", []scripts.BoardTile{{Name: "a", Leave: true}})
	})
	assert.Empty(t, b.tiles())
	b.change(func(w *editorlink.Preview) { w.Try = nil })
	require.Len(t, b.tiles(), 1)
	assert.NotSame(t, was[0], b.tiles()[0])
	assert.Empty(t, b.v.problems)
}

func TestAnEmptySurface(t *testing.T) {
	skipIfShort(t)
	b := openBoard(t)
	running := b.p.game
	for range 2 * previewRest {
		b.g.previews.update(b.g)
	}
	assert.Empty(t, b.v.problems)
	assert.Same(t, running, b.p.game, "it does not start over")
	screen := scene.Rect{Max: api.Vec2{X: 320, Y: 180}}
	assert.Equal(t, screen, b.p.first.Screen, "it shows the game's screen")
	b.store("Tiles", []scripts.BoardTile{{Name: "a", Place: api.Vec2{X: 10}}})
	assert.Equal(t, screen, b.p.first.Screen, "the first thing does not move the view")
	b.store("Tiles", []scripts.BoardTile{{Name: "a", Crate: true}})
	assert.NotNil(t, b.p.first.World)
}

func TestAround(t *testing.T) {
	skipIfShort(t)
	b := openBoard(t)
	b.v.wants.Surface = false
	b.store("Around", api.Vec3{X: 10, Y: 20})
	running := b.p.game
	for range 2 * previewRest {
		b.g.previews.update(b.g)
	}
	assert.Empty(t, b.v.problems, "something may still come")
	assert.Same(t, running, b.p.game)
	wide := scene.Rect{Min: api.Vec2{X: -80, Y: -160}, Max: api.Vec2{X: 80, Y: 160}}
	assert.Equal(t, scene.Extent{Screen: wide}, b.p.first, "with 16 pixels for a unit")
	b.store("Tiles", []scripts.BoardTile{{Name: "a"}})
	assert.Equal(t, wide, b.p.first.Screen, "the first thing does not move the view")
	for _, size := range []api.Vec3{{X: 60, Y: 60, Z: 60}, {X: 20, Y: 40, Z: 60}} {
		b.store("Around", size)
		require.NotNil(t, b.p.first.World)
		_, eye := b.p.first.LookAll(b.p.game.screen(), image.Pt(320, 180), false)
		assert.InDelta(t, scene.Eye{}.SeeingBall(api.Vec3{}, 30).Distance, eye.Distance, 1e-6, "it goes 30 to each side, and needs no more room")
	}
}

func TestMistakesWithShow(t *testing.T) {
	skipIfShort(t)
	b := openBoard(t)
	b.store("Tiles", []scripts.BoardTile{{Name: "a"}, {Name: "a"}})
	require.Len(t, b.v.problems, 1)
	assert.Contains(t, b.v.problems[0], `two things are shown as "a"`)
	b.store("Tiles", []scripts.BoardTile{{Name: "a"}})
	require.Len(t, b.v.problems, 1)
	require.Len(t, b.tiles(), 1, "it goes on when the mistake is gone")

	b.store("Wrong", "spawn")
	require.Len(t, b.v.problems, 2)
	assert.Contains(t, b.v.problems[1], "cannot use Spawn")
	b.store("Wrong", "")
	b.change(func(w *editorlink.Preview) {
		w.Handles = []api.PreviewHandle{{Name: "Handle", Place: api.Vec3{X: 99}}}
	})
	require.Len(t, b.v.problems, 3)
	assert.Contains(t, b.v.problems[2], "Show is for the function of the preview")
	b.change(func(w *editorlink.Preview) { w.Handles = nil })

	b.store("Wrong", "loop")
	require.Len(t, b.v.problems, 4)
	assert.Regexp(t, "budget|not done after 2s", b.v.problems[3])
	b.store("Wrong", "")
	assert.Len(t, b.tiles(), 1)
	assert.Len(t, b.v.problems, 4)
}

// What is drawn on the surface of a preview goes over what stands there.
func TestTheSurfaceOfAPreview(t *testing.T) {
	skipIfShort(t)
	b := openBoard(t)
	b.store("Tiles", []scripts.BoardTile{{Name: "a", Crate: true}})
	eye := &scene.Eye{Distance: 20, Tilt: 89.999}
	b.change(func(w *editorlink.Preview) {
		w.Look, w.Eye = &scene.Look{Middle: api.Vec2{X: 160, Y: 90}, Scale: 1}, eye
	})
	places := b.g.PreviewSurface(0, []api.Vec2{{X: 160, Y: 90}, {X: 160, Y: 170}}, false)
	require.Len(t, places, 2)
	assert.Greater(t, places[0].Y, 0.1, "it is on the crate")
	assert.InDelta(t, 0, places[1].Y, 1e-3, "beside it is the ground")
	assert.Greater(t, places[1].Z, 1.0)

	middle := []api.Vec2{{X: 160, Y: 90}}
	assert.Equal(t, places[:1], b.g.PreviewSurface(0, middle, true), "nothing is selected")
	b.change(func(w *editorlink.Preview) { w.Selected = []api.MarkName{"a"} })
	assert.InDelta(t, 0, b.g.PreviewSurface(0, middle, true)[0].Y, 1e-3, "the user drags the crate, so it is not in the way")
	assert.Equal(t, places[:1], b.g.PreviewSurface(0, middle, false), "but one can paint on it")
	assert.Empty(t, b.g.PreviewSurface(7, []api.Vec2{{}}, false), "there is no such preview")
}

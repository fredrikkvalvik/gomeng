package engine

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func isometric() *scene.Projection {
	return &scene.Projection{Right: api.Vec2{X: 1, Y: 0.5}, Down: api.Vec2{X: -1, Y: 0.5}}
}

// field8 is a map of square cells, so that its diamonds are 16 by 8.
func field8(sheet api.SheetRef, rows ...[]int) *scene.Tilemap {
	m := tilemap(sheet, rows...)
	m.CellSize = api.Vec2{X: 8, Y: 8}
	return m
}

// newField returns a game with an isometric map, a figure on it with a bar over its
// head, a second map with a chest on it, and a folder.
func newField(t *testing.T) *hand {
	return newMapper(t,
		placed(part(t, "ground", "", isometric(), &scene.DepthSort{}, field8(api.RefTo[api.SheetRef]("ground"), []int{1, 1, 1}, []int{1, 2, 0})), 100, 20),
		placed(part(t, "hero", "ground"), 12, 4),
		placed(part(t, "bar", "hero", panel(4, 2)), 0, -10),
		part(t, "trees", "ground", field8(api.RefTo[api.SheetRef]("tall"), []int{0, 1, 0}, []int{1, 0, 1})),
		placed(part(t, "chest", "trees"), 20, 4),
		placed(part(t, "folder", "ground"), 8, 0),
		placed(part(t, "inside", "folder"), 8, 0))
}

func (h *hand) shownAt(id api.EntityID) api.Vec2 {
	return h.g.Look(h.g.Entity(id)).Apply(api.Vec2{})
}

func TestProjectionPlacesChildren(t *testing.T) {
	h := newField(t)
	assert.Equal(t, api.Vec2{X: 100, Y: 20}, h.shownAt("ground"))
	assert.Equal(t, api.Vec2{X: 108, Y: 28}, h.shownAt("hero"), "12 right and 4 down on the grid")
	assert.Equal(t, api.Vec2{X: 108, Y: 18}, h.shownAt("bar"), "straight above the hero")
	assert.Equal(t, api.Vec2{X: 116, Y: 32}, h.shownAt("chest"), "a map passes the grid on")
	assert.Equal(t, api.Vec2{X: 116, Y: 24}, h.shownAt("inside"), "a folder does not")
}

func TestProjectionAgreesEverywhere(t *testing.T) {
	h := newField(t)
	ground, hero := h.g.Entity("ground"), h.g.Entity("hero")
	tiles := scene.ComponentsOf[scene.Tilemap](ground)[0]
	v := h.g.tilemapVisual(ground, tiles)
	place := protocol.PlacementOf(ground, h.g.View(ground), h.g.Look(ground), nil)
	toCell, ok := place.Look.Mul(place.Grid).Inverse()
	require.True(t, ok)
	for x := range 60 {
		for y := range 40 {
			at := api.Vec2{X: 70.5 + float64(x), Y: 15.5 + float64(y)}
			// As a script on the map would do it, with the position of a click.
			on, ok := h.g.inside(at, ground)
			require.True(t, ok)
			cell := tiles.CellAt(on)
			assert.Equal(t, cell, tiles.CellAt(toCell.Apply(at)), "the editor")
			hit := v.Contains(api.Vec2{X: at.X - 100, Y: at.Y - 20})
			assert.Equal(t, tiles.Tile(cell) != 0, hit, "flat tiles fill their diamonds: %v", at)
		}
	}
	screen, ok := h.g.convert(hero.Transform.Position, "hero", "ground")
	require.True(t, ok)
	assert.Equal(t, api.Vec2{X: 108, Y: 28}, screen)

	// Dragging by 10 and 6 on the screen moves it by that.
	from := h.shownAt("hero")
	place = protocol.PlacementOf(hero, h.g.View(hero), h.g.Look(hero), nil)
	hero.Transform.Position, ok = scene.Moved(place.Transform.Position, api.Vec2{X: 10, Y: 6}, place.Parent)
	require.True(t, ok)
	assert.Equal(t, api.Vec2{X: from.X + 10, Y: from.Y + 6}, h.shownAt("hero"))
}

func TestNewParentsOnAProjection(t *testing.T) {
	h := newField(t)
	for _, parent := range []api.EntityID{"", "trees", "bar", "folder", "ground"} {
		require.NoError(t, h.g.Apply(scene.MoveEntity{Entity: "chest", Parent: parent, At: []int{0}}))
		at := h.shownAt("chest")
		assert.InDelta(t, 116, at.X, 1e-6, "below %q", parent)
		assert.InDelta(t, 32, at.Y, 1e-6, "below %q", parent)
	}
	assert.Equal(t, api.Vec2{X: 20, Y: 4}, h.g.Entity("chest").Transform.Position)
}

func TestProjectionIsSortedByDiagonals(t *testing.T) {
	h := newField(t)
	h.g.Entity("folder").Transform.Hidden = true
	order := h.drawnOrder()
	order = order[slices.Index(order, "ground"):]
	// The first strip has no tree, but would have the other components of the map.
	assert.Equal(t, []string{"ground", "trees0", "hero", "bar", "trees1", "chest", "trees3"}, order)
}

func TestLayoutOnAProjection(t *testing.T) {
	h := newMapper(t,
		placed(part(t, "world", "", isometric(), &scene.Stack{Direction: api.DirectionRow, Align: "center", Gap: 2}), 50, 50),
		part(t, "left", "world", panel(10, 10)),
		part(t, "right", "world", panel(20, 10)))
	h.g.arrange()
	assert.Equal(t, api.Vec2{X: 39, Y: 50}, h.shownAt("left"))
	assert.Equal(t, api.Vec2{X: 56, Y: 50}, h.shownAt("right"))
}

func TestTallTilesOnAProjection(t *testing.T) {
	h := newMapper(t, part(t, "trees", "", isometric(), field8(api.RefTo[api.SheetRef]("tall"), []int{1})))
	h.paints(ground + "\n[[entry]]\nkey = \"block\"\nimage = \"tiles.png\"\nframeSize = [16.0, 8.0]\ndrawOffset = [0.0, 4.0]\n")
	trees := h.g.Entity("trees")
	v := func(sheet api.SheetRef) tilemapVisual {
		m := scene.ComponentsOf[scene.Tilemap](trees)[0]
		m.Sheet = sheet
		return h.g.tilemapVisual(trees, m)
	}
	assert.Equal(t, scene.Rect{Min: api.Vec2{X: -8}, Max: api.Vec2{X: 8, Y: 8}}, v(api.RefTo[api.SheetRef]("tall")).area())
	assert.Equal(t, scene.Rect{Min: api.Vec2{X: -8}, Max: api.Vec2{X: 8, Y: 12}}, v(api.RefTo[api.SheetRef]("block")).area())
	assert.False(t, v(api.RefTo[api.SheetRef]("tall")).Contains(api.Vec2{X: 5, Y: 7}), "outside of the diamond")
	assert.True(t, v(api.RefTo[api.SheetRef]("block")).Contains(api.Vec2{X: 5, Y: 9}), "on the side of the block")
	assert.False(t, v(api.RefTo[api.SheetRef]("block")).Contains(api.Vec2{X: 5, Y: 11}), "below its side")
	assert.False(t, v(api.RefTo[api.SheetRef]("block")).Contains(api.Vec2{X: 5, Y: 1}), "above its top")
}

func TestStrips(t *testing.T) {
	full := field8(api.RefTo[api.SheetRef]("ground"), []int{1, 1, 1}, []int{1, 1, 1})
	for name, test := range map[string]struct {
		grid   scene.Matrix
		strips int
		first  api.Cell // at the back
	}{
		"none":      {scene.NewTransform().Matrix(), 2, api.Cell{}},
		"isometric": {scene.Matrix{A: 1, B: 0.5, C: -1, D: 0.5}, 4, api.Cell{}},
		"other way": {scene.Matrix{A: 1, B: -0.5, C: 1, D: 0.5}, 4, api.Cell{X: 2}},
		"uneven":    {scene.Matrix{A: 1, B: 0.3, C: -1, D: 0.7}, 6, api.Cell{}},
		"only down": {scene.Matrix{A: 0, B: 1, C: 1, D: 0}, 3, api.Cell{}},
	} {
		s := stripsOf(full, test.grid)
		all := s.all()
		assert.Len(t, all, test.strips, name)
		last := api.Cell{X: 2, Y: 1}
		var cells []api.Cell
		for i, strip := range all {
			cells = append(cells, s.cells(strip, api.Cell{}, last)...)
			if i > 0 {
				assert.Greater(t, s.middle(strip).Y, s.middle(all[i-1]).Y, name)
			}
		}
		assert.Len(t, cells, 6, "%s: every cell is in one strip", name)
		assert.Equal(t, test.first, cells[0], name)
		assert.ElementsMatch(t, cells, s.cells(allStrips, api.Cell{}, last), name)
	}
}

func TestProjectionsThatAreFlatAreRefused(t *testing.T) {
	h := newField(t)
	flat := scene.Projection{Right: api.Vec2{X: 1, Y: 1}, Down: api.Vec2{X: 2, Y: 2}}
	assert.ErrorContains(t, h.g.check(&scene.Component{Type: "Projection", Data: &flat}), "two different ways")
}

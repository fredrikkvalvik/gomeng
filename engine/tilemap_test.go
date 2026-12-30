package engine

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// ground has two flat tiles, and tall ones that are twice as high and twice as wide.
const ground = `
[[entry]]
key = "ground"
image = "tiles.png"
frameSize = [8.0, 4.0]
groups = [{ group = "wall", frames = [0] }, { group = "water", frames = [1] }]

[[entry]]
key = "tall"
image = "tiles.png"
frameSize = [16.0, 8.0]
groups = [{ group = "wall", frames = [0] }]
`

// newMapper returns a game with these sheets.
func newMapper(t *testing.T, entities ...scene.EntityData) *hand {
	t.Helper()
	h := newPainter(t)
	h.g.images[api.RefTo[api.ImageRef]("tiles.png")] = blank(32, 8)
	t.Cleanup(func() { delete(h.g.images, api.RefTo[api.ImageRef]("tiles.png")) })
	h.paints(ground)
	for _, e := range entities {
		add(t, h.g, e)
	}
	return h
}

func tilemap(sheet api.SheetRef, rows ...[]int) *scene.Tilemap {
	return &scene.Tilemap{Sheet: sheet, CellSize: api.Vec2{X: 8, Y: 4}, Rows: rows}
}

// lake is a map of 3 by 2 cells: 1 is a wall, 2 is water.
func lake() *scene.Tilemap {
	return tilemap(api.RefTo[api.SheetRef]("ground"), []int{0, 1, 0}, []int{0, 2, 0})
}

func placed(data scene.EntityData, x, y float64) scene.EntityData {
	data.Transform.Position = api.Vec2{X: x, Y: y}
	return data
}

func TestPointsOnAMap(t *testing.T) {
	h := newMapper(t, part(t, "map", "", lake()))
	e := h.g.Entity("map")
	v := h.g.tilemapVisual(e, scene.ComponentsOf[scene.Tilemap](e)[0])
	middle := func(at api.Cell) api.Vec2 { return v.cell(at).Min.Mix(v.cell(at).Max, 0.5) }
	assert.True(t, v.Contains(middle(api.Cell{X: 1})), "on the wall")
	assert.False(t, v.Contains(middle(api.Cell{})), "a click goes through empty cells")
}

func TestStyles(t *testing.T) {
	g := &game{}
	g.settings.Filter = api.Crisp
	assert.Equal(t, draw.Crisp, g.style(""))
	assert.Equal(t, draw.Smooth, g.style(api.Smooth), "the image has its own")
	assert.Equal(t, draw.Crisp, draw.Smooth.OfPlain(), "the borders of plain colors stay sharp")
	g.settings.SmallScreen = true
	assert.Equal(t, draw.Pixels, g.style(api.Smooth))
}

func TestMapsForScripts(t *testing.T) {
	h := newMapper(t, part(t, "trees", "", tilemap(api.RefTo[api.SheetRef]("tall"), []int{0, 1})))
	logs := logged(t)
	walker := withScript(part(t, "map", "", lake()), "Walker")
	walker.Components[0].Fields = append(walker.Components[0].Fields, api.Field{Name: "Fields", Value: api.Value{
		Kind: api.KindStruct, Fields: []api.Field{{Name: "Trees", Value: entityValue("trees")}, {Name: "Wall", Value: textValue("wall")}, {Name: "Water", Value: textValue("water")}},
	}})
	add(t, h.g, walker)
	h.g.step(0.1)
	require.Empty(t, h.g.ScriptProblem())
	var heard []string
	for _, v := range field(t, h.g, h.g.Entity("map"), "Heard").List {
		heard = append(heard, v.String)
	}
	assert.Equal(t, []string{
		"[{0 1} {1 1} {2 1} {2 0}] true", // through the water
		"false",
		"false",
		"[{0 1}] true",
		"[{1 0} {2 0}]",
		"{1 -1} {20 2}",
		"[{0 1} {1 1} {2 1} {2 0}] true", // around the tree
		"true false",
	}, heard)
	assert.Contains(t, logs.String(), "there is no tile 99")
	assert.Zero(t, scene.ComponentsOf[scene.Tilemap](h.g.Entity("map"))[0].Tile(api.Cell{X: 1}))
}

func TestVersionsOfMaps(t *testing.T) {
	h := newMapper(t, part(t, "map", "", lake()))
	m, _ := scriptEntity{h.g.Entity("map"), h.g}.Map()
	first := m.Version()
	assert.Equal(t, first, m.Version())
	m.SetTile(api.Cell{}, 2)
	second := m.Version()
	assert.NotSame(t, first.(mapVersion).rows, second.(mapVersion).rows)
	assert.False(t, first == second)
	require.NoError(t, h.g.Apply(scene.ResizeTiles{Entity: "map", Columns: 2, Rows: 2}))
	assert.False(t, second == m.Version())
}

func TestClicksGoThroughEmptyCells(t *testing.T) {
	h := newMapper(t)
	add(t, h.g, part(t, "below", "", panel(100, 100)))
	add(t, h.g, part(t, "map", "", lake()))
	assert.Equal(t, "map", h.g.At(api.Vec2{X: 9, Y: 5}, nil).ID())
	assert.Equal(t, "below", h.g.At(api.Vec2{X: 1, Y: 1}, nil).ID())
	assert.Equal(t, []scene.Rect{{Max: api.Vec2{X: 24, Y: 8}}}, h.g.Areas(h.g.Entity("map")))

	paint := scene.PaintTiles{Entity: "map", Tiles: []scene.PaintedTile{{Tile: 9}}}
	assert.ErrorContains(t, h.g.Apply(paint), "there is no tile 9")
	assert.Equal(t, "below", h.g.At(api.Vec2{X: 1, Y: 1}, nil).ID())
	paint.Tiles[0].Tile = 2
	require.NoError(t, h.g.Apply(paint))
	assert.Equal(t, "map", h.g.At(api.Vec2{X: 1, Y: 1}, nil).ID())
}

func TestOnlyWhatIsSeenIsDrawn(t *testing.T) {
	m := &scene.Tilemap{CellSize: api.Vec2{X: 16, Y: 16}, Rows: make([][]int, 100)}
	for y := range m.Rows {
		m.Rows[y] = make([]int, 100)
	}
	v := tilemapVisual{tiles: m, strip: allStrips, grid: scene.NewTransform().Matrix()}
	seen := v.cells(seenIn(image.Rect(0, 0, 320, 180), moved(160, -8)))
	assert.Equal(t, api.Cell{X: 9}, seen[0], "it touches the edge")
	assert.Equal(t, api.Cell{X: 30, Y: 10}, seen[len(seen)-1])
	assert.Empty(t, v.cells(seenIn(image.Rect(0, 0, 320, 180), moved(-9999, 0))))
}

func moved(x, y float64) scene.Matrix { return scene.Matrix{A: 1, D: 1, X: x, Y: y} }

func TestTallTiles(t *testing.T) {
	h := newMapper(t)
	add(t, h.g, part(t, "trees", "", tilemap(api.RefTo[api.SheetRef]("tall"), []int{0, 0, 0}, []int{0, 0, 0}, []int{0, 1, 0})))
	trees := h.g.Entity("trees")
	assert.Equal(t, []scene.Rect{{Min: api.Vec2{X: -4, Y: -4}, Max: api.Vec2{X: 28, Y: 12}}}, h.g.Areas(trees))
	for p, hit := range map[api.Vec2]bool{
		{X: 12, Y: 11}: true, {X: 12, Y: 5}: true, {X: 5, Y: 5}: true, {X: 19, Y: 11}: true, // it is 16 by 8
		{X: 12, Y: 3}: false, {X: 3, Y: 5}: false, {X: 21, Y: 11}: false,
	} {
		assert.Equal(t, hit, h.g.At(p, nil) == trees, "%v", p)
	}

	v := h.g.tilemapVisual(trees, scene.ComponentsOf[scene.Tilemap](trees)[0])
	assert.Contains(t, v.cells(seenIn(image.Rect(0, -8, 30, 0), moved(0, 8))), api.Cell{X: 1, Y: 2}, "the crown is there, although its cell is not")
}

func TestAnimatedTiles(t *testing.T) {
	sheet := api.Sheet{Animations: []api.Animation{
		{Name: "still", First: 2, Frames: 1, Rate: 5}, {Name: "water", First: 2, Frames: 3, Rate: 2},
		{Name: "door", First: 6, Frames: 2, Rate: 2, Once: true},
	}}
	var shown []int
	for _, seconds := range []float64{0, 0.4, 0.5, 1, 1.5} {
		shown = append(shown, sheet.Moving(2, seconds))
	}
	assert.Equal(t, []int{2, 2, 3, 4, 2}, shown)
	assert.Equal(t, 3, sheet.Moving(3, 0.5), "only the first frame plays")
	assert.Equal(t, 6, sheet.Moving(6, 0.5), "nobody would see it once")

	h := newMapper(t, part(t, "map", "", lake()), part(t, "menu", "", lake(), &scene.Realtime{}))
	clock := func(id string) float64 {
		e := h.g.Entity(id)
		return h.g.tilemapVisual(e, scene.ComponentsOf[scene.Tilemap](e)[0]).clock
	}
	game, real := clock("map"), clock("menu")
	h.g.speed = 0
	h.g.step(0.5)
	h.g.speed = 1
	assert.Equal(t, game, clock("map"), "in a pause, water stands still")
	assert.InDelta(t, real+0.5, clock("menu"), 1e-9)
}

// drawnOrder shows the order as names, with the rows of maps.
func (h *hand) drawnOrder() (all []string) {
	h.g.arrange()
	for _, d := range h.g.order(h.g.lens()) {
		name := d.entity.Name
		if d.strip != allStrips {
			name = fmt.Sprint(name, d.strip)
		}
		all = append(all, name)
	}
	return all
}

func TestDepthSort(t *testing.T) {
	h := newMapper(t,
		part(t, "sky", ""),
		part(t, "ground", "", lake(), &scene.DepthSort{}),
		placed(part(t, "low", "ground", &scene.Sprite{Sheet: api.RefTo[api.SheetRef]("ground")}), 12, 5),
		part(t, "bar", "low"),
		placed(part(t, "high", "ground"), 12, 1),
		part(t, "last", ""),
		part(t, "trees", "ground", tilemap(api.RefTo[api.SheetRef]("tall"), []int{0, 1}, []int{0, 1})),
		placed(part(t, "climber", "trees"), 0, 3),
		part(t, "folder", "ground", &scene.DepthSort{}),
		placed(part(t, "inside", "folder"), 0, 7))
	others := len(namesOf(h.g.entities())) - 10 // of the scene that is always there
	assert.Equal(t, []string{
		"sky", "ground", "folder", "high", "trees0", "climber", "low", "bar", "trees1", "inside", "last",
	}, h.drawnOrder()[others:])
	assert.Equal(t, []string{
		"sky", "ground", "folder", "high", "trees", "climber", "low", "bar", "inside", "last",
	}, namesOf(h.g.entities())[others:], "each is there once")

	at := func(x, y float64) string { return h.g.At(api.Vec2{X: x, Y: y}, nil).ID() }
	assert.Equal(t, "trees", at(12, 6), "the lower tree is in front of the figure")
	h.g.Entity("low").Transform.Position.Y = 6.5
	assert.Equal(t, "low", at(12, 6), "and now behind it")

	// The place on the screen counts, not the numbers.
	h.g.Entity("ground").Transform.Rotation = 180
	order := h.drawnOrder()
	assert.Less(t, slices.Index(order, "low"), slices.Index(order, "high"))
	assert.Less(t, slices.Index(order, "trees1"), slices.Index(order, "trees0"))

	h.g.Entity("bar").Transform.Layer = 1
	h.g.Entity("sky").Transform.Layer = 1
	order = h.drawnOrder()
	assert.Equal(t, []string{"sky", "bar"}, order[len(order)-2:], "layers come first")
}

func TestOrigin(t *testing.T) {
	h := newMapper(t)
	h.paints(strings.Replace(painted, "frameSize = [2.0, 2.0]", "frameSize = [2.0, 2.0]\norigin = \"bottom\"", 1))
	add(t, h.g, part(t, "hero", "", &scene.Sprite{Sheet: api.RefTo[api.SheetRef]("hero")}))
	assert.Equal(t, []scene.Rect{{Min: api.Vec2{X: -1, Y: -2}, Max: api.Vec2{X: 1}}}, h.g.Areas(h.g.Entity("hero")))
}

package engine

import (
	"fmt"
	"image"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/pathfind"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// fetchTilemap loads the image of a map, and says what is not there of its sheet.
func (g *game) fetchTilemap(m *scene.Tilemap) error {
	if !m.Sheet.IsSet() {
		return nil // it has not been chosen yet
	}
	sheet := g.sheets[m.Sheet]
	if sheet == nil {
		return fmt.Errorf("there is no sheet %q, so the map has no tiles and no groups", m.Sheet)
	}
	if !sheet.Image.IsSet() {
		return nil // neither has this
	}
	if err := g.images.load(g.source, sheet.Image); err != nil {
		return err
	}
	size := g.images[sheet.Image].Bounds().Size()
	if err := sheet.Fits(size); err != nil {
		return err
	}
	columns, rows := sheet.Grid(size)
	return m.CheckTiles(columns * rows)
}

// tilemapVisual is a map with its corner at the entity.
type tilemapVisual struct {
	tiles *scene.Tilemap
	sheet *api.Sheet      // nil if it has not been chosen or is not there
	image *graphics.Image // the same
	style draw.Style
	clock float64      // seconds, for tiles that are animated
	strip int          // the only one that counts, or allStrips
	grid  scene.Matrix // from the grid that it lies on to its picture
}

func (g *game) tilemapVisual(e *scene.Entity, m *scene.Tilemap) tilemapVisual {
	v := tilemapVisual{tiles: m, clock: g.clock, strip: allStrips, grid: e.Grid()}
	if e.IsRealtime() {
		v.clock = g.realClock
	}
	if sheet := g.sheets[m.Sheet]; sheet != nil && g.images[sheet.Image] != nil {
		v.sheet, v.image, v.style = sheet, g.images[sheet.Image], g.style(sheet.Filter)
	}
	return v
}

// tileSize returns how large a tile is drawn, in pixels, or zero without a sheet.
func (v tilemapVisual) tileSize() api.Vec2 {
	if v.sheet == nil {
		return api.Vec2{}
	}
	frame, _ := v.sheet.Cut(0, v.image.Bounds().Size())
	return api.Vec2{X: float64(frame.Dx()), Y: float64(frame.Dy())}
}

// cell returns the area around a cell on the picture, in pixels relative to the entity.
func (v tilemapVisual) cell(at api.Cell) scene.Rect {
	return v.grid.Around(scene.Rect{Min: v.tiles.Corner(at), Max: v.tiles.Corner(api.Cell{X: at.X + 1, Y: at.Y + 1})})
}

// place returns where the tile in a cell is drawn, in pixels relative to the entity.
func (v tilemapVisual) place(at api.Cell) scene.Rect {
	size, cell := v.tileSize(), v.cell(at)
	left, bottom := (cell.Min.X+cell.Max.X-size.X)/2, cell.Max.Y
	if v.sheet != nil {
		left, bottom = left+v.sheet.DrawOffset.X, bottom+v.sheet.DrawOffset.Y
	}
	return scene.Rect{Min: api.Vec2{X: left, Y: bottom - size.Y}, Max: api.Vec2{X: left + size.X, Y: bottom}}
}

// reach returns how far a cell and its tile go from the corner of the cell.
func (v tilemapVisual) reach() scene.Rect {
	return union([]scene.Rect{v.cell(api.Cell{}), v.place(api.Cell{})})
}

func (v tilemapVisual) area() scene.Rect {
	columns, rows := v.tiles.Size()
	all := v.grid.Around(scene.Rect{Max: v.tiles.Corner(api.Cell{X: columns, Y: rows})})
	one, reach := v.cell(api.Cell{}), v.reach()
	return scene.Rect{
		Min: api.Vec2{X: all.Min.X + reach.Min.X - one.Min.X, Y: all.Min.Y + reach.Min.Y - one.Min.Y},
		Max: api.Vec2{X: all.Max.X + reach.Max.X - one.Max.X, Y: all.Max.Y + reach.Max.Y - one.Max.Y},
	}
}

// Contains makes it a shape of its own: a click goes through empty cells.
func (v tilemapVisual) Contains(p api.Vec2) bool {
	for _, at := range v.cells(scene.Rect{Min: p, Max: p}) {
		if v.tiles.Tile(at) != 0 && v.covers(at, p) {
			return true
		}
	}
	return false
}

// covers says if a point is on the tile in a cell. That is in the cell, and also above
// and below it as far as the tile goes over its edges.
func (v tilemapVisual) covers(at api.Cell, p api.Vec2) bool {
	const hair = 1e-6
	inverse, ok := v.grid.Inverse()
	if !ok {
		return false
	}
	cell, place := v.cell(at), v.place(at)
	from, to := 0., 0. // how far the cell can be from the point, downwards
	if place.Contains(p) {
		from, to = min(cell.Max.Y-place.Max.Y, 0), max(cell.Min.Y-place.Min.Y, 0)
		p.X = min(max(p.X, cell.Min.X+hair), cell.Max.X-hair)
	}
	start, way := inverse.Apply(p), inverse.Apply(api.Vec2{Y: 1})
	corner, size := v.tiles.Corner(at), v.tiles.CellSize
	for _, side := range [2][3]float64{{start.X - corner.X, way.X, size.X}, {start.Y - corner.Y, way.Y, size.Y}} {
		in, step, length := side[0], side[1], side[2]
		if step == 0 {
			if in < 0 || in >= length {
				return false
			}
			continue
		}
		a, b := -in/step, (length-hair-in)/step
		from, to = max(from, min(a, b)), min(to, max(a, b))
	}
	return from <= to
}

// cells returns the cells that reach into an area, or whose tiles do, in pixels relative
// to the entity. They go from the back to the front, and are in the strip that counts.
func (v tilemapVisual) cells(area scene.Rect) []api.Cell {
	inverse, ok := v.grid.Inverse()
	if !ok {
		return nil
	}
	reach := v.reach()
	corners := scene.Rect{ // where the corner of such a cell can be
		Min: api.Vec2{X: area.Min.X - reach.Max.X, Y: area.Min.Y - reach.Max.Y},
		Max: api.Vec2{X: area.Max.X - reach.Min.X, Y: area.Max.Y - reach.Min.Y},
	}
	on := inverse.Around(corners)
	from, to := v.tiles.CellAt(on.Min), v.tiles.CellAt(on.Max)
	columns, rows := v.tiles.Size()
	from, to = api.Cell{X: max(from.X, 0), Y: max(from.Y, 0)}, api.Cell{X: min(to.X, columns-1), Y: min(to.Y, rows-1)}
	return slices.DeleteFunc(stripsOf(v.tiles, v.grid).cells(v.strip, from, to), func(at api.Cell) bool {
		corner := v.grid.Apply(v.tiles.Corner(at))
		return corner.X < corners.Min.X || corner.X > corners.Max.X || corner.Y < corners.Min.Y || corner.Y > corners.Max.Y
	})
}

func (v tilemapVisual) draw(target *graphics.Target, place scene.Matrix, tint graphics.Tint) {
	if v.sheet == nil {
		return
	}
	if v.style == draw.Pixels {
		place = draw.Snap(place) // before looking which cells can be seen
	}
	back, ok := place.Inverse()
	if !ok {
		return // it is flat
	}
	// Tiles that fill their cells touch the ones next to them.
	whole := v.tileSize() == v.tiles.CellSize && v.grid == scene.NewTransform().Matrix()
	joined := func(x, y int) bool { return whole && v.tiles.Tile(api.Cell{X: x, Y: y}) != 0 }
	var pieces []draw.Piece
	for _, at := range v.cells(seenIn(target.Bounds(), back)) {
		tile := v.tiles.Tile(at)
		if tile == 0 {
			continue
		}
		picture, ok := v.sheet.Cut(v.sheet.Moving(tile-1, v.clock), v.image.Bounds().Size())
		if !ok {
			continue // the sheet has become too small
		}
		pieces = append(pieces, draw.Piece{
			Picture: picture,
			From:    picture,
			To:      v.place(at),
			Joined: draw.Sides{
				Left: joined(at.X-1, at.Y), Top: joined(at.X, at.Y-1),
				Right: joined(at.X+1, at.Y), Bottom: joined(at.X, at.Y+1),
			},
		})
	}
	draw.Image(target, v.image, place, tint, v.style, pieces...)
}

// seenIn returns the area that is seen in a target. back turns its places into those of
// what is drawn.
func seenIn(target image.Rectangle, back scene.Matrix) scene.Rect {
	return back.Around(scene.Rect{
		Min: api.Vec2{X: float64(target.Min.X), Y: float64(target.Min.Y)},
		Max: api.Vec2{X: float64(target.Max.X), Y: float64(target.Max.Y)},
	})
}

// scriptMap is the map of an entity as scripts see it.
type scriptMap struct {
	*scene.Tilemap
	entity scriptEntity
}

func (m scriptMap) SetTile(at api.Cell, tile int) {
	m.entity.game.changes()
	changed := *m.Tilemap
	err := changed.SetTile(at, tile)
	if err == nil {
		err = m.entity.game.fetchTilemap(&scene.Tilemap{Sheet: m.Sheet, Rows: [][]int{{tile}}})
	}
	if err != nil {
		m.entity.game.warnOnce("tile not changed: "+err.Error(), m.entity.entity)
		return
	}
	*m.Tilemap = changed
}

func (m scriptMap) InGroup(at api.Cell, group api.TileGroupRef) bool {
	sheet, tile := m.sheet(), m.Tile(at)
	return sheet != nil && tile != 0 && sheet.InGroup(tile-1, group)
}

// Version goes by where the rows are: SetTile and all edits store new ones, and whoever keeps a
// version keeps the old ones in their place.
func (m scriptMap) Version() any {
	v := mapVersion{size: m.CellSize, sheet: m.sheet()}
	if len(m.Rows) > 0 {
		v.rows = &m.Rows[0]
	}
	return v
}

type mapVersion struct {
	rows  *[]int
	size  api.Vec2
	sheet *api.Sheet
}

func (m scriptMap) sheet() *api.Sheet { return m.entity.game.sheets[m.Sheet] }

// CellAt and Center go between the units of scripts and the pixels of the map.
func (m scriptMap) CellAt(p api.Vec2) api.Cell {
	unit := m.entity.game.unit(m.entity.entity)
	return m.Tilemap.CellAt(api.Vec2{X: p.X * unit, Y: p.Y * unit})
}

func (m scriptMap) Center(at api.Cell) api.Vec2 {
	corner, unit := m.Corner(at), m.entity.game.unit(m.entity.entity)
	return api.Vec2{X: (corner.X + m.CellSize.X/2) / unit, Y: (corner.Y + m.CellSize.Y/2) / unit}
}

func (m scriptMap) Path(from, to api.Cell, rules api.PathRules) ([]api.Cell, bool) {
	return m.grid(rules).Path(from, to)
}

func (m scriptMap) Reach(from api.Cell, most float64, rules api.PathRules) []api.Cell {
	return m.grid(rules).Reach(from, most)
}

// grid works out what every cell costs by some rules.
func (m scriptMap) grid(rules api.PathRules) *pathfind.Grid {
	columns, rows := m.Size()
	g := &pathfind.Grid{Columns: columns, Rows: rows, Costs: make([]float64, columns*rows), Diagonal: rules.Diagonal}
	costs := []func(api.Cell) (float64, bool){costsOf(m, rules)}
	for _, other := range rules.Maps {
		costs = append(costs, costsOf(other, rules))
	}
	for i := range g.Costs {
		at, known := api.Cell{X: i % columns, Y: i / columns}, false
		for _, of := range costs {
			if cost, ok := of(at); ok && (!known || g.Costs[i] != pathfind.Wall && (cost == pathfind.Wall || cost > g.Costs[i])) {
				g.Costs[i], known = cost, true
			}
		}
		if !known {
			g.Costs[i] = 1
		}
	}
	for _, at := range rules.Blocked {
		if m.Has(at) {
			g.Costs[at.Y*columns+at.X] = pathfind.Wall
		}
	}
	return g
}

// costsOf returns what the cells of a map cost by some rules, if those say so. It asks
// only once for every tile, because a map has few of them and many cells.
func costsOf(m api.Map, rules api.PathRules) func(api.Cell) (float64, bool) {
	type answer struct {
		cost  float64
		known bool
	}
	answers := map[int]answer{}
	return func(at api.Cell) (float64, bool) {
		tile := m.Tile(at)
		if tile == 0 {
			return 0, false
		}
		a, ok := answers[tile]
		if !ok {
			for group, cost := range rules.Costs {
				if m.InGroup(at, group) && (!a.known || cost > a.cost) {
					a = answer{math.Max(cost, 0), true} // no way gets cheaper by being longer
				}
			}
			for _, group := range rules.Walls {
				if m.InGroup(at, group) {
					a = answer{pathfind.Wall, true}
				}
			}
			answers[tile] = a
		}
		return a.cost, a.known
	}
}

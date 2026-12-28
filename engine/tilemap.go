package engine

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/pathfind"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// fetchTilemap loads the image of a map, and says what is not there of its sheet.
func (g *game) fetchTilemap(m *scene.Tilemap) error {
	if m.Sheet == "" {
		return nil // it has not been chosen yet
	}
	sheet := g.sheets[m.Sheet]
	if sheet == nil {
		return fmt.Errorf("there is no sheet %q, so the map has no tiles and no groups", m.Sheet)
	}
	if sheet.Image == "" {
		return nil // neither has this
	}
	if err := g.images.load(sheet.Image); err != nil {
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
	sheet *api.Sheet    // nil if it has not been chosen or is not there
	image *ebiten.Image // the same
	style draw.Style
	clock float64 // seconds, for tiles that are animated
	row   int     // the only one that counts, or allRows
}

func (g *game) tilemapVisual(e *scene.Entity, m *scene.Tilemap) tilemapVisual {
	v := tilemapVisual{tiles: m, clock: g.clock, row: allRows}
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

// over is how far a tile goes over the edges of its cell: at both sides, and at the top.
func (v tilemapVisual) over() (side, top float64) {
	size, cell := v.tileSize(), v.tiles.CellSize
	return max((size.X-cell.X)/2, 0), max(size.Y-cell.Y, 0)
}

// place returns where the tile in a cell is drawn, in pixels relative to the entity.
func (v tilemapVisual) place(at api.Cell) scene.Rect {
	size, cell, corner := v.tileSize(), v.tiles.CellSize, v.tiles.Corner(at)
	left, bottom := corner.X+(cell.X-size.X)/2, corner.Y+cell.Y
	return scene.Rect{Min: api.Vec2{X: left, Y: bottom - size.Y}, Max: api.Vec2{X: left + size.X, Y: bottom}}
}

func (v tilemapVisual) area() scene.Rect {
	columns, rows := v.tiles.Size()
	corner := v.tiles.Corner(api.Cell{X: columns, Y: rows})
	side, top := v.over()
	return scene.Rect{Min: api.Vec2{X: -side, Y: -top}, Max: api.Vec2{X: corner.X + side, Y: corner.Y}}
}

// Contains makes it a shape of its own: a click goes through empty cells. A tile can be
// clicked in its cell, and where it reaches over others.
func (v tilemapVisual) Contains(p api.Vec2) bool {
	first, last := v.around(v.tiles.CellAt(p), v.tiles.CellAt(p))
	for y := first.Y; y <= last.Y; y++ {
		for x := first.X; x <= last.X; x++ {
			at := api.Cell{X: x, Y: y}
			if v.tiles.Tile(at) != 0 && (at == v.tiles.CellAt(p) || v.place(at).Contains(p)) {
				return true
			}
		}
	}
	return false
}

func (v tilemapVisual) draw(target *ebiten.Image, place ebiten.GeoM, tint ebiten.ColorScale) {
	if v.sheet == nil {
		return
	}
	if v.style == draw.Pixels {
		draw.Snap(&place) // before looking which cells can be seen
	}
	first, last := v.inside(target.Bounds(), place)
	whole := v.tileSize() == v.tiles.CellSize
	joined := func(x, y int) bool { return whole && v.tiles.Tile(api.Cell{X: x, Y: y}) != 0 }
	var pieces []draw.Piece
	for y := first.Y; y <= last.Y; y++ {
		for x := first.X; x <= last.X; x++ {
			at := api.Cell{X: x, Y: y}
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
				Joined:  draw.Sides{Left: joined(x-1, y), Top: joined(x, y-1), Right: joined(x+1, y), Bottom: joined(x, y+1)},
			})
		}
	}
	draw.Image(target, v.image, place, tint, v.style, pieces...)
}

// inside returns the first and the last cell whose tiles can be seen in target.
func (v tilemapVisual) inside(target image.Rectangle, place ebiten.GeoM) (first, last api.Cell) {
	columns, rows := v.tiles.Size()
	first, last = api.Cell{X: columns, Y: rows}, api.Cell{X: -1, Y: -1}
	if !place.IsInvertible() {
		return first, last // it is flat
	}
	place.Invert()
	for _, corner := range []image.Point{target.Min, target.Max, {X: target.Min.X, Y: target.Max.Y}, {X: target.Max.X, Y: target.Min.Y}} {
		x, y := place.Apply(float64(corner.X), float64(corner.Y))
		at := v.tiles.CellAt(api.Vec2{X: x, Y: y})
		first = api.Cell{X: min(first.X, at.X), Y: min(first.Y, at.Y)}
		last = api.Cell{X: max(last.X, at.X), Y: max(last.Y, at.Y)}
	}
	return v.around(first, last)
}

// around returns the first and the last cell of the map whose tiles can reach into some
// cells, in the rows that count.
func (v tilemapVisual) around(first, last api.Cell) (from, to api.Cell) {
	columns, rows := v.tiles.Size()
	side, top := v.over()
	aside := int(math.Ceil(side / v.tiles.CellSize.X))
	from = api.Cell{X: max(first.X-aside, 0), Y: max(first.Y, 0)}
	to = api.Cell{X: min(last.X+aside, columns-1), Y: min(last.Y+int(math.Ceil(top/v.tiles.CellSize.Y)), rows-1)}
	if v.row != allRows {
		from.Y, to.Y = max(from.Y, v.row), min(to.Y, v.row)
	}
	return from, to
}

// scriptMap is the map of an entity as scripts see it.
type scriptMap struct {
	*scene.Tilemap
	entity scriptEntity
}

func (m scriptMap) SetTile(at api.Cell, tile int) {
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

func (m scriptMap) In(at api.Cell, group string) bool {
	sheet, tile := m.sheet(), m.Tile(at)
	return sheet != nil && tile != 0 && sheet.InGroup(tile-1, group)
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
				if m.In(at, group) && (!a.known || cost > a.cost) {
					a = answer{math.Max(cost, 0), true} // no way gets cheaper by being longer
				}
			}
			for _, group := range rules.Walls {
				if m.In(at, group) {
					a = answer{pathfind.Wall, true}
				}
			}
			answers[tile] = a
		}
		return a.cost, a.known
	}
}

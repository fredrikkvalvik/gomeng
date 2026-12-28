package engine

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/pathfind"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// fetchTilemap loads the image of a map, and says which tiles are not there.
func (g *game) fetchTilemap(m *scene.Tilemap) error {
	if m.Image == "" {
		return nil // it has not been chosen yet
	}
	if err := g.images.load(m.Image); err != nil {
		return err
	}
	size := g.images[m.Image].Bounds().Size()
	return m.Check(size.X, size.Y)
}

// tilemapVisual is a map with its corner at the entity.
type tilemapVisual struct {
	tiles *scene.Tilemap
	sheet *ebiten.Image // nil if it has not been chosen or is not there
	style draw.Style
}

func (v tilemapVisual) area() scene.Rect {
	columns, rows := v.tiles.Size()
	return scene.Rect{Max: v.tiles.Corner(api.Cell{X: columns, Y: rows})}
}

// Contains makes it a shape of its own: a click goes through empty cells.
func (v tilemapVisual) Contains(p api.Vec2) bool { return v.tiles.Tile(v.tiles.CellAt(p)) != 0 }

func (v tilemapVisual) draw(target *ebiten.Image, place ebiten.GeoM, tint ebiten.ColorScale) {
	if v.sheet == nil {
		return
	}
	if v.style == draw.Pixels {
		draw.Snap(&place) // before looking which cells can be seen
	}
	first, last := v.inside(target.Bounds(), place)
	w, h := int(v.tiles.TileSize.X), int(v.tiles.TileSize.Y)
	across := max(v.sheet.Bounds().Dx()/w, 1) // the image may have become too small
	empty := func(x, y int) bool { return v.tiles.Tile(api.Cell{X: x, Y: y}) == 0 }
	var pieces []draw.Piece
	for y := first.Y; y <= last.Y; y++ {
		for x := first.X; x <= last.X; x++ {
			at := api.Cell{X: x, Y: y}
			tile := v.tiles.Tile(at)
			if tile == 0 {
				continue
			}
			corner := image.Pt((tile-1)%across*w, (tile-1)/across*h)
			picture := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(w, h))}
			pieces = append(pieces, draw.Piece{
				Picture: picture,
				From:    picture,
				To:      scene.Rect{Min: v.tiles.Corner(at), Max: v.tiles.Corner(api.Cell{X: x + 1, Y: y + 1})},
				Joined:  draw.Sides{Left: !empty(x-1, y), Top: !empty(x, y-1), Right: !empty(x+1, y), Bottom: !empty(x, y+1)},
			})
		}
	}
	draw.Image(target, v.sheet, place, tint, v.style, pieces...)
}

// inside returns the first and the last cell that can be seen in target.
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
	return api.Cell{X: max(first.X, 0), Y: max(first.Y, 0)}, api.Cell{X: min(last.X, columns-1), Y: min(last.Y, rows-1)}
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
		sheet := scene.Tilemap{Image: m.Image, TileSize: m.TileSize, Rows: [][]int{{tile}}}
		err = m.entity.game.fetchTilemap(&sheet)
	}
	if err != nil {
		m.entity.game.warnOnce("tile not changed: "+err.Error(), m.entity.entity)
		return
	}
	*m.Tilemap = changed
}

func (m scriptMap) In(at api.Cell, group string) bool {
	tile := m.Tile(at)
	for _, other := range m.Groups[group] {
		if other == tile {
			return true
		}
	}
	return false
}

// CellAt and Center go between the units of scripts and the pixels of the map.
func (m scriptMap) CellAt(p api.Vec2) api.Cell {
	unit := m.entity.game.unit(m.entity.entity)
	return m.Tilemap.CellAt(api.Vec2{X: p.X * unit, Y: p.Y * unit})
}

func (m scriptMap) Center(at api.Cell) api.Vec2 {
	corner, unit := m.Corner(at), m.entity.game.unit(m.entity.entity)
	return api.Vec2{X: (corner.X + m.TileSize.X/2) / unit, Y: (corner.Y + m.TileSize.Y/2) / unit}
}

func (m scriptMap) Path(from, to api.Cell, rules api.PathRules) ([]api.Cell, bool) {
	return m.grid(rules).Path(from, to)
}

func (m scriptMap) Reach(from api.Cell, most float64, rules api.PathRules) []api.Cell {
	return m.grid(rules).Reach(from, most)
}

// grid works out what every cell costs by some rules.
func (m scriptMap) grid(rules api.PathRules) *pathfind.Grid {
	costs := map[int]float64{}
	for group, cost := range rules.Costs {
		for _, tile := range m.Groups[group] {
			if old, ok := costs[tile]; !ok || cost > old {
				costs[tile] = math.Max(cost, 0) // no way gets cheaper by being longer
			}
		}
	}
	for _, group := range rules.Walls {
		for _, tile := range m.Groups[group] {
			costs[tile] = pathfind.Wall
		}
	}
	columns, rows := m.Size()
	g := &pathfind.Grid{Columns: columns, Rows: rows, Costs: make([]float64, columns*rows), Diagonal: rules.Diagonal}
	for i := range g.Costs {
		g.Costs[i] = 1
		if cost, ok := costs[m.Tile(api.Cell{X: i % columns, Y: i / columns})]; ok {
			g.Costs[i] = cost
		}
	}
	for _, at := range rules.Blocked {
		if m.Has(at) {
			g.Costs[at.Y*columns+at.X] = pathfind.Wall
		}
	}
	return g
}

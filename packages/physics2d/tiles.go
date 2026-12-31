package physics2d

import (
	"math"

	b2 "github.com/dhannyell/box2d-go"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// grid says where the cells of a map are, in the units of its entity.
type grid struct {
	columns, rows int
	first, size   script.Vec2 // the top left corner, and that of a cell
}

func gridOf(m script.Map) grid {
	g := grid{}
	g.columns, g.rows = m.Size()
	middle := m.Center(script.Cell{})
	g.size = m.Center(script.Cell{X: 1, Y: 1}).Sub(middle)
	g.first = middle.Sub(g.size.Mul(0.5))
	return g
}

func (g grid) corner(at script.Cell) script.Vec2 {
	return g.first.Add(script.Vec2{X: float64(at.X) * g.size.X, Y: float64(at.Y) * g.size.Y})
}

// box returns the corners of what goes from one cell corner to another.
func (g grid) box(first, last script.Cell) []script.Vec2 {
	a, b := g.corner(first), g.corner(last)
	return []script.Vec2{a, {X: b.X, Y: a.Y}, b, {X: a.X, Y: b.Y}}
}

// hasTiles says if a map has tiles that are large enough for Box2D.
func (w *World) hasTiles(g grid, placed matrix) bool {
	least := 4 * slop * w.settings.Meter
	return g.columns != 0 && placed.turn(script.Vec2{X: g.size.X}).Length() >= least && placed.turn(script.Vec2{Y: g.size.Y}).Length() >= least
}

func inGroup(m script.Map, group script.TileGroupRef) func(script.Cell) bool {
	return func(at script.Cell) bool { return group.IsSet() && m.InGroup(at, group) }
}

// makeTiles makes the shapes of a map. Things would trip over the borders between boxes, so
// solid tiles that are next to each other have one outline.
func (w *World) makeTiles(p *part) {
	g, tiles := gridOf(p.tiles), p.form.tiles
	if !w.hasTiles(g, p.form.placed) {
		return
	}
	for _, loop := range outlines(g.columns, g.rows, inGroup(p.tiles, tiles.Solid)) {
		w.makeChain(p, g, loop, true)
	}
	for _, run := range tops(g.columns, g.rows, inGroup(p.tiles, tiles.Ledge)) {
		w.makeChain(p, g, run[:], false)
	}
	// Far enough for whatever gets around a corner of the map.
	const thick = 4
	far := 2*max(g.columns, g.rows) + 100
	for _, side := range []struct {
		there       bool
		first, last script.Cell
	}{
		{tiles.Left, script.Cell{X: -thick, Y: -far}, script.Cell{X: 0, Y: g.rows + far}},
		{tiles.Right, script.Cell{X: g.columns, Y: -far}, script.Cell{X: g.columns + thick, Y: g.rows + far}},
		{tiles.Top, script.Cell{X: -far, Y: -thick}, script.Cell{X: g.columns + far, Y: 0}},
		{tiles.Bottom, script.Cell{X: -far, Y: g.rows}, script.Cell{X: g.columns + far, Y: g.rows + thick}},
	} {
		if !side.there {
			continue
		}
		corners := through(p.form.placed, g.box(side.first, side.last)...).points
		if id, ok := w.makePolygon(p, w.shapeDef(p), corners, 0); ok {
			p.shapes = append(p.shapes, id)
			w.parts[id] = p
		}
	}
}

// makeChain makes lines between corners of cells. They stop what comes from the left of them,
// as one looks along.
func (w *World) makeChain(p *part, g grid, corners []script.Cell, loop bool) {
	var points []script.Vec2
	for _, c := range corners {
		points = append(points, p.form.placed.apply(g.corner(c)))
	}
	if p.form.placed.flips() {
		for i, j := 0, len(points)-1; i < j; i, j = i+1, j-1 {
			points[i], points[j] = points[j], points[i]
		}
	}
	def := b2.DefaultChainDef()
	def.Points, def.IsLoop, def.EnableSensorEvents = w.vectors(points), loop, true
	if !loop {
		// As if it went on, so that nothing trips over the ends.
		along := points[1].Sub(points[0])
		def.Ghost1, def.Ghost2 = w.vector(points[0].Sub(along)), w.vector(points[1].Add(along))
	}
	chain := b2.CreateChain(p.of.handle, &def)
	p.chains = append(p.chains, chain)
	for _, id := range segments(chain) {
		w.parts[id] = p
		if !loop {
			p.ledges[id] = [2]script.Vec2{points[0], points[1]}
			id.EnablePreSolveEvents(true)
		}
	}
}

// outlines returns the corners around the cells that are solid, clockwise, and the other way
// around holes.
func outlines(columns, rows int, solid func(script.Cell) bool) [][]script.Cell {
	// The sides of cells with nothing next to them, by the corner where they begin.
	type side struct{ from, way script.Cell }
	left := map[side]bool{}
	var order []side
	for y := range rows {
		for x := range columns {
			if !solid(script.Cell{X: x, Y: y}) {
				continue
			}
			for _, s := range []side{
				{script.Cell{X: x, Y: y}, script.Cell{X: 1}},
				{script.Cell{X: x + 1, Y: y}, script.Cell{Y: 1}},
				{script.Cell{X: x + 1, Y: y + 1}, script.Cell{X: -1}},
				{script.Cell{X: x, Y: y + 1}, script.Cell{Y: -1}},
			} {
				if !solid(script.Cell{X: x + s.way.Y, Y: y - s.way.X}) {
					left[s] = true
					order = append(order, s)
				}
			}
		}
	}
	var all [][]script.Cell
	for _, first := range order {
		if !left[first] {
			continue
		}
		var loop []script.Cell
		for at := first; ; {
			delete(left, at)
			next := script.Cell{X: at.from.X + at.way.X, Y: at.from.Y + at.way.Y}
			// To the right first, which stays with the same cell if two only share a corner.
			right := script.Cell{X: -at.way.Y, Y: at.way.X}
			turned := side{next, right}
			for _, way := range []script.Cell{right, at.way, {X: at.way.Y, Y: -at.way.X}} {
				if s := (side{next, way}); left[s] || s == first {
					turned = s
					break
				}
			}
			if turned.way != at.way {
				loop = append(loop, next)
			}
			if at = turned; at == first {
				break
			}
		}
		all = append(all, loop)
	}
	return all
}

// tops returns the ends of the upper sides of rows of cells.
func tops(columns, rows int, ledge func(script.Cell) bool) [][2]script.Cell {
	var all [][2]script.Cell
	for y := range rows {
		for x := 0; x < columns; x++ {
			from := x
			for x < columns && ledge(script.Cell{X: x, Y: y}) {
				x++
			}
			if x > from {
				all = append(all, [2]script.Cell{{X: from, Y: y}, {X: x, Y: y}})
			}
		}
	}
	return all
}

// inTiles looks at the cells that the colliders of something cover.
func (w *World) inTiles(on script.Subject, group script.TileGroupRef) bool {
	_, t, ok := w.here(on)
	if !ok || t == nil {
		return false
	}
	in := w.now()
	at := in.of(t.on)
	pose := rigid(at.own.at, at.angle)
	for _, m := range w.maps {
		place := in.of(m.on).own
		back, ok := place.back()
		if !ok || m.of == t {
			continue
		}
		g := gridOf(m.tiles)
		for _, p := range t.parts {
			if p.form.isMap || p.on.Ref() != on.Ref() && t.id.Ref != on.Ref() {
				continue
			}
			o := p.outline(pose, true)
			first, last := o.on(back).bounds()
			one := w.proxy(o, at.own.at)
			from, to := m.tiles.CellAt(first), m.tiles.CellAt(last)
			for y := max(from.Y, 0); y <= min(to.Y, g.rows-1); y++ {
				for x := max(from.X, 0); x <= min(to.X, g.columns-1); x++ {
					cell := script.Cell{X: x, Y: y}
					if !m.tiles.InGroup(cell, group) {
						continue
					}
					box := w.proxy(through(place, g.box(cell, script.Cell{X: x + 1, Y: y + 1})...), at.own.at)
					if far, _ := distance(one, box); far == 0 {
						return true
					}
				}
			}
		}
	}
	return false
}

// on returns the outline as something else has it. Its radius becomes the largest it can be.
func (o outline) on(m matrix) outline {
	out := through(m, o.points...)
	out.radius = o.radius * math.Hypot(m.x.Length(), m.y.Length())
	return out
}

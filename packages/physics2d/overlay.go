package physics2d

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// The colors of the overlay.
var (
	solidColor  = script.Color{R: 0.3, G: 0.95, B: 0.45, A: 1}
	sensorColor = script.Color{R: 1, G: 0.8, B: 0.2, A: 1} // of what stops nothing
)

// Overlays shows in the editor what can be touched.
func (w *World) Overlays() []script.Overlay {
	return []script.Overlay{{Name: "Colliders", For: []any{Collider{}, Tiles{}}, Draw: w.draw}}
}

// draw goes by the components alone and leaves Box2D as it is, so it is right at any time, also
// before the first update.
func (w *World) draw(game script.Game, lines script.Lines) {
	in := w.framesIn(game)
	for e, c := range script.All[Collider](game) {
		if !lines.About(e) {
			continue
		}
		at := in.of(e)
		back, ok := at.parent.back()
		if !at.there || !ok {
			continue
		}
		thing := at
		if at.body.IsSet() {
			thing = in.known[at.body]
		}
		p := part{form: form{collider: *c}}
		p.form.place(thing, at, w.settings.Meter)
		if !w.isLarge(p.form) {
			continue
		}
		lines.Color(solidColor)
		if c.Sensor {
			lines.Color(sensorColor)
		}
		if o := p.outline(back.mul(thing.pose()), false); c.Shape != ShapeCircle {
			lines.Loop(o.points...)
		} else if x, y := back.x.Length(), back.y.Length(); math.Abs(x-y) < 1e-6*x {
			lines.Circle(o.points[0], o.radius*x)
		} else {
			// It stays round when its parent is stretched, but not as that sees it.
			middle, around := thing.pose().apply(p.form.middle), make([]script.Vec2, 48)
			for i := range around {
				around[i] = back.apply(middle.Add(script.FromAngle(float64(i) * 360 / float64(len(around))).Mul(o.radius)))
			}
			lines.Loop(around...)
		}
	}
	lines.Color(solidColor)
	drawn := map[script.EntityRef]tileLines{}
	for e, tiles := range script.All[Tiles](game) {
		m, ok := e.Map()
		if !ok || !lines.About(e) {
			continue
		}
		at := in.of(e)
		back, ok := at.parent.back()
		g := gridOf(m)
		if !at.there || !ok || !w.hasTiles(g, at.own) {
			continue
		}
		known := w.drawn[e.Ref()]
		if version := m.Version(); known.version != version || known.tiles != *tiles {
			known = linesOf(g, m, *tiles)
			known.version = version
		}
		drawn[e.Ref()] = known
		place := back.mul(at.own)
		for _, loop := range known.loops {
			lines.Loop(through(place, loop...).points...)
		}
		for _, path := range known.paths {
			lines.Path(through(place, path...).points...)
		}
	}
	w.drawn = drawn
}

// tileLines are around the solid tiles of a map, and on its ledges and its sides. They are kept,
// because looking at every tile takes long.
type tileLines struct {
	version      any
	tiles        Tiles
	loops, paths [][]script.Vec2
}

func linesOf(g grid, m script.Map, tiles Tiles) tileLines {
	t := tileLines{tiles: tiles}
	corners := func(cells ...script.Cell) []script.Vec2 {
		all := make([]script.Vec2, len(cells))
		for i, c := range cells {
			all[i] = g.corner(c)
		}
		return all
	}
	for _, loop := range outlines(g.columns, g.rows, inGroup(m, tiles.Solid)) {
		t.loops = append(t.loops, corners(loop...))
	}
	for _, run := range tops(g.columns, g.rows, inGroup(m, tiles.Ledge)) {
		t.paths = append(t.paths, corners(run[:]...))
	}
	topLeft, topRight := script.Cell{}, script.Cell{X: g.columns}
	bottomLeft, bottomRight := script.Cell{Y: g.rows}, script.Cell{X: g.columns, Y: g.rows}
	for _, side := range []struct {
		there    bool
		from, to script.Cell
	}{
		{tiles.Left, topLeft, bottomLeft}, {tiles.Right, topRight, bottomRight},
		{tiles.Top, topLeft, topRight}, {tiles.Bottom, bottomLeft, bottomRight},
	} {
		if side.there {
			t.paths = append(t.paths, corners(side.from, side.to))
		}
	}
	return t
}

package physics2d

import (
	"cmp"
	"math"
	"slices"

	b2 "github.com/dhannyell/box2d-go"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// part is a Collider or a Tiles, as shapes of the thing that it belongs to.
type part struct {
	on     script.Entity // the one with the component
	of     *thing
	frame  frame
	form   form
	tiles  script.Map // of a Tiles
	made   bool       // it has its shapes
	shapes []b2.ShapeId
	chains []b2.ChainId
	twin   b2.ShapeId                    // see makeShapes
	ledges map[b2.ShapeId][2]script.Vec2 // the shapes that are ledges, and the ends of their top
	groups uint64                        // see regroup
	round  int
}

// form is everything that the shapes of a part depend on. Places are as its thing has them.
type form struct {
	collider       Collider
	corners, slim  [4]script.Vec2 // of a box; slim is a skin smaller
	middle         script.Vec2    // of a circle
	radius, slight float64        // slight is a skin smaller

	isMap   bool
	tiles   Tiles
	version any // of the map
	placed  matrix
}

// skin is how much smaller a shape is while it looks where it can go, in meters. What starts
// in touch with something would stop at once.
const skin = 0.0156

// slop is how far apart Box2D sees things as touching, in meters.
const slop = 0.005

// same says if two forms are, but for the hair by which calculating differs.
func (f form) same(g form, hair float64) bool {
	if f.collider != g.collider || f.isMap != g.isMap || f.tiles != g.tiles || f.version != g.version {
		return false
	}
	for i := range f.corners {
		if f.corners[i].Distance(g.corners[i]) > hair {
			return false
		}
	}
	return f.middle.Distance(g.middle) < hair && math.Abs(f.radius-g.radius) < hair && (!f.isMap ||
		f.placed.at.Distance(g.placed.at) < hair && f.placed.x.Distance(g.placed.x) < 1e-6 && f.placed.y.Distance(g.placed.y) < 1e-6)
}

// place works out where the shapes are on the thing.
func (f *form) place(thing, on frame, meter float64) {
	back, _ := thing.pose().back()
	f.placed = back.mul(on.own)
	c := f.collider
	switch {
	case f.isMap:
	case c.Shape == ShapeCircle:
		f.middle = f.placed.apply(c.Offset)
		f.radius = c.Size.X / 2 * max(f.placed.x.Length(), f.placed.y.Length())
		f.slight = max(f.radius-skin*meter, f.radius/2)
	default:
		half := c.Size.Mul(0.5)
		slim := script.Vec2{
			X: max(half.X-skin*meter/f.placed.x.Length(), half.X/2),
			Y: max(half.Y-skin*meter/f.placed.y.Length(), half.Y/2),
		}
		for i, side := range [4]script.Vec2{{X: -1, Y: -1}, {X: 1, Y: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}} {
			f.corners[i] = f.placed.apply(c.Offset.Add(script.Vec2{X: half.X * side.X, Y: half.Y * side.Y}))
			f.slim[i] = f.placed.apply(c.Offset.Add(script.Vec2{X: slim.X * side.X, Y: slim.Y * side.Y}))
		}
	}
}

// addPart makes or updates what a component adds to its thing.
func (w *World) addPart(e script.Entity, at frame, f form) *part {
	t := w.things[at.body]
	if !at.body.IsSet() {
		if t = w.things[e.Ref()]; t == nil || t.round != w.round {
			t = w.thing(e, nil, at)
		}
	}
	f.place(t.frame, at, w.settings.Meter)
	var p *part
	if i := slices.IndexFunc(t.parts, func(p *part) bool {
		return p.round != w.round && p.form.isMap == f.isMap && p.on.Ref() == e.Ref()
	}); i >= 0 {
		p = t.parts[i]
		if !p.form.same(f, 1e-5*w.settings.Meter) {
			w.dropShapes(p)
			p.form = f
		}
	} else {
		p = &part{of: t, form: f}
		t.parts = append(t.parts, p)
	}
	p.on, p.frame, p.round = e, at, w.round
	return p
}

// dropShapes takes the shapes of a part away. It touches nothing then.
func (w *World) dropShapes(p *part) {
	for _, chain := range p.chains {
		for _, id := range segments(chain) {
			delete(w.parts, id)
		}
		b2.DestroyChain(chain)
	}
	for _, id := range p.shapes {
		delete(w.parts, id)
		b2.DestroyShape(id, false)
	}
	before := len(w.live)
	w.live = slices.DeleteFunc(w.live, func(c contact) bool { return c.a == p || c.b == p })
	w.changed = w.changed || len(w.live) != before
	p.made, p.shapes, p.chains, p.twin, p.ledges = false, nil, nil, b2.ShapeId{}, nil
}

func segments(chain b2.ChainId) []b2.ShapeId {
	all := make([]b2.ShapeId, chain.GetSegmentCount())
	return all[:chain.GetSegments(all)]
}

// makeShapes gives a thing the shapes that its parts lack.
func (w *World) makeShapes(t *thing) {
	made := false
	for _, p := range t.parts {
		if p.made {
			continue
		}
		p.made, made = true, true
		p.ledges = map[b2.ShapeId][2]script.Vec2{}
		if p.form.isMap {
			w.makeTiles(p)
			continue
		}
		c := p.form.collider
		def := w.shapeDef(p)
		def.IsSensor, def.EnablePreSolveEvents = c.Sensor, c.Ledge
		def.Material.Friction, def.Material.Restitution = q(sane(c.Friction)), q(sane(c.Bounce))
		if c.Sensor {
			def.Density = q(0)
		}
		id, ok := w.makeShape(p, def, 0)
		if !ok {
			continue
		}
		if c.Ledge {
			p.ledges[id] = p.form.top()
		}
		if t.kind == b2.KinematicBody && !c.Sensor {
			// Box2D does not say when steered things meet each other or something fixed. It
			// does for sensors, so they have one of the same form.
			def.IsSensor, def.Density = true, q(0)
			p.twin, _ = w.makeShape(p, def, 2*slop)
		}
	}
	if made && t.kind == b2.DynamicBody {
		t.weigh(t.body.Weight)
		t.handle.SetAwake(true)
	}
}

func (w *World) shapeDef(p *part) b2.ShapeDef {
	def := b2.DefaultShapeDef()
	def.Filter = filterOf(p.groups)
	def.EnableSensorEvents, def.EnableContactEvents, def.EnableCustomFiltering = true, true, true
	def.UpdateBodyMass = false // see weigh
	return def
}

// sane is for the numbers of a component, which a script can have made anything.
func sane(number float64) float64 {
	if !isNumber(script.Vec2{X: number}) {
		return 0
	}
	return number
}

// makeShape makes the shape of a Collider, wider on all sides by some meters. There is none if
// it is too small.
func (w *World) makeShape(p *part, def b2.ShapeDef, wider float64) (id b2.ShapeId, ok bool) {
	f := p.form
	if f.collider.Shape == ShapeCircle {
		if !(f.radius/w.settings.Meter > slop) {
			return id, false
		}
		circle := b2.Circle{Center: w.vector(f.middle), Radius: q(f.radius/w.settings.Meter + wider)}
		id = b2.CreateCircleShape(p.of.handle, &def, &circle)
	} else if id, ok = w.makePolygon(p, def, f.corners[:], wider); !ok {
		return id, false
	}
	p.shapes = append(p.shapes, id)
	w.parts[id] = p
	return id, true
}

func (w *World) makePolygon(p *part, def b2.ShapeDef, corners []script.Vec2, wider float64) (id b2.ShapeId, ok bool) {
	hull := b2.ComputeHull(w.vectors(corners))
	if hull.Count < 3 {
		return id, false
	}
	polygon := b2.MakePolygon(&hull, q(wider))
	return b2.CreatePolygonShape(p.of.handle, &def, &polygon), true
}

func (w *World) vectors(all []script.Vec2) []b2.Vec2 {
	out := make([]b2.Vec2, len(all))
	for i, v := range all {
		out[i] = w.vector(v)
	}
	return out
}

// top returns the ends of the highest side of something that is not turned.
func (f form) top() [2]script.Vec2 {
	if f.collider.Shape == ShapeCircle {
		high := f.middle.Sub(script.Vec2{Y: f.radius})
		return [2]script.Vec2{high, high}
	}
	corners := f.corners
	slices.SortFunc(corners[:], func(a, b script.Vec2) int { return cmp.Compare(a.Y, b.Y) })
	return [2]script.Vec2{corners[0], corners[1]}
}

// regroup finds out who is in the groups that something goes through. Box2D does not decide by
// these bits: see passes. But when they change, it looks again at what meets.
func (w *World) regroup() {
	for _, t := range w.order {
		for _, p := range t.parts {
			if name := p.form.collider.Through; name != "" && w.groups[name] == 0 {
				w.groups[name] = 2 << (len(w.groups) % 63)
			}
		}
	}
	if len(w.groups) == 0 {
		return
	}
	for _, t := range w.order {
		for _, p := range t.parts {
			var groups uint64
			for name, bit := range w.groups {
				if p.in(name) {
					groups |= bit
				}
			}
			if groups == p.groups {
				continue
			}
			p.groups = groups
			for _, id := range p.shapes {
				id.SetFilter(filterOf(groups))
			}
			for _, chain := range p.chains {
				for _, id := range segments(chain) {
					id.SetFilter(filterOf(groups))
				}
			}
		}
	}
}

func filterOf(groups uint64) b2.Filter {
	f := b2.DefaultFilter()
	f.CategoryBits, f.MaskBits = 1|groups, math.MaxUint64
	return f
}

func (p *part) in(group string) bool { return p.on.InGroup(group) || p.of.on.InGroup(group) }

// passes says if one of two parts goes through a group that the other is in.
func (p *part) passes(other *part) bool {
	mine, its := p.form.collider.Through, other.form.collider.Through
	return mine != "" && other.in(mine) || its != "" && p.in(its)
}

// outline is a shape in the world: points, and how far it reaches around them.
type outline struct {
	points []script.Vec2
	radius float64
}

// outline returns the shape of a Collider when its thing is at a place.
func (p *part) outline(pose matrix, slim bool) outline {
	f := p.form
	if f.collider.Shape == ShapeCircle {
		radius := f.radius
		if slim {
			radius = f.slight
		}
		return outline{[]script.Vec2{pose.apply(f.middle)}, radius}
	}
	corners := f.corners
	if slim {
		corners = f.slim
	}
	return through(pose, corners[:]...)
}

func through(m matrix, points ...script.Vec2) outline {
	o := outline{points: make([]script.Vec2, len(points))}
	for i, point := range points {
		o.points[i] = m.apply(point)
	}
	return o
}

// outlineOf is outline for one shape of any part.
func (w *World) outlineOf(p *part, id b2.ShapeId, pose matrix, slim bool) outline {
	if !p.form.isMap {
		return p.outline(pose, slim)
	}
	if id.GetType() == b2.ChainSegmentShape {
		s := id.GetChainSegment().Segment
		return through(pose, w.units(s.Point1), w.units(s.Point2))
	}
	polygon := id.GetPolygon()
	o := outline{}
	for _, v := range polygon.Vertices[:polygon.Count] {
		o.points = append(o.points, pose.apply(w.units(v)))
	}
	return o
}

func (o outline) bounds() (first, last script.Vec2) {
	first, last = o.points[0], o.points[0]
	for _, p := range o.points {
		first = script.Vec2{X: min(first.X, p.X), Y: min(first.Y, p.Y)}
		last = script.Vec2{X: max(last.X, p.X), Y: max(last.Y, p.Y)}
	}
	around := script.Vec2{X: o.radius, Y: o.radius}
	return first.Sub(around), last.Add(around)
}

// proxy is an outline for Box2D, counted from a place.
func (w *World) proxy(o outline, from script.Vec2) b2.ShapeProxy {
	points := make([]b2.Vec2, len(o.points))
	for i, p := range o.points {
		points[i] = w.vector(p.Sub(from))
	}
	return b2.MakeProxy(points, w.length(o.radius))
}

// distance returns how far it is between two shapes, in meters, and the direction from the
// first to the second. It is 0 if they are in each other.
func distance(from, to b2.ShapeProxy) (meters float64, way script.Vec2) {
	out := b2.ComputeShapeDistance(&b2.DistanceInput{
		ProxyA: from, ProxyB: to, Transform: b2.TransformIdentity(), UseRadii: true,
	}, &b2.SimplexCache{}, nil)
	return number(out.Distance), script.Vec2{X: number(out.Normal.X), Y: number(out.Normal.Y)}
}

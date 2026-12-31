package physics2d

import (
	"cmp"
	"math"
	"slices"

	b2 "github.com/dhannyell/box2d-go"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func (w *World) walk(e script.Entity, by script.Vec2) Hit {
	t := w.find(e)
	if t == nil { // hidden, so nothing is in its way
		e.SetPosition(e.Position().Add(by))
		return Hit{}
	}
	at := w.now().of(e)
	var hit Hit
	if by.X != 0 {
		moved, stopped := w.slide(t, at, script.Vec2{X: by.X}, nil)
		at = at.moved(moved)
		hit.Left, hit.Right = stopped != nil && by.X < 0, stopped != nil && by.X > 0
	}
	t.walked, t.ground = w.update, nil
	if by.Y != 0 {
		moved, stopped := w.slide(t, at, script.Vec2{Y: by.Y}, nil)
		at = at.moved(moved)
		hit.Top, hit.Bottom = stopped != nil && by.Y < 0, stopped != nil && by.Y > 0
		if hit.Bottom {
			hit.On, t.ground = stopped.on, stopped.of
		}
	}
	e.SetPosition(at.at)
	return hit
}

// slide returns how far a thing gets on a straight way, and what stops it. The way is one as
// its Position has it, and so is the result.
func (w *World) slide(t *thing, at frame, by script.Vec2, not *thing) (moved script.Vec2, stopped *part) {
	way := at.parent.turn(by)
	length := way.Length()
	if length == 0 || !isNumber(way) {
		return by, nil
	}
	along := way.Unit()
	// It looks a skin further than it goes, because it is a skin smaller meanwhile.
	margin := skin * w.settings.Meter
	least := length
	pose, bottom := at.pose(), math.NaN()
	for _, p := range t.parts {
		if p.form.isMap || p.form.collider.Sensor || !p.made {
			continue
		}
		origin := at.own.at
		proxy := w.proxy(p.outline(pose, true), origin)
		in := map[b2.ShapeId]bool{}
		w.space.OverlapShape(w.place(origin), &proxy, b2.DefaultQueryFilter(), func(id b2.ShapeId) bool {
			in[id] = true
			return true
		})
		w.space.CastShape(w.place(origin), &proxy, w.vector(along.Mul(length+margin)), b2.DefaultQueryFilter(),
			func(id b2.ShapeId, _ b2.Pos, _ b2.Vec2, fraction b2.Q) b2.Q {
				other := w.parts[id]
				if in[id] || other == nil || !w.blocks(p, other, id) || other.of == not {
					return q(-1)
				}
				if top, ok := w.topOf(other, id); ok {
					if math.IsNaN(bottom) {
						bottom = t.lowest(pose)
					}
					if along.Y < 0.7 || bottom > top+ledgeDepth*w.settings.Meter {
						return q(-1)
					}
				}
				free := max(number(fraction)*(length+margin)-margin+slop*w.settings.Meter, 0)
				if free < least {
					least, stopped = free, other
				}
				return fraction
			})
	}
	return by.Mul(least / length), stopped
}

// blocks says if a shape is something solid that does not belong to the same thing.
func (w *World) blocks(p, other *part, id b2.ShapeId) bool {
	return other.of != p.of && !other.form.collider.Sensor && id != other.twin && !p.passes(other)
}

// topOf returns how high a ledge is, or false if a shape is none.
func (w *World) topOf(p *part, id b2.ShapeId) (float64, bool) {
	ends, ok := p.ledges[id]
	if !ok {
		return 0, false
	}
	pose := p.of.pose(w)
	return min(pose.apply(ends[0]).Y, pose.apply(ends[1]).Y), true
}

// ride moves what stands on something steered along with it, and picks up what something
// steered comes up against from below.
func (w *World) ride() {
	rising := 0.0
	for _, t := range w.order {
		if t.kind == b2.KinematicBody {
			rising = max(rising, -t.by.Y)
		}
	}
	for _, t := range w.order {
		if t.kind != b2.KinematicBody || t.walked != w.update {
			continue
		}
		if t.ground == nil && rising > 0 {
			w.pickUp(t, rising)
			continue
		}
		if t.ground == nil || t.ground.kind != b2.KinematicBody || t.ground.round != w.round || t.ground.by == (script.Vec2{}) {
			continue
		}
		back, ok := t.frame.parent.back()
		if !ok {
			continue
		}
		at := t.frame
		for _, by := range []script.Vec2{{X: t.ground.by.X}, {Y: t.ground.by.Y}} {
			if by != (script.Vec2{}) {
				moved, _ := w.slide(t, at, back.turn(by), t.ground)
				at = at.moved(moved)
			}
		}
		w.carry(t, at)
	}
}

// carry moves a steered thing on while the World is at work.
func (w *World) carry(t *thing, to frame) {
	t.by = t.by.Add(to.own.at.Sub(t.frame.own.at))
	t.on.SetPosition(to.at)
	t.frame, t.at = to, to.at
}

// pickUp puts a thing on what will have come up to it at the end of the step.
func (w *World) pickUp(t *thing, rising float64) {
	pose, margin := t.frame.pose(), skin*w.settings.Meter
	up := 0.0
	for _, p := range t.parts {
		if p.form.isMap || p.form.collider.Sensor || !p.made {
			continue
		}
		origin := t.frame.own.at
		proxy := w.proxy(p.outline(pose, true), origin)
		w.space.CastShape(w.place(origin), &proxy, w.vector(script.Vec2{Y: rising + margin}), b2.DefaultQueryFilter(),
			func(id b2.ShapeId, _ b2.Pos, normal b2.Vec2, fraction b2.Q) b2.Q {
				other := w.parts[id]
				if other == nil || other.of.by.Y >= 0 || number(normal.Y) > -0.7 || !w.blocks(p, other, id) {
					return q(-1)
				}
				free := number(fraction)*(rising+margin) - margin + slop*w.settings.Meter
				if in := -other.of.by.Y - free; in > up {
					up, t.ground = in, other.of
				}
				return q(1)
			})
	}
	if back, ok := t.frame.parent.back(); ok && up > 0 {
		moved, _ := w.slide(t, t.frame, back.turn(script.Vec2{Y: -up}), t.ground)
		w.carry(t, t.frame.moved(moved))
	}
}

// near finds what has a Collider within a distance.
func (w *World) near(on script.Subject, radius float64) []script.Entity {
	at, mine, ok := w.here(on)
	if !ok || radius < 0 {
		return nil
	}
	type found struct {
		e   script.Entity
		far float64
	}
	var all []found
	point := w.proxy(outline{points: []script.Vec2{at.own.at}}, at.own.at)
	proxy := w.proxy(outline{[]script.Vec2{at.own.at}, radius}, at.own.at)
	w.space.OverlapShape(w.place(at.own.at), &proxy, b2.DefaultQueryFilter(), func(id b2.ShapeId) bool {
		p := w.parts[id]
		if p == nil || p.form.isMap || id == p.twin || p.on.Ref() == on.Ref() || mine != nil && p.of == mine || w.ignores(on, mine, p) {
			return true
		}
		far, _ := distance(point, w.proxy(p.outline(p.of.pose(w), false), at.own.at))
		if i := slices.IndexFunc(all, func(f found) bool { return f.e.Ref() == p.on.Ref() }); i >= 0 {
			all[i].far = min(all[i].far, far)
		} else {
			all = append(all, found{p.on, far})
		}
		return true
	})
	slices.SortStableFunc(all, func(a, b found) int {
		return cmp.Or(cmp.Compare(a.far, b.far), cmp.Compare(a.e.Ref().String(), b.e.Ref().String()))
	})
	var entities []script.Entity
	for _, f := range all {
		entities = append(entities, f.e)
	}
	return entities
}

// ignores says if something goes through a part: all of its colliders do.
func (w *World) ignores(on script.Subject, t *thing, other *part) bool {
	if t == nil || len(t.parts) == 0 {
		return false
	}
	for _, p := range t.parts {
		if !p.passes(other) {
			return false
		}
	}
	return true
}

func (w *World) ray(on script.Subject, to script.Vec2) (RayHit, bool) {
	at, mine, ok := w.here(on)
	if !ok {
		return RayHit{}, false
	}
	back, ok := at.parent.back()
	way := at.parent.apply(to).Sub(at.own.at)
	if !ok || way.Length() == 0 || !isNumber(way) {
		return RayHit{}, false
	}
	var hit RayHit
	w.space.CastRay(w.place(at.own.at), w.vector(way), b2.DefaultQueryFilter(),
		func(id b2.ShapeId, _ b2.Pos, normal b2.Vec2, fraction b2.Q) b2.Q {
			p := w.parts[id]
			if p == nil || p.form.collider.Sensor || id == p.twin || p.on.Ref() == on.Ref() || mine != nil && p.of == mine || w.ignores(on, mine, p) {
				return q(-1)
			}
			hit = RayHit{
				Entity: p.on,
				At:     back.apply(at.own.at.Add(way.Mul(number(fraction)))),
				Normal: back.turn(w.units(normal)).Unit(),
			}
			return fraction
		})
	return hit, hit.Entity != nil
}

// here returns where something is, and the thing that it belongs to, or nil.
func (w *World) here(on script.Subject) (at frame, t *thing, ok bool) {
	e, ok := on.Game().Entity(on.Ref())
	if !ok {
		return at, nil, false
	}
	if t = w.above(e); t == nil {
		w.find(on)
		t = w.above(e)
	}
	at = w.now().of(e)
	return at, t, isNumber(at.own.at)
}

// above returns the thing that an entity is or belongs to, or nil.
func (w *World) above(e script.Entity) *thing {
	if t := w.things[whoIs(e)]; t != nil {
		return t
	}
	for up, ok := e.Parent(); ok; up, ok = up.Parent() {
		if t := w.things[whoIs(up)]; t != nil && t.body != nil { // what is fixed has no children
			return t
		}
	}
	return nil
}

package physics2d

import (
	"math"
	"slices"

	b2 "github.com/dhannyell/box2d-go"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// ledgeDepth is how far something can be below the top of a ledge and still be stopped by it, in
// meters.
const ledgeDepth = 0.05

// contact is two shapes that touch.
type contact struct {
	a, b           *part
	shapeA, shapeB b2.ShapeId
	noticed        bool        // by the twin of a, see makeShapes
	way            script.Vec2 // from b to a, or zero if one is a sensor
	speed          float64
}

// meeting is what one entity knows about another that it touches.
type meeting struct {
	to    script.EntityRef // the entity that knows it
	id    script.EntityRef // the other
	other script.Entity
	way   script.Vec2
	speed float64
}

// pair is a meeting in saved games.
type pair struct{ To, Other script.EntityRef }

// measure finds out how high ledges are, and how low what may land on them.
func (w *World) measure() {
	w.tops = map[b2.ShapeId]float64{}
	for _, t := range w.order {
		for _, p := range t.parts {
			for id, ends := range p.ledges {
				pose := t.pose(w)
				w.tops[id] = min(pose.apply(ends[0]).Y, pose.apply(ends[1]).Y)
			}
		}
	}
	if len(w.tops) == 0 {
		return
	}
	for _, t := range w.order {
		if t.kind != b2.StaticBody {
			t.bottom = t.lowest(t.pose(w))
		}
	}
}

// lowest returns how low a thing reaches from a place.
func (t *thing) lowest(pose matrix) float64 {
	y := math.Inf(-1)
	for _, p := range t.parts {
		if !p.form.isMap && !p.form.collider.Sensor {
			o := p.outline(pose, false)
			for _, point := range o.points {
				y = max(y, point.Y+o.radius)
			}
		}
	}
	return y
}

// stops says if two shapes stop each other now. A ledge stops only what was above it when the
// step began.
func (w *World) stops(a, b b2.ShapeId, normal b2.Vec2) bool {
	one, other := w.parts[a], w.parts[b]
	if one == nil || other == nil {
		return true
	}
	upright := math.Abs(number(normal.Y)) > 0.7
	if top, ok := w.tops[a]; ok && !(upright && w.lands(other.of, one.of, top)) {
		return false
	}
	top, ok := w.tops[b]
	return !ok || upright && w.lands(one.of, other.of, top)
}

// lands says if a thing is above the top of a ledge and does not go up through it.
func (w *World) lands(t, ledge *thing, top float64) bool {
	const slow = 0.1 // meters per second, for what trembles
	return t.bottom <= top+ledgeDepth*w.settings.Meter && t.going.Y-ledge.going.Y > -slow*w.settings.Meter
}

// collect reads from Box2D what began and what ended in the last step.
func (w *World) collect() {
	events, sensed := w.space.GetContactEvents(), w.space.GetSensorEvents()
	ended := map[[2]b2.ShapeId]bool{}
	for _, e := range events.EndEvents {
		ended[[2]b2.ShapeId{e.ShapeIdA, e.ShapeIdB}] = true
	}
	for _, e := range sensed.EndEvents {
		ended[[2]b2.ShapeId{e.SensorShapeId, e.VisitorShapeId}] = true
	}
	if len(ended) > 0 {
		w.live = slices.DeleteFunc(w.live, func(c contact) bool { return ended[[2]b2.ShapeId{c.shapeA, c.shapeB}] })
		w.changed = true
	}
	for _, e := range events.BeginEvents {
		a, b := w.parts[e.ShapeIdA], w.parts[e.ShapeIdB]
		if a == nil || b == nil || !e.ContactId.IsValid() {
			continue
		}
		way := w.units(e.ContactId.GetData().Manifold.Normal).Unit().Mul(-1)
		w.live = append(w.live, contact{
			a: a, b: b, shapeA: e.ShapeIdA, shapeB: e.ShapeIdB,
			way: way, speed: math.Abs(a.of.going.Sub(b.of.going).Dot(way)),
		})
		w.changed = true
	}
	for _, e := range sensed.BeginEvents {
		a, b := w.parts[e.SensorShapeId], w.parts[e.VisitorShapeId]
		if a == nil || b == nil || a.of == b.of || e.VisitorShapeId == b.twin || a.of.kind == b2.StaticBody && b.of.kind == b2.StaticBody {
			continue
		}
		c := contact{a: a, b: b, shapeA: e.SensorShapeId, shapeB: e.VisitorShapeId, speed: a.of.going.Distance(b.of.going)}
		if c.noticed = a.twin == c.shapeA; c.noticed {
			if b.of.kind == b2.DynamicBody || b.form.collider.Sensor {
				continue // that is noticed already
			}
			c.way = w.way(a, b, c.shapeB)
			c.speed = math.Abs(a.of.going.Sub(b.of.going).Dot(c.way))
		}
		w.live = append(w.live, c)
		w.changed = true
	}
}

// way returns the direction from a shape of b to a, which touch.
func (w *World) way(a, b *part, shape b2.ShapeId) script.Vec2 {
	// A skin smaller, they are apart.
	pose := a.of.pose(w)
	own, other := a.outline(pose, true), w.outlineOf(b, shape, b.of.pose(w), true)
	if far, way := distance(w.proxy(other, pose.at), w.proxy(own, pose.at)); far > 0 {
		return way.Unit()
	}
	// They are in each other: it is the shortest way out.
	first, last := own.bounds()
	from, to := other.bounds()
	apart := first.Add(last).Sub(from.Add(to)).Mul(0.5)
	deep := last.Sub(first).Add(to.Sub(from)).Mul(0.5)
	if deep.X-math.Abs(apart.X) < deep.Y-math.Abs(apart.Y) {
		return script.Vec2{X: math.Copysign(1, apart.X)}
	}
	return script.Vec2{Y: math.Copysign(1, apart.Y)}
}

// counts says if a contact is one for scripts. What has only gone through a ledge from below
// has not touched it.
func (w *World) counts(c contact) bool {
	if !c.noticed {
		return true
	}
	for id := range c.a.ledges { // of the shape that its twin is for
		if !w.lands(c.b.of, c.a.of, w.tops[id]) {
			return false
		}
	}
	top, ok := w.tops[c.shapeB]
	return !ok || w.lands(c.a.of, c.b.of, top)
}

// tell sends Touched and Parted for what has changed.
func (w *World) tell(game script.Game) {
	w.before = w.before[:0]
	for _, m := range w.meetings {
		w.before = append(w.before, pair{m.to, m.id})
	}
	ledges := len(w.tops) > 0 && slices.ContainsFunc(w.live, func(c contact) bool { return c.noticed })
	if !w.changed && !ledges && w.update > 0 {
		return
	}
	w.changed = false
	if ledges {
		w.measure() // the step has moved them
	}
	var now []meeting
	known := map[pair]bool{}
	add := func(c contact, to script.Entity, frame frame, other script.Entity, way script.Vec2) {
		id := pair{to.Ref(), other.Ref()}
		if known[id] {
			return
		}
		known[id] = true
		if back, ok := frame.parent.back(); ok {
			way = back.turn(way).Unit()
		}
		now = append(now, meeting{id.To, id.Other, other, way, c.speed})
	}
	for _, c := range w.live {
		if !w.counts(c) {
			continue
		}
		for _, side := range []struct {
			p, other *part
			way      script.Vec2
		}{{c.a, c.b, c.way}, {c.b, c.a, c.way.Mul(-1)}} {
			add(c, side.p.on, side.p.frame, side.other.on, side.way)
			if side.p.on.Ref() != side.p.of.id {
				add(c, side.p.of.on, side.p.of.frame, side.other.on, side.way)
			}
		}
	}
	had := map[pair]bool{}
	for _, m := range w.meetings {
		had[pair{m.to, m.id}] = true
		if known[pair{m.to, m.id}] {
			continue
		}
		if m.other == nil { // from a saved game
			m.other, _ = game.Entity(m.id)
		}
		if m.other != nil {
			game.Send(m.to, Parted{m.other})
		}
	}
	for _, m := range now {
		if !had[pair{m.to, m.id}] {
			game.Send(m.to, Touched{m.other, m.way, m.speed})
		}
	}
	w.meetings = now
}

func (w *World) touching(on script.Subject) []script.Entity {
	w.find(on)
	var all []script.Entity
	for _, m := range w.meetings {
		if m.to != on.Ref() {
			continue
		}
		if other, ok := on.Game().Entity(m.id); ok {
			all = append(all, other)
		}
	}
	return all
}

func (w *World) onGround(on script.Subject) bool {
	t := w.find(on)
	if t == nil {
		return false
	}
	if w.update == 0 {
		return w.resting[t.id]
	}
	return w.rests(t)
}

// rests says if a thing stands on something.
func (w *World) rests(t *thing) bool {
	if t.kind != b2.DynamicBody {
		return t.ground != nil && w.update-t.walked <= 1
	}
	data := make([]b2.ContactData, t.handle.GetContactCapacity())
	for _, c := range data[:t.handle.GetContactData(data)] {
		up := number(c.Manifold.Normal.Y) // from the first to the second, and up is less than 0
		if p := w.parts[c.ShapeIdB]; p != nil && p.of != t {
			up = -up
		}
		if up < -0.5 {
			return true
		}
	}
	return false
}

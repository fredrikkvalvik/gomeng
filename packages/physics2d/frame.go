package physics2d

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// matrix turns places as an entity has them into places in the world.
type matrix struct{ x, y, at script.Vec2 } // where 1, 0 and 0, 1 go, and the middle

var world = matrix{x: script.Vec2{X: 1}, y: script.Vec2{Y: 1}}

// rigid only turns and moves.
func rigid(at script.Vec2, degrees float64) matrix {
	straight := script.FromAngle(degrees)
	return matrix{straight, script.Vec2{X: -straight.Y, Y: straight.X}, at}
}

func (m matrix) apply(p script.Vec2) script.Vec2 { return m.turn(p).Add(m.at) }

// turn is apply for a direction or a speed.
func (m matrix) turn(v script.Vec2) script.Vec2 { return m.x.Mul(v.X).Add(m.y.Mul(v.Y)) }

func (m matrix) mul(n matrix) matrix { return matrix{m.turn(n.x), m.turn(n.y), m.apply(n.at)} }

// flips says if left and right have changed places, or up and down.
func (m matrix) flips() bool { return m.x.X*m.y.Y < m.x.Y*m.y.X }

// back returns the opposite, or false if the matrix makes everything flat.
func (m matrix) back() (matrix, bool) {
	area := m.x.X*m.y.Y - m.x.Y*m.y.X
	if math.Abs(area) < 1e-12 {
		return world, false
	}
	b := matrix{x: script.Vec2{X: m.y.Y, Y: -m.x.Y}.Mul(1 / area), y: script.Vec2{X: -m.y.X, Y: m.x.X}.Mul(1 / area)}
	b.at = b.turn(m.at).Mul(-1)
	return b, true
}

// frame is where an entity is.
type frame struct {
	at     script.Vec2      // its Position
	parent matrix           // of what that counts from
	own    matrix           // of what moves with it
	angle  float64          // in the world
	depth  int              // how many parents it has
	run    string           // of its scene, see who
	body   script.EntityRef // the entity with the closest Body, itself or a parent, or empty
	there  bool             // it is not hidden, and has numbers for a place
}

// pose is where Box2D has it: without its scale, which is in the shapes.
func (f frame) pose() matrix { return rigid(f.own.at, f.angle) }

func (f frame) moved(by script.Vec2) frame {
	f.at = f.at.Add(by)
	f.own.at = f.parent.apply(f.at)
	return f
}

// frames works out where entities are, once for each.
type frames struct {
	bodies map[script.EntityRef]*Body // by their entity
	far    float64                    // nothing can be further away than this
	known  map[script.EntityRef]frame
}

// now is for where entities are at the moment.
func (w *World) now() frames { return frames{far: math.Inf(1), known: map[script.EntityRef]frame{}} }

// framesIn is for all that has a place in physics.
func (w *World) framesIn(game script.Game) frames {
	f := frames{map[script.EntityRef]*Body{}, 5e4 * w.settings.Meter, map[script.EntityRef]frame{}}
	for e, body := range script.All[Body](game) {
		f.bodies[e.Ref()] = body
	}
	return f
}

func (f frames) of(e script.Entity) frame {
	id := e.Ref()
	if known, ok := f.known[id]; ok {
		return known
	}
	in := frame{at: e.Position(), parent: world, there: true}
	if parent, ok := e.Parent(); ok {
		above := f.of(parent)
		in.parent, in.depth, in.run, in.body, in.there = above.own, above.depth+1, above.run, above.body, above.there
	} else {
		in.run = whoIs(e).Run
	}
	if f.bodies[id] != nil {
		in.body = id
	}
	turned, scale := rigid(in.at, e.Rotation()), e.Scale()
	in.angle = in.parent.turn(turned.x).Angle()
	in.own = in.parent.mul(matrix{turned.x.Mul(scale.X), turned.y.Mul(scale.Y), in.at})
	in.there = in.there && !e.Hidden() && f.has(in.own.at) && f.has(in.own.x) && f.has(in.own.y)
	f.known[id] = in
	return in
}

// has says if a place is one. It is false for what is no number.
func (f frames) has(v script.Vec2) bool { return math.Abs(v.X) < f.far && math.Abs(v.Y) < f.far }

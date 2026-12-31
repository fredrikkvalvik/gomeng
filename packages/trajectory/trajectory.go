// Package trajectory has the way that something takes from one place to another, such as a
// shot, and a tool that draws it in the editor. Give a type of data a field of the type
// Trajectory, and show the entry in a preview with Ends.
package trajectory

import (
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Trajectory says how something gets from one place to another: a shape and a pace, which
// fit any two places. An empty one goes straight, always at the same speed.
type Trajectory struct {
	// Shape has the points on the way, in their order, without the start and the end.
	Shape []Point
	// Sideways turns the arc with the direction, for a game that is seen from above. On the
	// way to the right, it goes up on the screen. Otherwise an arc always goes up.
	Sideways bool
	// Fixed means that the arc is in units. Otherwise it is in parts of the distance, so a
	// longer way has a larger one.
	Fixed bool
	// Speed is how many units it goes in a second, counted along the straight way. So an arc
	// takes as long as a straight shot. It only counts for Time and Time3D.
	Speed float64
	// Pace says how far along the way it is, from 0 to 1, when a part of the time has
	// passed. It has to begin with 0 and to end with 1.
	Pace script.Curve
}

// Point is a place that a Trajectory goes through.
type Point struct {
	Along float64 // how far along the straight way: 0 at the start, 1 at the end, and also before or after those
	// Arc is how far beside the straight way: in units if the trajectory is Fixed, and otherwise
	// in parts of the distance.
	Arc    float64
	Corner bool // the way has a corner here, as where something bounces
}

// Time returns how many seconds it takes to get from one place to the other. Without a Speed,
// that is 0: it is there at once.
func (t Trajectory) Time(from, to script.Vec2) float64 { return t.Time3D(flat(from), flat(to)) }

// Time3D is Time in the 3D world.
func (t Trajectory) Time3D(from, to script.Vec3) float64 {
	if !(t.Speed > 0) { // also if it is not a number
		return 0
	}
	return from.Distance(to) / t.Speed
}

// At returns where something is when a part of its time has passed, from 0 to 1. The end can
// be another place every time, to follow something.
func (t Trajectory) At(part float64, from, to script.Vec2) script.Vec2 {
	at, _ := t.follow(part, flat(from), flat(to), t.across(from, to))
	return script.Vec2{X: at.X, Y: at.Y}
}

// At3D is At in the 3D world.
func (t Trajectory) At3D(part float64, from, to script.Vec3) script.Vec3 {
	at, _ := t.follow(part, from, to, t.across3D(from, to))
	return at
}

// Heading returns the direction in which it goes then, with a length of 1. Its Angle turns
// an arrow that points to the right.
func (t Trajectory) Heading(part float64, from, to script.Vec2) script.Vec2 {
	_, way := t.follow(part, flat(from), flat(to), t.across(from, to))
	return script.Vec2{X: way.X, Y: way.Y}
}

// Heading3D is Heading in the 3D world.
func (t Trajectory) Heading3D(part float64, from, to script.Vec3) script.Vec3 {
	_, way := t.follow(part, from, to, t.across3D(from, to))
	return way
}

func flat(at script.Vec2) script.Vec3 { return script.Vec3{X: at.X, Y: at.Y} }

// across3D returns where an Arc of 1 goes.
func (t Trajectory) across3D(from, to script.Vec3) script.Vec3 {
	way, up := to.Sub(from), script.Vec3{Y: 1}
	if t.Sideways {
		ahead := script.Vec2{X: way.X, Y: way.Z}.Unit()
		up = script.Vec3{X: ahead.Y, Z: -ahead.X}
	}
	return t.sized(up, way.Length())
}

// acrossIn is across3D in a 3D scene, and across in a 2D one.
func (t Trajectory) acrossIn(in3D bool, from, to script.Vec3) script.Vec3 {
	if in3D {
		return t.across3D(from, to)
	}
	return t.across(script.Vec2{X: from.X, Y: from.Y}, script.Vec2{X: to.X, Y: to.Y})
}

// across is across3D in the 2D world, where up is less.
func (t Trajectory) across(from, to script.Vec2) script.Vec3 {
	way, up := to.Sub(from), script.Vec3{Y: -1}
	if t.Sideways {
		ahead := way.Unit()
		up = script.Vec3{X: ahead.Y, Y: -ahead.X}
	}
	return t.sized(up, way.Length())
}

func (t Trajectory) sized(arc script.Vec3, distance float64) script.Vec3 {
	if t.Fixed {
		return arc
	}
	return arc.Mul(distance)
}

// follow returns where it is at a part of its time, and the direction that it goes in.
func (t Trajectory) follow(part float64, from, to, arc script.Vec3) (at, heading script.Vec3) {
	way := to.Sub(from)
	along := min(max(t.Pace.At(part), 0), 1)
	switch {
	case !(part > 0): // also if it is not a number
		along = 0
	case part >= 1:
		along = 1
	}
	if len(t.Shape) == 0 {
		return from.Mix(to, along), way.Unit()
	}
	on, s := t.locate(along, rulerFor(way, arc))
	place, ahead := on.at(s)
	at = from.Add(way.Mul(place.Along)).Add(arc.Mul(place.Arc))
	if along == 1 {
		at = to // exactly
	}
	return at, way.Mul(ahead.Along).Add(arc.Mul(ahead.Arc)).Unit()
}

// The way is worked out on the plane that the shape is drawn on, as a Point has its place,
// and with plain numbers. A dev build interprets this, and there every call takes longer than
// a few sums.

// ruler measures on that plane, where steps along and steps of the arc can have any length.
type ruler struct{ along, both, arc float64 }

func rulerFor(way, arc script.Vec3) ruler { return ruler{way.Dot(way), way.Dot(arc), arc.Dot(arc)} }

func (r ruler) distance(a, b Point) float64 {
	x, y := b.Along-a.Along, b.Arc-a.Arc
	return math.Sqrt(max(0, x*x*r.along+2*x*y*r.both+y*y*r.arc))
}

// piece is the way between two points: a start, and how much the time counts for each axis,
// by itself and to the power of 2 and 3.
type piece struct{ from, one, two, three Point }

// at returns the place after a part of a piece, and the direction there.
func (p piece) at(s float64) (at, ahead Point) {
	at.Along = p.from.Along + s*(p.one.Along+s*(p.two.Along+s*p.three.Along))
	at.Arc = p.from.Arc + s*(p.one.Arc+s*(p.two.Arc+s*p.three.Arc))
	ahead.Along = p.one.Along + s*(2*p.two.Along+3*s*p.three.Along)
	ahead.Arc = p.one.Arc + s*(2*p.two.Arc+3*s*p.three.Arc)
	return at, ahead
}

// pieces returns the way from each point to the next, with the start and the end.
func (t Trajectory) pieces(r ruler) (all []piece) {
	points := append(append(make([]Point, 1, len(t.Shape)+2), t.Shape...), Point{Along: 1})
	last := len(points) - 1
	var leaves Point // how it goes on from the point before, for each unit of the way
	smooth := false
	before := r.distance(points[0], points[1])
	for i := 0; i < last; i++ {
		from, to, long := points[i], points[i+1], before
		var arrives Point
		also := false
		if i+1 < last {
			next := points[i+2]
			before = r.distance(to, next)
			if also = !to.Corner && long > 0 && before > 0; also {
				// The closer point counts for more, so that a short piece does not swing out.
				in, out := before/(long+before)/long, long/(long+before)/before
				arrives.Along = (to.Along-from.Along)*in + (next.Along-to.Along)*out
				arrives.Arc = (to.Arc-from.Arc)*in + (next.Arc-to.Arc)*out
			}
		}
		x, y := to.Along-from.Along, to.Arc-from.Arc
		a, b := Point{Along: leaves.Along * long, Arc: leaves.Arc * long}, Point{Along: arrives.Along * long, Arc: arrives.Arc * long}
		// Where nothing says how it goes on, it bends evenly.
		if !smooth && !also {
			a, b = Point{Along: x, Arc: y}, Point{Along: x, Arc: y}
		} else if !smooth {
			a = Point{Along: 1.5*x - 0.5*b.Along, Arc: 1.5*y - 0.5*b.Arc}
		} else if !also {
			b = Point{Along: 1.5*x - 0.5*a.Along, Arc: 1.5*y - 0.5*a.Arc}
		}
		all = append(all, piece{
			from: from, one: a,
			two:   Point{Along: 3*x - 2*a.Along - b.Along, Arc: 3*y - 2*a.Arc - b.Arc},
			three: Point{Along: a.Along + b.Along - 2*x, Arc: a.Arc + b.Arc - 2*y},
		})
		leaves, smooth = arrives, also
	}
	return all
}

// locate finds a part of the way: the piece that it is in, and how far in that.
func (t Trajectory) locate(along float64, r ruler) (on piece, s float64) {
	const steps = 16 // in each piece; between them, it counts as straight
	all := t.pieces(r)
	far := make([]float64, 1, len(all)*steps+1) // how long the way is until each step
	long := 0.
	for _, p := range all {
		a, b, c, d, e, f := p.one.Along, p.two.Along, p.three.Along, p.one.Arc, p.two.Arc, p.three.Arc
		x, y := 0., 0.
		for step := 1; step <= steps; step++ {
			s := float64(step) / steps
			nextX, nextY := s*(a+s*(b+s*c)), s*(d+s*(e+s*f))
			x, y = nextX-x, nextY-y
			long += math.Sqrt(max(0, x*x*r.along+2*x*y*r.both+y*y*r.arc))
			far = append(far, long)
			x, y = nextX, nextY
		}
	}
	last := len(far) - 1
	want := along * long
	step, _ := slices.BinarySearch(far, want) // the first that is not less
	step = min(max(step, 1), last)
	if long := far[step] - far[step-1]; long > 0 {
		s = (want - far[step-1]) / long
	}
	s += float64((step - 1) % steps)
	return all[(step-1)/steps], s / steps
}

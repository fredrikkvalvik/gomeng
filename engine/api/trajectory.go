package api

import "slices"

// Trajectory says how something gets from one place to another: a shape and a pace, which
// fit any two places. An empty one goes straight, always at the same speed.
type Trajectory struct {
	// Shape has the points on the way, in their order, without the start and the end.
	Shape []TrajectoryPoint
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
	Pace Curve
}

// TrajectoryPoint is a place that a Trajectory goes through.
type TrajectoryPoint struct {
	Along  float64 // from 0 at the start to 1 at the end; it can also be before or after those
	Arc    float64 // how far beside the straight way; see Trajectory
	Corner bool    // the way has a corner here, as where something bounces
}

// Time returns how many seconds it takes to get from one place to the other. Without a Speed,
// that is 0: it is there at once.
func (t Trajectory) Time(from, to Vec2) float64 { return t.Time3D(flat(from), flat(to)) }

// Time3D is Time in the 3D world.
func (t Trajectory) Time3D(from, to Vec3) float64 {
	if !(t.Speed > 0) { // also if it is not a number
		return 0
	}
	return from.Distance(to) / t.Speed
}

// At returns where something is when a part of its time has passed, from 0 to 1. The end can
// be another place every time, to follow something.
func (t Trajectory) At(part float64, from, to Vec2) Vec2 {
	at, _ := t.follow(part, flat(from), flat(to), t.across(from, to))
	return Vec2{at.X, at.Y}
}

// At3D is At in the 3D world.
func (t Trajectory) At3D(part float64, from, to Vec3) Vec3 {
	at, _ := t.follow(part, from, to, t.Across3D(from, to))
	return at
}

// Heading returns the direction in which it goes then, with a length of 1. Its Angle turns
// an arrow that points to the right.
func (t Trajectory) Heading(part float64, from, to Vec2) Vec2 {
	_, way := t.follow(part, flat(from), flat(to), t.across(from, to))
	return Vec2{way.X, way.Y}
}

// Heading3D is Heading in the 3D world.
func (t Trajectory) Heading3D(part float64, from, to Vec3) Vec3 {
	_, way := t.follow(part, from, to, t.Across3D(from, to))
	return way
}

// Clone returns a copy that shares nothing with the trajectory.
func (t Trajectory) Clone() Trajectory {
	t.Shape, t.Pace = slices.Clone(t.Shape), t.Pace.Clone()
	return t
}

// Problem says what is wrong with it, or nothing. The times of the pace are not checked.
func (t Trajectory) Problem() string {
	if last := len(t.Pace) - 1; last >= 0 && (t.Pace[0].Value != 0 || t.Pace[last].Value != 1) {
		return "the pace must begin with 0 and end with 1"
	}
	return ""
}

func flat(at Vec2) Vec3 { return Vec3{X: at.X, Y: at.Y} }

// Across returns where an Arc of 1 goes.
func (t Trajectory) Across(from, to Vec2) Vec2 {
	arc := t.across(from, to)
	return Vec2{arc.X, arc.Y}
}

// Across3D is Across in the 3D world.
func (t Trajectory) Across3D(from, to Vec3) Vec3 {
	way, up := to.Sub(from), Vec3{Y: 1}
	if t.Sideways {
		ahead := Vec2{way.X, way.Z}.Unit()
		up = Vec3{X: ahead.Y, Z: -ahead.X}
	}
	return t.sized(up, way.Length())
}

func (t Trajectory) across(from, to Vec2) Vec3 {
	way, up := to.Sub(from), Vec3{Y: -1}
	if t.Sideways {
		ahead := way.Unit()
		up = Vec3{X: ahead.Y, Y: -ahead.X}
	}
	return t.sized(up, way.Length())
}

func (t Trajectory) sized(arc Vec3, distance float64) Vec3 {
	if t.Fixed {
		return arc
	}
	return arc.Mul(distance)
}

// follow returns where it is at a part of its time, and the direction that it goes in.
func (t Trajectory) follow(part float64, from, to, arc Vec3) (at, heading Vec3) {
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
	var room [8]Vec3 // enough for most, without allocating
	path := append(room[:0], from)
	for _, p := range t.Shape {
		path = append(path, from.Add(way.Mul(p.Along)).Add(arc.Mul(p.Arc)))
	}
	path = append(path, to)
	i, s := t.locate(path, along)
	at, heading = onPiece(t.piece(path, i), s)
	if along == 1 {
		at = to // exactly
	}
	return at, heading.Unit()
}

// PieceAt returns between which points it is after a part of the way, from 0 to 1: 0 is
// before the first point of the Shape. arc is what Across says.
func (t Trajectory) PieceAt(along float64, from, to, arc Vec3) int {
	path := []Vec3{from}
	for _, p := range t.Shape {
		path = append(path, from.Add(to.Sub(from).Mul(p.Along)).Add(arc.Mul(p.Arc)))
	}
	i, _ := t.locate(append(path, to), along)
	return i
}

// locate finds a part of the way: in which piece it is, and how far in that.
func (t Trajectory) locate(path []Vec3, along float64) (i int, s float64) {
	const steps = 16 // in each piece; between them, it counts as straight
	var room [8*steps + 1]float64
	far := append(room[:0], 0) // how long the way is until each step
	for i := range len(path) - 1 {
		piece, before := t.piece(path, i), path[i]
		for step := range steps {
			next, _ := onPiece(piece, float64(step+1)/steps)
			far = append(far, far[len(far)-1]+next.Distance(before))
			before = next
		}
	}
	last := len(far) - 1
	want := along * far[last]
	step, _ := slices.BinarySearch(far, want) // the first that is not less
	step = min(max(step, 1), last)
	if long := far[step] - far[step-1]; long > 0 {
		s = (want - far[step-1]) / long
	}
	s += float64((step - 1) % steps)
	return (step - 1) / steps, s / steps
}

// onPiece returns a place on the way between two points, and the direction there. piece
// has where it begins and ends, and how it leaves the one and gets to the other.
func onPiece(piece [4]Vec3, s float64) (at, heading Vec3) {
	from, to, leaves, arrives := piece[0], piece[1], piece[2], piece[3]
	s2, s3 := s*s, s*s*s
	at = from.Mul(2*s3 - 3*s2 + 1).Add(leaves.Mul(s3 - 2*s2 + s)).Add(to.Mul(3*s2 - 2*s3)).Add(arrives.Mul(s3 - s2))
	heading = from.Mul(6*s2 - 6*s).Add(leaves.Mul(3*s2 - 4*s + 1)).Add(to.Mul(6*s - 6*s2)).Add(arrives.Mul(3*s2 - 2*s))
	return at, heading
}

// piece returns the way from point i of a path to the next, for onPiece.
func (t Trajectory) piece(path []Vec3, i int) [4]Vec3 {
	from, to := path[i], path[i+1]
	straight, long := to.Sub(from), from.Distance(to)
	leaves, smooth := t.through(path, i)
	arrives, also := t.through(path, i+1)
	leaves, arrives = leaves.Mul(long), arrives.Mul(long)
	// Where nothing says how it goes on, it bends evenly.
	switch {
	case !smooth && !also:
		leaves, arrives = straight, straight
	case !smooth:
		leaves = straight.Mul(1.5).Sub(arrives.Mul(0.5))
	case !also:
		arrives = straight.Mul(1.5).Sub(leaves.Mul(0.5))
	}
	return [4]Vec3{from, to, leaves, arrives}
}

// through returns how it goes through a point of a path, for each unit of the way, or
// false for a corner and for the two ends.
func (t Trajectory) through(path []Vec3, i int) (Vec3, bool) {
	if i == 0 || i == len(path)-1 || t.Shape[i-1].Corner {
		return Vec3{}, false
	}
	before, after := path[i].Distance(path[i-1]), path[i+1].Distance(path[i])
	if before == 0 || after == 0 {
		return Vec3{}, false
	}
	// The closer point counts for more, so that a short piece does not swing out.
	in, out := path[i].Sub(path[i-1]).Mul(1/before), path[i+1].Sub(path[i]).Mul(1/after)
	return in.Mul(after / (before + after)).Add(out.Mul(before / (before + after))), true
}

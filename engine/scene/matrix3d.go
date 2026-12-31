package scene

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Matrix3D maps places in three dimensions, by rows. One that places something has 0, 0, 0,
// 1 in its last row. That of a camera with perspective has not, and then what it maps to
// must be divided by the fourth number.
type Matrix3D [4][4]float64

// Unmoved returns the matrix that changes nothing.
func Unmoved() Matrix3D {
	return Matrix3D{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}, {0, 0, 0, 1}}
}

// MoveTo returns the matrix that moves the origin to a place.
func MoveTo(at api.Vec3) Matrix3D {
	return Matrix3D{{1, 0, 0, at.X}, {0, 1, 0, at.Y}, {0, 0, 1, at.Z}, {0, 0, 0, 1}}
}

// Stretch returns the matrix that makes things larger along each axis.
func Stretch(by api.Vec3) Matrix3D {
	return Matrix3D{{by.X, 0, 0, 0}, {0, by.Y, 0, 0}, {0, 0, by.Z, 0}, {0, 0, 0, 1}}
}

// Turn returns the matrix for a Rotation of a Transform3D: around Z, then X, then Y.
func Turn(degrees api.Vec3) Matrix3D {
	sx, cx := math.Sincos(degrees.X * math.Pi / 180)
	sy, cy := math.Sincos(degrees.Y * math.Pi / 180)
	sz, cz := math.Sincos(degrees.Z * math.Pi / 180)
	return Matrix3D{
		{cy*cz + sy*sx*sz, sy*sx*cz - cy*sz, sy * cx, 0},
		{cx * sz, cx * cz, -sx, 0},
		{cy*sx*sz - sy*cz, cy*sx*cz + sy*sz, cy * cx, 0},
		{0, 0, 0, 1},
	}
}

// Mul returns the matrix that applies n first, then m.
func (m Matrix3D) Mul(n Matrix3D) (both Matrix3D) {
	for r := range 4 {
		for c := range 4 {
			both[r][c] = m[r][0]*n[0][c] + m[r][1]*n[1][c] + m[r][2]*n[2][c] + m[r][3]*n[3][c]
		}
	}
	return both
}

// Apply returns a place after a matrix that places something.
func (m Matrix3D) Apply(p api.Vec3) api.Vec3 { return m.Direct(p).Add(m.Origin()) }

// Direct returns a direction after a matrix that places something.
func (m Matrix3D) Direct(way api.Vec3) api.Vec3 {
	return api.Vec3{
		X: m[0][0]*way.X + m[0][1]*way.Y + m[0][2]*way.Z,
		Y: m[1][0]*way.X + m[1][1]*way.Y + m[1][2]*way.Z,
		Z: m[2][0]*way.X + m[2][1]*way.Y + m[2][2]*way.Z,
	}
}

// Origin returns where the origin goes.
func (m Matrix3D) Origin() api.Vec3 { return api.Vec3{X: m[0][3], Y: m[1][3], Z: m[2][3]} }

// Axis returns where a step along an axis goes: 0 for X, 1 for Y and 2 for Z.
func (m Matrix3D) Axis(axis int) api.Vec3 {
	return api.Vec3{X: m[0][axis], Y: m[1][axis], Z: m[2][axis]}
}

// Volume says how much larger things get, and is negative if they are mirrored.
func (m Matrix3D) Volume() float64 { return m.Axis(0).Cross(m.Axis(1)).Dot(m.Axis(2)) }

// Inverse returns the matrix that undoes one that places something. There is none if that
// flattens everything.
func (m Matrix3D) Inverse() (inverse Matrix3D, ok bool) {
	volume := m.Volume()
	if volume == 0 || math.IsNaN(volume) || math.IsInf(volume, 0) {
		return Matrix3D{}, false
	}
	x, y, z := m.Axis(0), m.Axis(1), m.Axis(2)
	inverse[3][3] = 1
	for r, row := range []api.Vec3{y.Cross(z), z.Cross(x), x.Cross(y)} {
		row = row.Mul(1 / volume)
		inverse[r] = [4]float64{row.X, row.Y, row.Z, -row.Dot(m.Origin())}
	}
	return inverse, true
}

// Around returns the smallest box that has all of another in it after the matrix, which
// must be one that places something.
func (m Matrix3D) Around(b Box) Box {
	middle, half := m.Apply(b.Min.Add(b.Max).Mul(0.5)), b.Max.Sub(b.Min).Mul(0.5)
	reach := func(row [4]float64) float64 {
		return math.Abs(row[0])*half.X + math.Abs(row[1])*half.Y + math.Abs(row[2])*half.Z
	}
	far := api.Vec3{X: reach(m[0]), Y: reach(m[1]), Z: reach(m[2])}
	return Box{middle.Sub(far), middle.Add(far)}
}

// Box is a space between two corners.
type Box struct{ Min, Max api.Vec3 }

// With returns the smallest box around two others.
func (b Box) With(o Box) Box {
	return Box{
		api.Vec3{X: min(b.Min.X, o.Min.X), Y: min(b.Min.Y, o.Min.Y), Z: min(b.Min.Z, o.Min.Z)},
		api.Vec3{X: max(b.Max.X, o.Max.X), Y: max(b.Max.Y, o.Max.Y), Z: max(b.Max.Z, o.Max.Z)},
	}
}

// Overlaps says if two boxes have a place in common.
func (b Box) Overlaps(o Box) bool {
	return b.Min.X <= o.Max.X && o.Min.X <= b.Max.X && b.Min.Y <= o.Max.Y && o.Min.Y <= b.Max.Y && b.Min.Z <= o.Max.Z && o.Min.Z <= b.Max.Z
}

// Corners returns the eight corners. Those whose numbers differ by one bit are next to
// each other.
func (b Box) Corners() (corners [8]api.Vec3) {
	for i := range corners {
		at := b.Min
		if i&1 != 0 {
			at.X = b.Max.X
		}
		if i&2 != 0 {
			at.Y = b.Max.Y
		}
		if i&4 != 0 {
			at.Z = b.Max.Z
		}
		corners[i] = at
	}
	return corners
}

// Projective is a matrix from one plane to another as a camera sees it, where what is far
// away gets smaller.
type Projective [3][3]float64

// Plane returns the matrix from places on a plane to the world. It goes through a place,
// and right and down are where a step of 1 along each of its axes leads.
func Plane(through, right, down api.Vec3) Matrix3D {
	return Matrix3D{{right.X, down.X, 0, through.X}, {right.Y, down.Y, 0, through.Y}, {right.Z, down.Z, 0, through.Z}, {0, 0, 0, 1}}
}

// Ground returns the plane that is level at a height. Its places are X and Z.
func Ground(height float64) Matrix3D {
	return Plane(api.Vec3{Y: height}, api.Vec3{X: 1}, api.Vec3{Z: 1})
}

// See returns where a matrix from the world to a picture shows a place. It is false for
// what is behind the camera.
func (m Matrix3D) See(place api.Vec3) (api.Vec2, bool) {
	return m.Mul(MoveTo(place)).Flat().Apply(api.Vec2{})
}

// On returns the place on a plane that a matrix from the world to a picture shows at a
// point, and that place in the world. It is false if the plane cannot be seen there.
func (m Matrix3D) On(plane Matrix3D, at api.Vec2) (on api.Vec2, place api.Vec3, ok bool) {
	on, ok = m.Mul(plane).Flat().Undo(at)
	return on, plane.Apply(api.Vec3{X: on.X, Y: on.Y}), ok
}

// Speed says how far a matrix from the world to a picture moves what it shows of a place,
// for each step in a direction, as it begins. It is false if the place is behind the camera.
func (m Matrix3D) Speed(place, way api.Vec3) (api.Vec2, bool) {
	// A place t steps away is seen at (x+t*dx)/(w+t*dw), and this is how fast that changes.
	x, y, w := m.seen(place, 1)
	dx, dy, dw := m.seen(way, 0)
	return api.Vec2{X: (dx*w - x*dw) / (w * w), Y: (dy*w - y*dw) / (w * w)}, w > 0
}

// Pixels is how long a step looks at a place, seen from the side. It is 0 if the place is
// behind the camera.
func (m Matrix3D) Pixels(place api.Vec3) float64 {
	sum := 0.
	for _, axis := range Axes() {
		speed, ok := m.Speed(place, axis)
		if !ok {
			return 0
		}
		sum += speed.X*speed.X + speed.Y*speed.Y
	}
	return math.Sqrt(sum / 2) // of three axes, however they are turned, as much as two are seen
}

// Facing is how much of a plane can be seen at a place on it: 1 from straight ahead, and 0 from
// the side.
func (m Matrix3D) Facing(plane Matrix3D, place api.Vec3) float64 {
	right, down := plane.Axis(0), plane.Axis(1)
	x, _ := m.Speed(place, right)
	y, _ := m.Speed(place, down)
	pixels := m.Pixels(place)
	return math.Abs(x.X*y.Y-x.Y*y.X) / (pixels * pixels * right.Cross(down).Length())
}

// RightAndUp returns where right and up are in the picture of a matrix from the world to that, each
// with a length of 1. A step to either side goes straight there in the picture, and gets neither
// closer nor farther away. Something that faces the camera has these axes.
func (m Matrix3D) RightAndUp() (right, up api.Vec3) {
	row := func(r int) api.Vec3 { return api.Vec3{X: m[r][0], Y: m[r][1], Z: m[r][2]} }
	// How x, y and the distance grow. What is square to two of them changes only the third.
	x, y, away := row(0), row(1), row(3)
	if away == (api.Vec3{}) { // without perspective
		away = x.Cross(y)
	}
	return y.Cross(away).Unit(), x.Cross(away).Unit()
}

// seen returns what the matrix makes of a place, or of a direction if one is 0.
func (m Matrix3D) seen(p api.Vec3, one float64) (x, y, w float64) {
	row := func(r int) float64 { return m[r][0]*p.X + m[r][1]*p.Y + m[r][2]*p.Z + m[r][3]*one }
	return row(0), row(1), row(3)
}

// Along returns how many steps in a direction, from a place, lead closest to a point in the
// picture. It is false if there is no such place in front of the camera.
func (m Matrix3D) Along(place, way api.Vec3, at api.Vec2) (steps float64, ok bool) {
	x, y, w := m.seen(place, 1)
	dx, dy, dw := m.seen(way, 0)
	from := api.Vec2{X: x / w, Y: y / w}
	line, ok := m.Speed(place, way)
	length := math.Hypot(line.X, line.Y)
	if !ok || length == 0 {
		return 0, false
	}
	line = api.Vec2{X: line.X / length, Y: line.Y / length}
	far := (at.X-from.X)*line.X + (at.Y-from.Y)*line.Y // along the line in the picture
	// Solves far = t*side/(w+t*dw) for t.
	side := (dx-from.X*dw)*line.X + (dy-from.Y*dw)*line.Y
	steps = far * w / (side - far*dw)
	return steps, w+steps*dw > 0
}

// Before returns the matrix that does m first, and then moves what is in the picture.
func (m Matrix3D) Before(after Matrix) Matrix3D {
	return Matrix3D{{after.A, after.C, 0, after.X}, {after.B, after.D, 0, after.Y}, {0, 0, 1, 0}, {0, 0, 0, 1}}.Mul(m)
}

// Flat returns what a matrix from space to a picture does with the plane of X and Y.
func (m Matrix3D) Flat() Projective {
	var p Projective
	for r, row := range []int{0, 1, 3} {
		p[r] = [3]float64{m[row][0], m[row][1], m[row][3]}
	}
	return p
}

// After returns the matrix that does before first, and then p.
func (p Projective) After(before Matrix) Projective {
	for r := range p {
		a, b, c := p[r][0], p[r][1], p[r][2]
		p[r] = [3]float64{a*before.A + b*before.B, a*before.C + b*before.D, a*before.X + b*before.Y + c}
	}
	return p
}

// Before returns the matrix that does p first, and then after.
func (p Projective) Before(after Matrix) Projective {
	var both Projective
	for c := range 3 {
		both[0][c] = after.A*p[0][c] + after.C*p[1][c] + after.X*p[2][c]
		both[1][c] = after.B*p[0][c] + after.D*p[1][c] + after.Y*p[2][c]
		both[2][c] = p[2][c]
	}
	return both
}

// Apply returns where a place ends up. It is false if that is behind the camera.
func (p Projective) Apply(at api.Vec2) (api.Vec2, bool) {
	var on [3]float64
	for r, row := range p {
		on[r] = row[0]*at.X + row[1]*at.Y + row[2]
	}
	return api.Vec2{X: on[0] / on[2], Y: on[1] / on[2]}, on[2] > 0
}

// Undo returns the place that ends up at another. It is false if there is none in front
// of the camera.
func (p Projective) Undo(at api.Vec2) (api.Vec2, bool) {
	// Two equations with two unknowns: where X and Y are what they should be.
	a, b, e := p[0][0]-at.X*p[2][0], p[0][1]-at.X*p[2][1], at.X*p[2][2]-p[0][2]
	c, d, f := p[1][0]-at.Y*p[2][0], p[1][1]-at.Y*p[2][1], at.Y*p[2][2]-p[1][2]
	size := a*d - b*c
	if size == 0 {
		return api.Vec2{}, false
	}
	from := api.Vec2{X: (e*d - b*f) / size, Y: (a*f - e*c) / size}
	_, ok := p.Apply(from)
	return from, ok
}

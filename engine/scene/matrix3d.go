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

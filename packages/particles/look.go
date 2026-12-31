package particles

import (
	"math"
	"slices"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// The gizmos of the section Look are the same in 2D and in 3D, as those of Movement.

// shapeLook draws a frame with the Size of a particle where the particles begin, and one as large as
// they are at the end where the path in the middle ends. Arrows change them: one to a side and one
// up for the first, and one to the opposite corner for the second. So both can be used when they are
// in one place.
func shapeLook(t *script.Tool, p *Part, in3D bool) {
	planes := uprights(in3D)
	for i, plane := range planes {
		if to, moved := t.HandleAlong("Side "+strconv.Itoa(i+1), script.Vec3{}, plane.X, p.Size.X/2); moved {
			p.Size.X = short(2 * max(0, to))
		}
	}
	if to, moved := t.HandleAlong("Top", script.Vec3{}, planes[0].Y, p.Size.Y/2); moved {
		p.Size.Y = short(2 * max(0, to))
	}
	for i, plane := range planes {
		plane.Middle = p.end(in3D)
		corner := plane.X.Mul(-p.Size.X / 2).Sub(plane.Y.Mul(p.Size.Y / 2))
		if corner.Length() == 0 {
			break // nothing can be seen of them
		}
		if to, moved := t.HandleAlong("End "+strconv.Itoa(i+1), plane.Middle, corner, p.sizeAt(1)*corner.Length()); moved {
			p.endWith(short(max(0, to) / corner.Length()))
		}
	}
	for i, plane := range planes {
		t.Line3D("Frame "+strconv.Itoa(i+1), frame(plane, p.Size))
		plane.Middle = p.end(in3D)
		t.Line3D("End Frame "+strconv.Itoa(i+1), frame(plane, p.Size.Mul(p.sizeAt(1))))
	}
}

// uprights returns the planes that frames are on, whose Y is up. A particle in 3D always faces the
// user, and a frame cannot. So there are two that cross each other. In the first view, one of them
// faces the user as a particle does, and the other is seen from its side.
func uprights(in3D bool) []script.Plane {
	if in3D {
		const firstTurn = 30 // of the view, in degrees around what is up
		sin, cos := math.Sincos(firstTurn * math.Pi / 180)
		up := script.Vec3{Y: 1}
		return []script.Plane{{X: script.Vec3{X: cos, Z: -sin}, Y: up}, {X: script.Vec3{X: sin, Z: cos}, Y: up}}
	}
	return []script.Plane{{X: script.Vec3{X: 1}, Y: script.Vec3{Y: -1}}}
}

// frame returns the line around something of a size in the middle of a plane.
func frame(plane script.Plane, size script.Vec2) []script.Vec3 {
	x, y := size.X/2, size.Y/2
	return on(plane, []script.Vec2{{X: -x, Y: -y}, {X: x, Y: -y}, {X: x, Y: y}, {X: -x, Y: y}, {X: -x, Y: -y}})
}

// endWith changes how large a particle is at the end of its life, compared with its Size.
func (p *Part) endWith(size float64) {
	curve := slices.Clone(p.SizeOverLife)
	if len(curve) == 0 {
		curve = script.Curve{{Value: 1}, {At: 1, Value: 1}}
	}
	curve[len(curve)-1].Value = size
	p.SizeOverLife = curve
}

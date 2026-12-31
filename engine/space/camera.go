// Package space decides how a 3D world is drawn: what a camera sees of it, in which order,
// and what the sun sees. It also says what a line through the world meets. The package
// graphics does the drawing itself, and the package engine says which things there are.
package space

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// near is how close something can be to a camera with perspective.
const near = 0.1

// Camera looks along -Z of its place.
type Camera struct {
	Place  scene.Matrix3D
	Angle  float64 // from the top to the bottom of the picture, in degrees; 0 for no perspective
	Height float64 // without perspective: how much of the world is seen from top to bottom
	Far    float64 // how far it sees; without perspective also behind it
	Ratio  float64 // the width of the picture divided by its height
	// Part is the matrix from the picture to the part of it that is drawn, if that is not
	// all of it. Both go from -1 to 1.
	Part *scene.Matrix
}

// axes returns where right, up and back are for the camera, each with a length of 1.
func (c Camera) axes() (right, up, back api.Vec3) {
	return axesOf(c.Place)
}

func axesOf(m scene.Matrix3D) (right, up, back api.Vec3) {
	return m.Axis(0).Unit(), m.Axis(1).Unit(), m.Axis(2).Unit()
}

// Way is where the camera looks, with a length of 1.
func (c Camera) Way() api.Vec3 { return c.Place.Axis(2).Unit().Mul(-1) }

// Sees returns the matrix from the world to the picture, see graphics.Eye.
func (c Camera) Sees() scene.Matrix3D {
	sees := c.lens().Mul(viewFrom(c.Place))
	if c.Part == nil {
		return sees
	}
	return scene.Matrix3D{{c.Part.A, 0, 0, c.Part.X}, {0, c.Part.D, 0, c.Part.Y}, {0, 0, 1, 0}, {0, 0, 0, 1}}.Mul(sees)
}

// lens returns the matrix from what is relative to the camera to the picture.
func (c Camera) lens() scene.Matrix3D {
	if c.Angle == 0 {
		return scene.Stretch(api.Vec3{X: 2 / (c.Height * c.Ratio), Y: 2 / c.Height, Z: -1 / c.Far})
	}
	f := 1 / c.slope()
	return scene.Matrix3D{{f / c.Ratio, 0, 0, 0}, {0, f, 0, 0}, {0, 0, (c.Far + near) / (near - c.Far), 2 * c.Far * near / (near - c.Far)}, {0, 0, -1, 0}}
}

// slope says how far up the picture goes, at a distance of 1.
func (c Camera) slope() float64 { return math.Tan(c.Angle * math.Pi / 360) }

// viewFrom returns the matrix that turns places in the world into those relative to a
// place, without its scale.
func viewFrom(place scene.Matrix3D) scene.Matrix3D {
	x, y, z := axesOf(place)
	at := place.Origin()
	return scene.Matrix3D{{x.X, x.Y, x.Z, -x.Dot(at)}, {y.X, y.Y, y.Z, -y.Dot(at)}, {z.X, z.Y, z.Z, -z.Dot(at)}, {0, 0, 0, 1}}
}

// OnPicture returns where a place is in the picture, from -1 to 1, and how far away it is.
// It is false for what is behind the camera, or so close that it cannot be seen.
func (c Camera) OnPicture(place api.Vec3) (at api.Vec2, far float64, ok bool) {
	p := viewFrom(c.Place).Apply(place)
	far = -p.Z
	if c.Angle == 0 {
		return api.Vec2{X: 2 * p.X / (c.Height * c.Ratio), Y: 2 * p.Y / c.Height}, far, true
	}
	if far < near {
		return api.Vec2{}, far, false
	}
	reach := far * c.slope()
	return api.Vec2{X: p.X / (reach * c.Ratio), Y: p.Y / reach}, far, true
}

// Turned returns the rotation, clockwise in degrees, with which the right side of something
// that is turned to the camera points along a way at a place. It is 0 for a way that the camera
// looks along.
func (c Camera) Turned(place, way api.Vec3) float64 {
	if way == (api.Vec3{}) {
		return 0
	}
	right, up, back := c.axes()
	x, y := way.Dot(right), way.Dot(up)
	if c.Angle != 0 {
		// What comes closer also moves away from the middle of the picture.
		from := place.Sub(c.Place.Origin())
		far, closer := max(-from.Dot(back), near), way.Dot(back)
		x, y = x+from.Dot(right)/far*closer, y+from.Dot(up)/far*closer
	}
	if math.Hypot(x, y) < 1e-6*way.Length() {
		return 0
	}
	return math.Atan2(-y, x) * 180 / math.Pi
}

// Ray returns the line that is seen at a place in the picture. It begins where the camera
// begins to see.
func (c Camera) Ray(at api.Vec2) api.Ray {
	right, up, back := c.axes()
	from, way := c.Place.Origin(), back.Mul(-1)
	if c.Angle == 0 {
		from = from.Add(right.Mul(at.X * c.Height * c.Ratio / 2)).Add(up.Mul(at.Y * c.Height / 2))
		return api.Ray{From: from.Add(back.Mul(c.Far)), Way: way}
	}
	way = way.Add(right.Mul(at.X * c.slope() * c.Ratio)).Add(up.Mul(at.Y * c.slope()))
	return api.Ray{From: from, Way: way.Unit()}
}

// Line returns where a line between two places is in the picture. It is false if all of it
// is behind the camera.
func (c Camera) Line(a, b api.Vec3) (from, to api.Vec2, ok bool) {
	if c.Angle != 0 {
		// What is just in front of the camera is far beside the picture already.
		const front = 2 * near
		farA, farB := a.Sub(c.Place.Origin()).Dot(c.Way()), b.Sub(c.Place.Origin()).Dot(c.Way())
		if farA < front && farB < front {
			return from, to, false
		}
		cut := func(a, b api.Vec3, farA, farB float64) api.Vec3 {
			if farA >= front {
				return a
			}
			return a.Add(b.Sub(a).Mul((front - farA) / (farB - farA)))
		}
		a, b = cut(a, b, farA, farB), cut(b, a, farB, farA)
	}
	from, _, okA := c.OnPicture(a)
	to, _, okB := c.OnPicture(b)
	return from, to, okA && okB
}

// Pixels returns how many pixels a length of 1 has at a place, in a picture of a height.
func (c Camera) Pixels(place api.Vec3, height float64) float64 {
	if c.Angle == 0 {
		return height / c.Height
	}
	far := max(place.Sub(c.Place.Origin()).Dot(c.Way()), near)
	return height / (2 * far * c.slope())
}

func (c Camera) eye() graphics.Eye {
	return graphics.Eye{Sees: c.Sees(), From: c.Place.Origin(), Way: c.Way(), Parallel: c.Angle == 0}
}

// hides says if nothing of a box in the world can be in a picture.
func hides(sees scene.Matrix3D, box scene.Box) bool {
	var out [6]int
	corners := box.Corners()
	for _, p := range corners {
		var c [4]float64
		for r, row := range sees {
			c[r] = row[0]*p.X + row[1]*p.Y + row[2]*p.Z + row[3]
		}
		for axis := range 3 {
			if c[axis] < -c[3] {
				out[2*axis]++
			}
			if c[axis] > c[3] {
				out[2*axis+1]++
			}
		}
	}
	for _, n := range out {
		if n == len(corners) {
			return true
		}
	}
	return false
}

package scene

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Frame is for moving an entity with a Transform3D by dragging. It goes by the axes of the
// parent, so parents that are turned or stretched, and cameras, need no thought. All
// points are on the game's screen, and all places count like the Position.
type Frame struct {
	Transform Transform3D
	Parent    Matrix3D // from the positions of the parent's children to the screen
	// Own goes from the entity's own space, before its scale and rotation, to the screen, and
	// Covers is what it shows there. That is nil if it shows nothing.
	Own    Matrix3D
	Covers *Box
}

// Axes returns X, Y and Z, each with a length of 1.
func Axes() [3]api.Vec3 { return [3]api.Vec3{{X: 1}, {Y: 1}, {Z: 1}} }

// Speed says how far on the screen the entity moves for each step in a direction, as it
// begins. It is false if the entity is behind the camera.
func (f *Frame) Speed(way api.Vec3) (api.Vec2, bool) {
	return f.Parent.Speed(f.Transform.Position, way)
}

// Pixels is how long a step looks where the entity is, seen from the side. It is 0 if the
// entity is behind the camera.
func (f *Frame) Pixels() float64 {
	sum := 0.
	for _, axis := range Axes() {
		speed, ok := f.Speed(axis)
		if !ok {
			return 0
		}
		sum += speed.X*speed.X + speed.Y*speed.Y
	}
	return math.Sqrt(sum / 2) // of three axes, however they are turned, as much as two are seen
}

// Level is how much of the ground at the entity can be seen: 1 from straight above, and 0
// from the side.
func (f *Frame) Level() float64 {
	x, _ := f.Speed(api.Vec3{X: 1})
	z, _ := f.Speed(api.Vec3{Z: 1})
	pixels := f.Pixels()
	return math.Abs(x.X*z.Y-x.Y*z.X) / (pixels * pixels)
}

// OnLevel returns the place at a point that is as high as the entity. It is false if there
// is none.
func (f *Frame) OnLevel(at api.Vec2) (api.Vec3, bool) {
	p := f.Transform.Position
	_, place, ok := f.Parent.On(Plane(p, api.Vec3{X: 1}, api.Vec3{Z: 1}), at)
	return place, ok
}

// Along returns how many steps in a direction, from the entity, lead closest to a point.
// It is false if there is no such place in front of the camera.
func (f *Frame) Along(way api.Vec3, at api.Vec2) (steps float64, ok bool) {
	return f.Parent.Along(f.Transform.Position, way, at)
}

// Heading returns the direction of a point from the entity on the level, in degrees like
// the Y of a Rotation, and how far away that is.
func (f *Frame) Heading(at api.Vec2) (degrees, away float64, ok bool) {
	place, ok := f.OnLevel(at)
	from := place.Sub(f.Transform.Position)
	return math.Atan2(-from.Z, from.X) * 180 / math.Pi, math.Hypot(from.X, from.Z), ok
}

package space

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Plane returns the matrix from the plane of a 3D entity to the world, for what is flat
// there. X goes to the right and Y down on it, as in 2D. look is the place of the camera,
// or of the sun when a shadow is drawn.
func Plane(place scene.Matrix3D, how api.Turn, look scene.Matrix3D) scene.Matrix3D {
	x, y, z := place.Axis(0), place.Axis(1).Mul(-1), place.Axis(2)
	right, up, back := axesOf(look)
	switch how {
	case api.TurnGround:
		x, y, z = place.Axis(0), place.Axis(2), place.Axis(1)
	case api.TurnUpright:
		up = api.Vec3{Y: 1}
		back = right.Cross(up).Unit()
		right = up.Cross(back)
		fallthrough
	case api.TurnCamera:
		x, y, z = right.Mul(x.Length()), up.Mul(-y.Length()), back.Mul(z.Length())
	case api.TurnEntity: // as it is
	}
	at := place.Origin()
	return scene.Matrix3D{{x.X, y.X, z.X, at.X}, {x.Y, y.Y, z.Y, at.Y}, {x.Z, y.Z, z.Z, at.Z}, {0, 0, 0, 1}}
}

// Flat is everything that is 2D on one 3D entity, as it is drawn on its plane.
type Flat struct {
	Drawings []graphics.Drawing
	Plane    scene.Matrix3D // from the sheet to the world
	// Turned is set if the plane is turned towards the camera. Then its shadow is that of
	// a plane that is turned towards the sun, and it takes the light of the ground that
	// it stands on, so that its look does not change when the camera moves.
	Turned bool
	Shade  scene.Matrix3D // the plane for the shadow, if it is turned
	Lit    bool
	// NoDepth is as in graphics.Flat.
	NoDepth bool
}

// corners returns those of what is drawn on the plane.
func (f *Flat) corners() (corners [4]api.Vec3) {
	area := scene.Rect{Min: api.Vec2{X: math.Inf(1), Y: math.Inf(1)}, Max: api.Vec2{X: math.Inf(-1), Y: math.Inf(-1)}}
	for _, d := range f.Drawings {
		for _, quad := range d.Quads {
			for _, c := range quad {
				at := d.Place.Apply(c.At)
				area.Min = api.Vec2{X: min(area.Min.X, at.X), Y: min(area.Min.Y, at.Y)}
				area.Max = api.Vec2{X: max(area.Max.X, at.X), Y: max(area.Max.Y, at.Y)}
			}
		}
	}
	for i, at := range []api.Vec3{{X: area.Min.X, Y: area.Min.Y}, {X: area.Max.X, Y: area.Min.Y}, {X: area.Min.X, Y: area.Max.Y}, {X: area.Max.X, Y: area.Max.Y}} {
		corners[i] = f.Plane.Apply(at)
	}
	return corners
}

func (f *Flat) isEmpty() bool {
	for _, d := range f.Drawings {
		if len(d.Quads) > 0 {
			return false
		}
	}
	return true
}

// boxOf returns the smallest box around some places.
func boxOf(places ...api.Vec3) scene.Box {
	box := scene.Box{Min: places[0], Max: places[0]}
	for _, p := range places[1:] {
		box = box.With(scene.Box{Min: p, Max: p})
	}
	return box
}

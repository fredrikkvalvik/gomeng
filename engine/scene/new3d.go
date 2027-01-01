package scene

import (
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// The colors of what is in a new scene in 3D.
const (
	groundColor api.HexColor = "#7f9f5f"
	boxColor    api.HexColor = "#e0a458"
)

// New3D returns a scene with what one needs to see something in 3D: a camera, a sun, a
// sky and a ground, and a box that stands on it.
func New3D() *Scene {
	s := New()
	camera := has[Transform3D](s.Add("Camera"))
	camera.Position = api.Vec3{Y: 5, Z: 9}
	camera.LookAt(api.Vec3{Y: 0.5})
	camera.Rotation = api.Vec3{X: tidy(camera.Rotation.X)}
	has[Camera3D](s.entities[0])

	sun := s.Add("Sun")
	place := has[Transform3D](sun)
	place.Position, place.Rotation = api.Vec3{Y: 6}, api.Vec3{X: -50, Y: 120}
	has[Light](sun)
	has[Surroundings](s.Add("Surroundings"))

	ground := s.Add("Ground")
	has[Transform3D](ground)
	*has[Shape](ground) = Shape{Form: api.FormPlane, Size: api.Vec3{X: 20, Y: 1, Z: 20}, Color: groundColor}
	box := s.Add("Box")
	has[Transform3D](box).Position.Y = 0.5
	has[Shape](box).Color = boxColor
	return s
}

// has gives an entity a new component and returns what is in it.
func has[T any](e *Entity) *T {
	c, err := EngineTypes().New(nameIn(reflect.TypeFor[T]()))
	if err != nil {
		panic(err) // only for a component of a package
	}
	e.Components = append(e.Components, c)
	return c.Data.(*T)
}

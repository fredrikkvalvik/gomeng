package scene

import "github.com/fredrikkvalvik/gomeng/engine/api"

// New3D returns a scene with what one needs to see something in 3D: a camera, a sun, a
// sky and a ground, and a box that stands on it.
func New3D() *Scene {
	s := New()
	camera := has[Transform3D](s.Add("Camera"), api.Transform3DComponent)
	camera.Position = api.Vec3{Y: 5, Z: 9}
	camera.LookAt(api.Vec3{Y: 0.5})
	camera.Rotation = api.Vec3{X: tidy(camera.Rotation.X)}
	has[Camera3D](s.entities[0], api.Camera3DComponent)

	sun := s.Add("Sun")
	place := has[Transform3D](sun, api.Transform3DComponent)
	place.Position, place.Rotation = api.Vec3{Y: 6}, api.Vec3{X: -50, Y: 120}
	has[Light](sun, api.LightComponent)
	has[Surroundings](s.Add("Surroundings"), api.SurroundingsComponent)

	ground := s.Add("Ground")
	has[Transform3D](ground, api.Transform3DComponent)
	*has[Shape](ground, api.ShapeComponent) = Shape{Form: api.FormPlane, Size: api.Vec3{X: 20, Y: 1, Z: 20}, Color: "#7f9f5f"}
	box := s.Add("Box")
	has[Transform3D](box, api.Transform3DComponent).Position.Y = 0.5
	has[Shape](box, api.ShapeComponent).Color = "#e0a458"
	return s
}

// has gives an entity a new component and returns what is in it.
func has[T any](e *Entity, component api.ComponentName) *T {
	c, err := EngineTypes().New(component)
	if err != nil {
		panic(err) // only for a component of a package
	}
	e.Components = append(e.Components, c)
	return c.Data.(*T)
}

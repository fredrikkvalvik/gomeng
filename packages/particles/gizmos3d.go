package particles

import "github.com/fredrikkvalvik/gomeng/engine/script"

// wayOf3D returns the direction of a 3D part, with a length of 1.
func wayOf3D(p *Part) script.Vec3 {
	if p.Direction.Length() == 0 {
		return script.Vec3{Z: 1}
	}
	return p.Direction.Unit()
}

// across returns two directions that are square to one and to each other. All have a length of 1.
func across(way script.Vec3) (one, other script.Vec3) {
	one = way.Cross(script.Vec3{Y: 1})
	if one.Length() < 0.1 {
		one = way.Cross(script.Vec3{X: 1})
	}
	one = one.Unit()
	return one, way.Cross(one)
}

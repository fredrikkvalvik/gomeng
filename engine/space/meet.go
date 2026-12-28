package space

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Meets returns how far along a line a solid begins, in lengths of the line's Way. It is
// false if the line goes past it.
func (t *Thing) Meets(ray api.Ray) (distance float64, ok bool) {
	if t.Solid == nil {
		return 0, false
	}
	inverse, ok := t.Solid.Place.Inverse()
	if !ok {
		return 0, false // it is flat
	}
	inside := api.Ray{From: inverse.Apply(ray.From), Way: inverse.Direct(ray.Way)}
	if !crosses(inside, t.Around) {
		return 0, false
	}
	distance, ok = math.Inf(1), false
	mesh := t.Solid.Mesh
	for i := 0; i+2 < len(mesh.Corners); i += 3 {
		a, b, c := mesh.Points[mesh.Corners[i]].At, mesh.Points[mesh.Corners[i+1]].At, mesh.Points[mesh.Corners[i+2]].At
		if d, met := meetsSide(inside, a, b, c, t.Solid.Both); met && d < distance {
			distance, ok = d, true
		}
	}
	return distance, ok
}

// crosses says if a line goes through a box.
func crosses(ray api.Ray, box scene.Box) bool {
	near, far := 0., math.Inf(1)
	for _, axis := range [][4]float64{
		{ray.From.X, ray.Way.X, box.Min.X, box.Max.X}, {ray.From.Y, ray.Way.Y, box.Min.Y, box.Max.Y}, {ray.From.Z, ray.Way.Z, box.Min.Z, box.Max.Z},
	} {
		from, way, low, high := axis[0], axis[1], axis[2], axis[3]
		if way == 0 {
			if from < low || from > high {
				return false
			}
			continue
		}
		a, b := (low-from)/way, (high-from)/way
		near, far = max(near, min(a, b)), min(far, max(a, b))
	}
	// A box can be as thin as nothing.
	return near <= far+1e-9
}

// meetsSide is Meets for a triangle, which is seen from behind only if both is set.
func meetsSide(ray api.Ray, a, b, c api.Vec3, both bool) (distance float64, ok bool) {
	ab, ac := b.Sub(a), c.Sub(a)
	across := ray.Way.Cross(ac)
	size := ab.Dot(across) // above 0 if the line comes from the front
	if size == 0 || size < 0 && !both {
		return 0, false
	}
	to := ray.From.Sub(a)
	u := to.Dot(across) / size
	turned := to.Cross(ab)
	v := ray.Way.Dot(turned) / size
	if u < 0 || v < 0 || u+v > 1 {
		return 0, false
	}
	distance = ac.Dot(turned) / size
	return distance, distance >= 0
}

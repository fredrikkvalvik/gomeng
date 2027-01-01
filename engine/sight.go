package engine

import (
	"cmp"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/space"
)

// sight is a way to look at the 3D world from the game's screen: through the camera that
// fills the screen, or through a View3D.
type sight struct {
	camera  space.Camera
	picture scene.Matrix // from places on the game's screen to those in the camera's picture
	view    api.EntityID // the entity of the View3D, or empty
}

// ray returns the line that is seen at a point on the game's screen.
func (s sight) ray(p api.Vec2) api.Ray { return s.camera.Ray(s.picture.Apply(p)) }

// onScreen returns where a place in the world is on the game's screen, which can be beside
// it. It is false for what is behind the camera.
func (s sight) onScreen(place api.Vec3) (api.Vec2, bool) {
	at, _, ok := s.camera.OnPicture(place)
	back, some := s.picture.Inverse()
	return back.Apply(at), ok && some
}

// mainSight looks through the camera that fills the screen, if there is one.
func (g *game) mainSight() (sight, bool) {
	camera, ok := g.eye()
	screen := g.screen()
	return sight{camera: camera, picture: scene.Matrix{A: 2 / float64(screen.X), X: -1, D: -2 / float64(screen.Y), Y: 1}}, ok
}

// sightOf is mainSight for a lens of the editor.
func (g *game) sightOf(l lens) (sight, bool) {
	s, ok := g.mainSight()
	if l.eye == nil {
		return s, ok
	}
	s.camera = g.cameraFor(l.eye)
	return s, true
}

// worldTo returns the matrix from the 3D world to the game's screen for a lens, or nil if
// the 3D world does not fill the screen. An eye of the editor sees it also while nothing is in it.
func (g *game) worldTo(l lens) *scene.Matrix3D {
	if g.arrange(); !g.in3D && l.eye == nil {
		return nil
	}
	s, ok := g.sightOf(l)
	back, some := s.picture.Inverse()
	if !ok || !some {
		return nil
	}
	sees := s.camera.Sees().Before(back)
	return &sees
}

// through looks through a View3D on an entity.
func (g *game) through(e *scene.Entity, v *scene.View3D) (sight, bool) {
	camera, ok := g.viewCamera(v)
	inside, some := g.Look(e).Inverse()
	return sight{camera, scene.Matrix{A: 2 / v.Size.X, D: -2 / v.Size.Y}.Mul(inside), e.ID()}, ok && some
}

// sightAt returns how the 3D world is seen at a point on the game's screen.
func (g *game) sightAt(p api.Vec2) (sight, bool) {
	if g.arrange(); !g.in3D {
		return sight{}, false
	}
	for _, part := range slices.Backward(g.order(g.lens())) {
		if part.entity.Space() != nil {
			continue
		}
		for _, v := range scene.ComponentsOf[scene.View3D](part.entity) {
			if s, ok := g.through(part.entity, v); ok && s.shows(p) {
				return s, true
			}
		}
	}
	return g.mainSight()
}

// now returns the same sight as it is now, when its camera may have moved.
func (g *game) now(s *sight) *sight {
	if !s.view.IsSet() {
		if main, ok := g.mainSight(); ok {
			return &main
		}
		return s
	}
	if e := g.Entity(s.view); e != nil {
		for _, v := range scene.ComponentsOf[scene.View3D](e) {
			if again, ok := g.through(e, v); ok {
				return &again
			}
		}
	}
	return s
}

// shows says if a point on the game's screen is in the picture.
func (s sight) shows(p api.Vec2) bool {
	at := s.picture.Apply(p)
	return math.Abs(at.X) <= 1 && math.Abs(at.Y) <= 1
}

// plane returns the matrix from the plane of a 3D entity to the world, in units.
func (s sight) plane(e *scene.Entity) scene.Matrix3D {
	return space.Plane(e.World3D(), turnOf(e), s.camera.Place)
}

// onPlane returns where a line meets a plane, as a place on the plane and as a distance.
// It is false if it does not.
func onPlane(ray api.Ray, plane scene.Matrix3D) (at api.Vec2, distance float64, ok bool) {
	inverse, ok := plane.Inverse()
	if !ok {
		return at, 0, false // it is seen as a line, or as nothing
	}
	from, way := inverse.Apply(ray.From), inverse.Direct(ray.Way)
	if math.Abs(way.Z) < 1e-9*way.Length() {
		return at, 0, false // it goes along the plane, but for the last digits
	}
	distance = -from.Z / way.Z
	if distance < 0 {
		return at, 0, false
	}
	return api.Vec2{X: from.X + way.X*distance, Y: from.Y + way.Y*distance}, distance, true
}

// beside returns the matrix from the positions that an entity could have to the plane that
// it is on. For a 3D entity, these are the positions that something 2D on it could have.
func beside(e *scene.Entity) scene.Matrix {
	if e.Is3D() {
		return e.Inside()
	}
	if parent := e.Parent(); parent != nil {
		return parent.Inside()
	}
	return scene.NewTransform().Matrix()
}

// toScreen returns where a position that an entity could have is on the game's screen.
func (g *game) toScreen(e *scene.Entity, position api.Vec2) (api.Vec2, bool) {
	at := e.Space()
	if at == nil {
		return g.siblings(e).Apply(position), true
	}
	s, ok := g.mainSight()
	if !ok {
		return api.Vec2{}, false
	}
	flat := beside(e).Apply(position)
	return s.onScreen(s.plane(at).Apply(api.Vec3{X: flat.X, Y: flat.Y}))
}

// fromScreen returns the position that an entity would have at a point on the game's
// screen. The 3D world is seen through s; without one, nothing in it can be pointed at.
func (g *game) fromScreen(e *scene.Entity, p api.Vec2, s *sight) (api.Vec2, bool) {
	at := e.Space()
	if at == nil {
		inverse, ok := g.siblings(e).Inverse()
		return inverse.Apply(p), ok
	}
	inverse, ok := beside(e).Inverse()
	if s == nil || !ok {
		return api.Vec2{}, false
	}
	flat, _, ok := onPlane(s.ray(p), s.plane(at))
	return inverse.Apply(flat), ok
}

// hit is an entity at a point on the game's screen, or on a line through the 3D world.
type hit struct {
	entity *scene.Entity // nil for nothing
	// These are for what is in the 3D world.
	place    api.Vec3
	distance float64
	sight    *sight
}

// body is the shape of what is solid on a 3D entity.
type body struct{ things []space.Thing }

// Contains is false: a body is nowhere on a plane.
func (b body) Contains(api.Vec2) bool { return false }

// meets returns how far along a line, which is relative to the entity, it is.
func (b body) meets(ray api.Ray) (distance float64, ok bool) {
	distance = math.Inf(1)
	for _, t := range b.things {
		if d, met := t.Meets(ray); met && d < distance {
			distance, ok = d, true
		}
	}
	return distance, ok
}

// bodyOf returns the shape of the solids of an entity, or false if it has none.
func (g *game) bodyOf(e *scene.Entity) (body, bool) {
	var b body
	if e.Is3D() {
		for _, c := range e.Components {
			b.things = append(b.things, g.solidsOf(e, c)...)
		}
	}
	return b, len(b.things) > 0
}

// inWorld returns the entities in the 3D world that have one of their shapes on a line,
// the closest first. What is flat is turned as s sees it.
func (g *game) inWorld(ray api.Ray, s sight, parts []drawn, shapes func(*scene.Entity) []shape) (hits []hit) {
	type met struct {
		at       api.Vec2
		distance float64
		ok       bool
	}
	planes := map[*scene.Entity]met{}
	for _, part := range slices.Backward(parts) { // so that what is on top in a plane is first
		e := part.entity
		in := e.Space()
		if in == nil {
			continue
		}
		found := ofPart(shapes(e), part)
		if len(found) == 0 {
			continue
		}
		plane, known := planes[in]
		if !known {
			plane.at, plane.distance, plane.ok = onPlane(ray, s.plane(in))
			planes[in] = plane
		}
		distance := math.Inf(1)
		look, some := e.World().Mul(scene.Matrix{A: 1 / g.unit(e), D: 1 / g.unit(e)}).Inverse()
		for _, one := range found {
			if b, solid := one.(body); solid {
				if inside, ok := e.World3D().Inverse(); ok {
					// A Way that is not one long keeps the distances of the world.
					if d, ok := b.meets(api.Ray{From: inside.Apply(ray.From), Way: inside.Direct(ray.Way)}); ok {
						distance = min(distance, d)
					}
				}
			} else if plane.ok && some && one.Contains(look.Apply(plane.at)) {
				distance = min(distance, plane.distance)
			}
		}
		if !math.IsInf(distance, 1) {
			hits = append(hits, hit{entity: e, place: ray.At(distance), distance: distance, sight: &s})
		}
	}
	// What lies on something else is as far away as that, but for the last digits.
	const same = 1e-4
	slices.SortStableFunc(hits, func(a, b hit) int {
		return cmp.Compare(math.Round(a.distance/same), math.Round(b.distance/same))
	})
	return firstOfEach(hits)
}

// firstOfEach keeps one hit of each entity.
func firstOfEach(hits []hit) []hit {
	done := map[*scene.Entity]bool{}
	return slices.DeleteFunc(hits, func(h hit) bool {
		again := done[h.entity]
		done[h.entity] = true
		return again
	})
}

// seenAt returns the entities in the 3D world at a point on the game's screen, the topmost
// first: those of a higher layer are seen in front of all others.
func (g *game) seenAt(p api.Vec2, s sight, parts []drawn, shapes func(*scene.Entity) []shape) []hit {
	hits := g.inWorld(s.ray(p), s, parts, shapes)
	hits = slices.DeleteFunc(hits, func(h hit) bool {
		_, far, ok := s.camera.OnPicture(h.place)
		return !ok || far > s.camera.Far
	})
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(layerIn3D(b.entity), layerIn3D(a.entity)) })
	return hits
}

// layerIn3D returns the layer that counts between things in the 3D world. What is flat on
// one 3D entity stays together.
func layerIn3D(e *scene.Entity) int { return e.Space().Layer() }

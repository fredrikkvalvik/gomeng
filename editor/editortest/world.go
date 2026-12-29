package editortest

import (
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// This file is the 3D world of a Game. It is seen from the eye of the editor, or else from the
// first entity with a Camera3D. A click hits
// an entity in it as if that were a ball with a radius of a metre. What it covers is a box
// around the ball, but a Shape is as large as its Size, and a Model stands on its place.

const eyeAngle = 45 // from the top to the bottom of the picture, in degrees

// in3D says if a scene has a 3D world.
func (r *run) in3D() bool {
	for _, e := range r.scene.Entities() {
		if e.Is3D() {
			return true
		}
	}
	return false
}

// sight returns where the 3D world is seen from, and the matrix from it to the screen. It is
// false if nothing sees it.
func (r *run) sight() (from api.Vec3, sees scene.Matrix3D, ok bool) {
	if r.show.Eye != nil {
		place := r.show.Eye.Place()
		return place.Origin(), worldFrom(place), true
	}
	for _, e := range r.scene.Entities() {
		if scene.Has[scene.Camera3D](e) {
			return e.World3D().Origin(), worldFrom(e.World3D()), true
		}
	}
	return from, sees, false
}

// worldFrom returns the matrix from the 3D world to the screen for a camera at a place.
func worldFrom(place scene.Matrix3D) scene.Matrix3D {
	w, h := float64(screenSize.X), float64(screenSize.Y)
	far := h / 2 / math.Tan(eyeAngle*math.Pi/360)
	lens := scene.Matrix3D{{far, 0, -w / 2, 0}, {0, -far, -h / 2, 0}, {0, 0, 0, 1}, {0, 0, -1, 0}}
	from, _ := place.Inverse() // a camera is never flat
	return lens.Mul(from)
}

// outline returns where an entity is seen in the 3D world, or nil if it is not in it.
func (r *run) outline(e *scene.Entity) *scene.Outline {
	at := e.Space()
	_, sees, ok := r.sight()
	if at == nil || !ok {
		return nil
	}
	// What is flat lies on the plane of X and Y, with Y down as in 2D.
	flat := at.World3D().Mul(scene.Stretch(api.Vec3{X: 1, Y: -1, Z: 1}))
	on := e.World().Apply(api.Vec2{})
	o := &scene.Outline{Middle: flat.Apply(api.Vec3{X: on.X, Y: on.Y}), Size: 1}
	o.At, o.Seen = sees.See(o.Middle)
	plane := sees.Mul(flat).Flat()
	o.Plane, o.Beside = plane.After(e.World()), plane
	if e != at {
		o.Beside = plane.After(e.Parent().Inside())
		return o
	}
	o.Beside = plane.After(e.Inside())
	if o.Seen {
		o.Frame = &scene.Frame{Transform: *scene.ComponentsOf[scene.Transform3D](e)[0], Parent: sees, Own: sees.Mul(e.World3D()), Covers: covers3D(e)}
		if e.Parent() != nil {
			o.Frame.Parent = sees.Mul(e.Parent().World3D())
		}
	}
	return o
}

// covers3D returns the box around what an entity shows, in its own space.
func covers3D(e *scene.Entity) *scene.Box {
	half, middle := api.Vec3{X: 1, Y: 1, Z: 1}, api.Vec3{}
	for _, c := range e.Components {
		switch of := c.Data.(type) {
		case *scene.Shape:
			half = of.Size.Mul(0.5)
		case *scene.Model:
			middle.Y = 1
		}
	}
	return &scene.Box{Min: middle.Sub(half), Max: middle.Add(half)}
}

// hitInWorld returns the entity at a point on the screen, or nil.
func (g *Game) hitInWorld(r *run, at api.Vec2) *protocol.Placement {
	var closest *scene.Entity
	near := math.Inf(1)
	from, _, _ := r.sight()
	for _, e := range r.scene.Entities() {
		o := r.outline(e)
		if o == nil || !o.Seen || e.IsHidden() {
			continue
		}
		away := o.Middle.Sub(from).Length()
		radius := float64(screenSize.Y) / 2 / math.Tan(eyeAngle*math.Pi/360) / away
		if math.Hypot(o.At.X-at.X, o.At.Y-at.Y) <= radius && away < near {
			closest, near = e, away
		}
	}
	if closest == nil {
		return nil
	}
	return g.placementOf(r, closest)
}

// extent3D returns the box around everything in the 3D world, or nil.
func (r *run) extent3D() (all *scene.Box) {
	for _, e := range r.scene.Entities() {
		if !e.Is3D() {
			continue
		}
		at, one := e.World3D().Origin(), api.Vec3{X: 1, Y: 1, Z: 1}
		box := scene.Box{Min: at.Sub(one), Max: at.Add(one)}
		if all != nil {
			box = box.With(*all)
		}
		all = &box
	}
	return all
}

// InWorld is a place in the 3D world, in metres.
func InWorld(x, y, z float64) Target {
	return inScene(fmt.Sprintf("%v, %v, %v in the world", x, y, z), func(r *run) (api.Vec2, bool) {
		_, sees, ok := r.sight()
		if !ok {
			return api.Vec2{}, false
		}
		return sees.See(api.Vec3{X: x, Y: y, Z: z})
	})
}

// Transform3D returns its place, rotation and scale in the 3D world, relative to its parent.
func (x *Entity) Transform3D() (at scene.Transform3D) {
	x.e.t.Helper()
	is3D := false
	x.ask(func(_ *run, in *scene.Entity) {
		if is3D = in.Is3D(); is3D {
			at = *scene.ComponentsOf[scene.Transform3D](in)[0]
		}
	})
	if !is3D {
		x.e.fail("%s has no place in the 3D world", x.name)
	}
	return at
}

// Place3D returns where it is in the 3D world.
func (x *Entity) Place3D() (at api.Vec3) {
	x.e.t.Helper()
	is3D := false
	x.ask(func(_ *run, in *scene.Entity) { at, is3D = in.World3D().Origin(), in.Is3D() })
	if !is3D {
		x.e.fail("%s has no place in the 3D world", x.name)
	}
	return at
}

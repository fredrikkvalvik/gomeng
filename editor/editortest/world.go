package editortest

import (
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// This file is the 3D world of a Game. It is only seen from the eye of the editor, and every
// entity in it is as large as a ball with a radius of a metre. The handles that move and turn
// an entity are not there: package ui tests those by themselves.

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

// worldFrom returns the matrix from the 3D world to the screen for an eye.
func worldFrom(eye scene.Eye) scene.Matrix3D {
	w, h := float64(screenSize.X), float64(screenSize.Y)
	far := h / 2 / math.Tan(eyeAngle*math.Pi/360)
	lens := scene.Matrix3D{{far, 0, -w / 2, 0}, {0, -far, -h / 2, 0}, {0, 0, 0, 1}, {0, 0, -1, 0}}
	from, _ := eye.Place().Inverse() // an eye is never flat
	return lens.Mul(from)
}

// outline returns where an entity is seen in the 3D world, or nil if it is not in it.
func (r *run) outline(e *scene.Entity) *scene.Outline {
	at := e.Space()
	if at == nil || r.show.Eye == nil {
		return nil
	}
	o := &scene.Outline{Middle: at.World3D().Origin(), Size: 1}
	o.At, o.Seen = worldFrom(*r.show.Eye).See(o.Middle)
	return o
}

// hitInWorld returns the entity at a point on the screen, or nil.
func (g *Game) hitInWorld(r *run, at api.Vec2) *protocol.Placement {
	var closest *scene.Entity
	near := math.Inf(1)
	for _, e := range r.scene.Entities() {
		o := r.outline(e)
		if o == nil || !o.Seen || e.IsHidden() {
			continue
		}
		away := o.Middle.Sub(r.show.Eye.Place().Origin()).Length()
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
		if r.show.Eye == nil {
			return api.Vec2{}, false
		}
		return worldFrom(*r.show.Eye).See(api.Vec3{X: x, Y: y, Z: z})
	})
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

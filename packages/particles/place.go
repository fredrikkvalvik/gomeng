package particles

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// place is where particles begin.
type place struct {
	ok    bool
	in3D  bool
	under script.EntityRef // what their pictures are under; empty for the scene
	at    script.Vec3      // as a child of that has it
	axes  [3]script.Vec3   // where the X, Y and Z of a Part go there
	layer int              // of the entity, added to that of what they are under
}

// turn turns a direction of a Part as the entity is turned.
func (p *place) turn(way script.Vec3) script.Vec3 {
	return p.axes[0].Mul(way.X).Add(p.axes[1].Mul(way.Y)).Add(p.axes[2].Mul(way.Z))
}

// placeOf returns where an entity is.
func placeOf(e script.Entity) place {
	if t, ok := script.Get[script.Transform3D](e); ok {
		return placeAt3D(e, t.Position, t.Rotation)
	}
	return placeAt(e, e.Position(), e.Rotation())
}

// placeAt returns a place that a 2D entity could have. It is in the scene if it can be, so that
// particles stay behind and live on. But only what is under a Fixed entity stays on the screen,
// only what is under a DepthSort is sorted, and only what is under a 3D entity is on its plane.
func placeAt(e script.Entity, at script.Vec2, turn float64) place {
	if has[script.Transform3D](e) {
		return placeAt3D(e, script.Vec3{X: at.X, Y: at.Y}, script.Vec3{Z: turn}) // which play refuses for a 2D effect
	}
	p := place{layer: e.Layer()}
	screen := script.Loaded[script.Screen](e)
	if has[script.Fixed](e) {
		p.under, p.layer = e.Ref(), 0
		at, p.ok = screen.Inside(e.Ref(), at)
		turn -= e.Rotation()
	} else {
		top := e
		for parent, ok := e.Parent(); ok; parent, ok = parent.Parent() {
			if has[script.Fixed](parent) || has[script.DepthSort](parent) || has[script.Transform3D](parent) {
				p.under = parent.Ref()
				break
			}
			turn += parent.Rotation()
			p.layer += parent.Layer()
			top = parent
		}
		beside := script.EntityRef{}
		if p.under.IsSet() {
			beside = top.Ref()
		}
		if p.ok = beside == e.Ref(); !p.ok {
			at, p.ok = screen.Convert(at, e.Ref(), beside)
		}
	}
	p.at = script.Vec3{X: at.X, Y: at.Y}
	right, down := script.Vec2{X: 1}.Rotated(turn), script.Vec2{Y: 1}.Rotated(turn)
	p.axes = [3]script.Vec3{{X: right.X, Y: right.Y}, {X: down.X, Y: down.Y}}
	return p
}

// placeAt3D returns a place that a 3D entity could have, in the scene.
func placeAt3D(e script.Entity, at, rotation script.Vec3) place {
	p := place{in3D: true, layer: e.Layer()}
	for parent, ok := e.Parent(); ok; parent, ok = parent.Parent() {
		p.layer += parent.Layer()
	}
	screen := script.Loaded[script.Screen](e)
	p.at, p.ok = screen.Convert3D(at, e.Ref(), script.EntityRef{})
	for i, axis := range [3]script.Vec3{{X: 1}, {Y: 1}, {Z: 1}} {
		tip, _ := screen.Convert3D(at.Add(turned(axis, rotation)), e.Ref(), script.EntityRef{})
		p.axes[i] = tip.Sub(p.at).Unit()
	}
	return p
}

// turned turns a direction as a Transform3D with this Rotation does: around Z, X and then Y.
func turned(v, rotation script.Vec3) script.Vec3 {
	around := func(degrees float64, a, b *float64) {
		sin, cos := math.Sincos(degrees * math.Pi / 180)
		*a, *b = *a*cos-*b*sin, *a*sin+*b*cos
	}
	around(rotation.Z, &v.X, &v.Y)
	around(rotation.X, &v.Y, &v.Z)
	around(rotation.Y, &v.Z, &v.X)
	return v
}

func has[T any](e script.Entity) bool {
	_, ok := script.Get[T](e)
	return ok
}

// withParents says if something is so for an entity or for anything that it moves with.
func withParents(e script.Entity, is func(script.Entity) bool) bool {
	for ok := true; ok; e, ok = e.Parent() {
		if is(e) {
			return true
		}
	}
	return false
}

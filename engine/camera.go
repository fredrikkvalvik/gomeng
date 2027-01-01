package engine

import (
	"cmp"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// unit is how many pixels one unit of an entity's position is. What is fixed to
// the screen is placed in the screen's own pixels.
func (g *game) unit(e *scene.Entity) float64 {
	if e.IsFixed() {
		return 1
	}
	return cmp.Or(g.settings.UnitPixels, 1)
}

// lens turns places in the scene into places on the game's screen. It is the
// only thing that knows both.
type lens struct {
	camera scene.Matrix
	unit   float64    // in pixels, for what is not fixed
	eye    *scene.Eye // of the editor; with it, only the 3D world is seen, from there
}

// lens looks through the first camera of the current scene, or else of the
// global one. Without a camera, the scene's origin is the corner of the screen.
func (g *game) lens() lens {
	unit := cmp.Or(g.settings.UnitPixels, 1)
	e := g.find(scene.Has[scene.Camera])
	if e == nil {
		return lens{camera: scene.Matrix{A: unit, D: unit}, unit: unit}
	}
	scale := scene.ComponentsOf[scene.Camera](e)[0].Zoom * unit
	at, screen := e.World(), g.screen()
	return lens{camera: scene.Matrix{
		A: scale, X: float64(screen.X)/2 - at.X*scale,
		D: scale, Y: float64(screen.Y)/2 - at.Y*scale,
	}, unit: unit}
}

// lensOf is the lens of the editor. Without an eye of its own, that is the game's.
func (g *game) lensOf(eye *scene.Eye) lens {
	l := g.lens()
	l.eye = eye
	return l
}

// of returns the matrix for the position of one entity: fixed ones stay where
// they are.
func (l lens) of(e *scene.Entity) scene.Matrix {
	if e.IsFixed() {
		return scene.NewTransform().Matrix()
	}
	return l.camera
}

// look returns the matrix for what an entity looks like, which is in pixels. A nil one stands
// for the scene.
func (l lens) look(e *scene.Entity) scene.Matrix {
	if e.IsFixed() {
		return e.World()
	}
	return l.camera.Mul(worldOf(e)).Mul(scene.Matrix{A: 1 / l.unit, D: 1 / l.unit})
}

// worldOf returns the World of an entity. For nil, that is the scene itself.
func worldOf(e *scene.Entity) scene.Matrix {
	if e == nil {
		return scene.NewTransform().Matrix()
	}
	return e.World()
}

// View returns the matrix that turns places in the scene into places on the
// game's screen, for an entity.
func (g *game) View(e *scene.Entity) scene.Matrix { return g.lens().of(e) }

// Look returns the matrix that turns places in what an entity looks like into
// places on the game's screen. They are in pixels, relative to the entity.
func (g *game) Look(e *scene.Entity) scene.Matrix { return g.lens().look(e) }

// view returns the part of the scene that is on the game's screen.
func (g *game) view() api.View {
	g.arrange()
	camera, screen := g.lens().camera, g.screen()
	size := api.Vec2{X: float64(screen.X) / camera.A, Y: float64(screen.Y) / camera.D}
	pixel := 0.
	if g.settings.SmallScreen {
		pixel = 1 / camera.A
	}
	return api.View{
		Center: api.Vec2{X: size.X/2 - camera.X/camera.A, Y: size.Y/2 - camera.Y/camera.D},
		Size:   size,
		Pixel:  pixel,
	}
}

// siblings returns the matrix that turns the position of an entity, and any
// other relative to the same parent, into a place on the game's screen. A nil one is in the
// scene and has no parent.
func (g *game) siblings(e *scene.Entity) scene.Matrix {
	m := g.View(e)
	if e != nil && e.Parent() != nil {
		m = m.Mul(e.Parent().Inside())
	}
	return m
}

// inside returns what a position of an entity is for its children and its map. It is
// false if the entity is flat.
func (g *game) inside(position api.Vec2, e *scene.Entity) (api.Vec2, bool) {
	g.arrange()
	if e.Is3D() {
		return position, true // it has the positions of its children already
	}
	if e.Space() != nil {
		inverse, ok := e.Inside().Inverse()
		return inverse.Apply(beside(e).Apply(position)), ok
	}
	inverse, ok := g.View(e).Mul(e.Inside()).Inverse()
	if !ok {
		return api.Vec2{}, false
	}
	return inverse.Apply(g.siblings(e).Apply(position)), true
}

// convert returns the position that to would have at a position of from. An empty ID stands
// for something without a parent. It is false if one of them is gone or flat.
func (g *game) convert(position api.Vec2, fromID, toID api.EntityID) (api.Vec2, bool) {
	from, to := g.Entity(fromID), g.Entity(toID)
	if from == nil && fromID.IsSet() || to == nil && toID.IsSet() {
		return api.Vec2{}, false
	}
	g.arrange()
	if in := from.Space(); in != nil && in == to.Space() {
		inverse, ok := beside(to).Inverse() // that needs no camera
		return inverse.Apply(beside(from).Apply(position)), ok
	}
	at, ok := g.toScreen(from, position)
	if !ok {
		return api.Vec2{}, false
	}
	var through *sight
	if s, ok := g.mainSight(); ok {
		through = &s
	}
	return g.fromScreen(to, at, through)
}

// convert3D returns the place that to would have at a place of from. An empty ID stands for
// something without a parent. It is false if one of them is gone or flat.
func (g *game) convert3D(place api.Vec3, from, to api.EntityID) (api.Vec3, bool) {
	outside := func(id api.EntityID) (scene.Matrix3D, bool) {
		if !id.IsSet() {
			return scene.Unmoved(), true
		}
		e := g.Entity(id)
		if e == nil {
			return scene.Matrix3D{}, false
		}
		return e.Parent().World3D(), true
	}
	a, okA := outside(from)
	b, okB := outside(to)
	inverse, ok := b.Inverse()
	if !okA || !okB || !ok {
		return api.Vec3{}, false
	}
	return inverse.Apply(a.Apply(place)), true
}

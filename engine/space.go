package engine

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/space"
)

// eye returns the camera whose 3D world fills the screen, or false if there is none.
func (g *game) eye() (space.Camera, bool) {
	if g.arrange(); !g.in3D {
		return space.Camera{}, false
	}
	screen := g.screen()
	e := g.find(func(e *scene.Entity) bool {
		cameras := scene.ComponentsOf[scene.Camera3D](e)
		return len(cameras) > 0 && cameras[0].Screen && !e.IsHidden()
	})
	if e == nil {
		return space.Camera{}, false
	}
	return cameraOf(e, float64(screen.X)/float64(screen.Y)), true
}

// cameraOf returns the camera of an entity with a Camera3D, for a picture that is this
// much wider than high.
func cameraOf(e *scene.Entity, ratio float64) space.Camera {
	c := scene.ComponentsOf[scene.Camera3D](e)[0]
	return space.Camera{Place: e.World3D(), Angle: c.Angle, Height: c.Height, Far: c.Far, Ratio: ratio}
}

// mostFiner is how many pixels a picture has at most to be drawn finer. In a larger one
// jagged edges can hardly be seen, and it would cost too much.
const mostFiner = 2560 * 1600

// partOf returns the matrix from the picture of the camera that fills the screen to a
// target, or nil if that is all of it. view turns places on the screen into those in the
// target.
func (g *game) partOf(view scene.Matrix, target *graphics.Target) *scene.Matrix {
	size, screen := target.Bounds(), g.screen()
	picture := scene.Matrix{A: float64(screen.X) / 2, X: float64(screen.X) / 2, D: -float64(screen.Y) / 2, Y: float64(screen.Y) / 2}
	drawn := scene.Matrix{
		A: 2 / float64(size.Dx()), X: -1 - 2*float64(size.Min.X)/float64(size.Dx()),
		D: -2 / float64(size.Dy()), Y: 1 + 2*float64(size.Min.Y)/float64(size.Dy()),
	}
	part := drawn.Mul(view).Mul(picture)
	const same = 1e-9
	if math.Abs(part.A-1) < same && math.Abs(part.D-1) < same && math.Abs(part.X) < same && math.Abs(part.Y) < same {
		return nil
	}
	return &part
}

// show3D draws the 3D world on all of a target. A sharp one shows its pixels as they are.
func (g *game) show3D(target *graphics.Target, world *space.World, sharp bool) {
	size := target.Bounds().Size()
	target.DrawWorld(world.Picture(!sharp && size.X*size.Y <= mostFiner))
}

// world3D returns the 3D world as a camera sees it, in a picture of a height.
func (g *game) world3D(camera space.Camera, parts []drawn, height float64) *space.World {
	w := &space.World{Camera: camera}
	g.surround(w)
	flats := map[*scene.Entity]int{} // where in Things what is flat on an entity is
	for _, p := range parts {
		at := p.entity.Space()
		if at == nil {
			continue
		}
		if at == p.entity && p.picture == nil {
			g.addSolids(w, at)
		}
		sheet := &graphics.Sheet{}
		g.drawPart(sheet.Target(), p, func() scene.Matrix { return g.onSheet(p.entity, g.fine(at, camera, height)) })
		if len(sheet.Drawings) == 0 {
			continue
		}
		if _, ok := flats[at]; !ok {
			flats[at] = len(w.Things)
			w.Things = append(w.Things, g.flatOn(at, w, height))
		}
		flat := w.Things[flats[at]].Flat
		flat.Drawings = append(flat.Drawings, sheet.Drawings...)
	}
	g.addPictures(w, height)
	return w
}

// flatOn returns what is flat on a 3D entity, still without drawings.
func (g *game) flatOn(e *scene.Entity, w *space.World, height float64) space.Thing {
	turn, place := turnOf(e), e.World3D()
	lit, shadow := shadingOf(e)
	fine := g.fine(e, w.Camera, height)
	sheet := scene.Stretch(api.Vec3{X: 1 / fine, Y: 1 / fine, Z: 1})
	flat := &space.Flat{
		Plane:  space.Plane(place, turn, w.Camera.Place).Mul(sheet),
		Turned: turn == api.TurnUpright || turn == api.TurnCamera,
		Lit:    lit,
	}
	if flat.Turned {
		flat.Shade = space.Plane(place, turn, space.Alike(space.LookAlong(w.Sun.Way), w.Camera.Place)).Mul(sheet)
	}
	return space.Thing{Layer: e.Layer(), Shadow: shadow, Flat: flat}
}

// turnOf says how what is flat on a 3D entity is turned.
func turnOf(e *scene.Entity) api.Turn {
	if facing := scene.ComponentsOf[scene.Facing](e); len(facing) > 0 {
		return facing[0].Turn
	}
	return api.TurnEntity
}

// mostFine is how many pixels a sheet has at most for each one of an image.
const mostFine = 8

// fine returns how many pixels a sheet has for each unit of the scene. Text is made for a
// size, so there are only a few of those: else it would be made anew, and look a little
// different, whenever the camera moves.
func (g *game) fine(e *scene.Entity, camera space.Camera, height float64) float64 {
	return g.fineAt(e.World3D(), g.unit(e), camera, height)
}

// fineAt is fine for something at a place, for which a unit has this many pixels.
func (g *game) fineAt(place scene.Matrix3D, unit float64, camera space.Camera, height float64) float64 {
	if g.settings.SmallScreen {
		return unit
	}
	pixels := camera.Pixels(place.Origin(), height) * place.Axis(1).Length() / unit
	step := math.Exp2(math.Ceil(math.Log2(max(pixels, 1e-3))))
	return unit * min(max(step, 1), mostFine)
}

// onSheet returns the matrix for what an entity looks like, on a sheet with this many
// pixels for each unit.
func (g *game) onSheet(e *scene.Entity, fine float64) scene.Matrix {
	unit := g.unit(e)
	return scene.Matrix{A: fine, D: fine}.Mul(e.World()).Mul(scene.Matrix{A: 1 / unit, D: 1 / unit})
}

// addSolids adds the solids of a 3D entity.
func (g *game) addSolids(w *space.World, e *scene.Entity) {
	for _, c := range e.Components {
		for _, solid := range g.solidsOf(e, c) {
			lit, shadow := shadingOf(e)
			tint := tintOf(e)
			solid.Solid.Place = e.World3D().Mul(solid.Solid.Place)
			solid.Solid.Tint = tint.Mul(solid.Solid.Tint)
			solid.Solid.Lit = solid.Solid.Lit && lit
			solid.Layer, solid.Shadow = e.Layer(), shadow
			solid.Through = solid.Through || solid.Solid.Tint.A < 1
			if solid.Solid.Tint.A > 0 {
				w.Things = append(w.Things, solid)
			}
		}
	}
}

// solidsOf returns what a component looks like in 3D, relative to its entity. This is the
// place to add a kind of component that is solid.
func (g *game) solidsOf(e *scene.Entity, c *scene.Component) []space.Thing {
	switch data := c.Data.(type) {
	case *scene.Shape:
		color, err := parseColor(data.Color)
		if err != nil {
			g.warnOnce("shape not shown: "+err.Error(), e)
			return nil
		}
		size := data.Size
		if data.Form == api.FormPlane {
			size.Y = 1 // it has no height that could flatten its light
		}
		mesh := space.Shape(data.Form)
		return []space.Thing{{Around: mesh.Box(), Solid: &graphics.Solid{
			Mesh: mesh, Place: scene.Stretch(size), Tint: graphics.White.Times(color), Both: data.Form == api.FormPlane, Lit: true,
		}}}
	case *scene.Model:
		return g.modelSolids(c, data)
	case *scene.MeshShape:
		return g.meshes.solids(data.Mesh())
	}
	return nil
}

// shadingOf says if an entity takes light and throws a shadow.
func shadingOf(e *scene.Entity) (lit, shadow bool) {
	for ; e != nil; e = e.Parent() {
		if own := scene.ComponentsOf[scene.Shading](e); len(own) > 0 {
			return own[0].Lit, own[0].Shadow
		}
	}
	return true, true
}

// surround adds the light and the sky.
func (g *game) surround(w *space.World) {
	const surroundings api.ComponentName = "Surroundings"
	around := scene.Surroundings{}
	start, err := scene.EngineTypes().New(surroundings)
	if err == nil {
		around = *start.Data.(*scene.Surroundings)
	}
	if e := g.find(shown[scene.Surroundings]); e != nil {
		around = *scene.ComponentsOf[scene.Surroundings](e)[0]
	} else if g.dark {
		around.Sky = api.HexBlack
	}
	w.Sky, w.Light = colorOr(around.Sky, graphics.White), brightness(around.Light, 1)
	fog := colorOr(around.Fog, graphics.White)
	w.Fog = graphics.Fog{Color: [3]float32{fog.R, fog.G, fog.B}, Start: around.FogStart, End: around.FogEnd}
	w.Sun.Way = api.Vec3{Y: -1}
	if e := g.find(shown[scene.Light]); e != nil {
		light := scene.ComponentsOf[scene.Light](e)[0]
		w.Sun = space.Sun{Way: e.World3D().Axis(2).Unit().Mul(-1), Light: brightness(light.Color, light.Strength)}
		if light.Shadows {
			w.Sun.Reach = light.Reach
		}
	} else if g.daylight {
		w.Sun = space.Sun{Way: api.Vec3{X: -0.4, Y: -1, Z: -0.6}.Unit(), Light: brightness(api.HexWhite, 1), Reach: 30}
	}
}

// shown says if an entity has a component, and is not hidden.
func shown[T any](e *scene.Entity) bool { return scene.Has[T](e) && !e.IsHidden() }

func colorOr(text api.HexColor, or graphics.Tint) graphics.Tint {
	c, err := parseColor(text)
	if err != nil {
		return or
	}
	return graphics.White.Times(c)
}

// brightness returns how much light of a color there is. A light with half of the
// brightness of white, as the eye sees it, is much less than half of the light.
func brightness(text api.HexColor, strength float64) (light [3]float32) {
	c := colorOr(text, graphics.White)
	for i, part := range []float32{c.R, c.G, c.B} {
		light[i] = float32(math.Pow(float64(part), 2.2) * strength)
	}
	return light
}

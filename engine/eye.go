package engine

import (
	"image"
	"image/color"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/space"
)

// How the 3D world is seen through the eye of the editor.
const (
	eyeAngle = 45
	eyeFar   = 2000
)

// cameraFor returns the camera at the eye of the editor.
func (g *game) cameraFor(eye *scene.Eye) space.Camera {
	screen := g.screen()
	return space.Camera{Place: eye.Place(), Angle: eyeAngle, Far: eyeFar, Ratio: float64(screen.X) / float64(screen.Y)}
}

// drawFor draws the 3D world for the editor, with a grid on the ground. view is that of
// drawScene.
func (g *game) drawFor(target *graphics.Target, view scene.Matrix, eye *scene.Eye, parts []drawn) {
	camera := g.cameraFor(eye)
	camera.Part = g.partOf(view, target)
	w := g.world3D(camera, parts, view.D*float64(g.settings.Height))
	w.Fog = graphics.Fog{} // the eye can be much farther away than the camera of the game
	if w.Sun.Reach > 0 {
		w.Sun.Reach += eye.Distance
	}
	if g.cutout {
		w.Sky = graphics.Tint{}
	} else {
		w.Things = append(w.Things, gridFor(eye)...)
	}
	g.show3D(target, w, false)
}

// A grid is a picture of one square that repeats: first of a metre, and then of ten.
var grids = []struct {
	size    float64
	texture *graphics.Texture
}{{1, square(64, 1, 70)}, {10, square(256, 1, 150)}}

// square is a picture with a line on two of its sides.
func square(size, line int, alpha uint8) *graphics.Texture {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for at := range size {
		for wide := range line {
			img.Set(at, wide, color.NRGBA{40, 44, 52, alpha})
			img.Set(wide, at, color.NRGBA{40, 44, 52, alpha})
		}
	}
	return graphics.NewTexture(img, true, true)
}

// gridFor returns the grid on the ground around the middle of what the eye sees.
func gridFor(eye *scene.Eye) (things []space.Thing) {
	from := eye.Place().Origin()
	// A little closer to the eye than the ground is, so that a floor does not hide it, and
	// the lines through the middle closer still. It looks the same from there.
	closer := func(by float64) scene.Matrix3D {
		return scene.MoveTo(from).Mul(scene.Stretch(api.Vec3{X: by, Y: by, Z: by})).Mul(scene.MoveTo(from.Mul(-1)))
	}
	reach := min(max(10*eye.Distance, 50), eyeFar/2)
	add := func(mesh *graphics.Mesh, by float64, texture *graphics.Texture, tint graphics.Tint) {
		things = append(things, space.Thing{Around: mesh.Box(), Through: texture != nil, Solid: &graphics.Solid{
			Mesh: mesh, Place: closer(by), Tint: tint, Texture: texture, Both: true,
		}})
	}
	for _, grid := range grids {
		half := math.Ceil(reach / grid.size)
		x, z := math.Round(eye.Middle.X/grid.size), math.Round(eye.Middle.Z/grid.size)
		add(sheetOf(grid.size, api.Vec2{X: x - half, Y: z - half}, api.Vec2{X: x + half, Y: z + half}), 0.998, grid.texture, graphics.White)
	}
	// X is red and Z is blue, as in the inspector.
	wide := eye.Distance / 500
	add(sheetOf(1, api.Vec2{X: eye.Middle.X - reach, Y: -wide}, api.Vec2{X: eye.Middle.X + reach, Y: wide}), 0.997, nil, graphics.Tint{R: 0.8, G: 0.2, B: 0.2, A: 1})
	add(sheetOf(1, api.Vec2{X: -wide, Y: eye.Middle.Z - reach}, api.Vec2{X: wide, Y: eye.Middle.Z + reach}), 0.997, nil, graphics.Tint{R: 0.2, G: 0.35, B: 0.85, A: 1})
	return things
}

// sheetOf returns a part of the ground between two corners, counted in squares of a size.
func sheetOf(size float64, first, last api.Vec2) *graphics.Mesh {
	mesh := &graphics.Mesh{Corners: []uint32{0, 2, 1, 1, 2, 3}, Once: true}
	for _, at := range []api.Vec2{first, {X: last.X, Y: first.Y}, {X: first.X, Y: last.Y}, last} {
		mesh.Points = append(mesh.Points, graphics.Point{
			At: api.Vec3{X: at.X * size, Z: at.Y * size}, Normal: api.Vec3{Y: 1}, From: api.Vec2{X: at.X - first.X, Y: at.Y - first.Y}, Tint: graphics.White,
		})
	}
	return mesh
}

// Outline returns where an entity in the 3D world is seen: through the camera that fills
// the screen, or from an eye. It is nil for others.
func (g *game) Outline(e *scene.Entity, eye *scene.Eye) *scene.Outline {
	g.arrange()
	at := e.Space()
	if at == nil {
		return nil
	}
	o := &scene.Outline{Middle: at.World3D().Origin()}
	s, ok := g.sightOf(g.lensOf(eye))
	if !ok {
		return o
	}
	flat := e.World().Apply(api.Vec2{})
	middle := s.plane(at).Apply(api.Vec3{X: flat.X, Y: flat.Y})
	o.At, o.Seen = s.onScreen(middle)
	back, _ := s.picture.Inverse()
	unit := g.unit(e)
	sees := s.camera.Sees().Before(back)
	plane := sees.Mul(s.plane(at)).Flat()
	o.Plane = plane.After(e.World().Mul(scene.Matrix{A: 1 / unit, D: 1 / unit}))
	o.Beside = plane.After(beside(e))
	line := func(places ...api.Vec3) {
		for i := 1; i < len(places); i++ {
			if from, to, ok := s.camera.Line(places[i-1], places[i]); ok {
				o.Lines = append(o.Lines, []api.Vec2{back.Apply(from), back.Apply(to)})
			}
		}
	}
	var all []api.Vec3
	for _, shape := range g.shapesIn3D(e, s) {
		all = append(all, shape...)
		if len(shape) == 4 {
			line(append(shape, shape[0])...)
			continue
		}
		// The corners of a box differ in one bit for each side.
		for i := range shape {
			for _, bit := range []int{1, 2, 4} {
				if i&bit == 0 {
					line(shape[i], shape[i|bit])
				}
			}
		}
	}
	if e == at {
		o.Frame = g.frameOf(e, s, sees)
		for _, c := range e.Components {
			for _, shape := range hint(c) {
				for i := range shape {
					shape[i] = e.World3D().Apply(shape[i])
				}
				line(shape...)
			}
		}
	}
	if len(all) > 0 {
		box := scene.Box{Min: all[0], Max: all[0]}
		for _, p := range all {
			box = box.With(scene.Box{Min: p, Max: p})
		}
		middle, o.Size = box.Min.Add(box.Max).Mul(0.5), box.Max.Sub(box.Min).Length()/2
	}
	o.Middle = middle
	return o
}

// frameOf returns how to move and stretch an entity with a Transform3D. sees goes from the
// world to the game's screen, for s.
func (g *game) frameOf(e *scene.Entity, s sight, sees scene.Matrix3D) *scene.Frame {
	f := &scene.Frame{Transform: *scene.ComponentsOf[scene.Transform3D](e)[0], Parent: sees, Own: sees.Mul(e.World3D())}
	if e.Parent() != nil {
		f.Parent = sees.Mul(e.Parent().World3D())
	}
	cover := func(b scene.Box) {
		if f.Covers != nil {
			b = b.With(*f.Covers)
		}
		f.Covers = &b
	}
	if b, ok := g.bodyOf(e); ok {
		for _, t := range b.things {
			cover(t.Solid.Place.Around(t.Around))
		}
		return f
	}
	// What is flat covers a part of the plane that its Facing gives it.
	turn, unit := turnOf(e), g.unit(e)
	if turn == api.TurnUpright || turn == api.TurnCamera {
		f.Own = sees.Mul(s.plane(e)).Mul(scene.Stretch(api.Vec3{X: 1, Y: -1, Z: 1}))
	}
	for _, area := range g.Areas(e) {
		for _, at := range cornersOf(area) {
			place := api.Vec3{X: at.X / unit, Y: -at.Y / unit}
			if turn == api.TurnGround {
				place = api.Vec3{X: at.X / unit, Z: at.Y / unit}
			}
			cover(scene.Box{Min: place, Max: place})
		}
	}
	return f
}

// hint returns lines for a component that cannot be seen itself but has a direction,
// relative to its entity.
func hint(c *scene.Component) [][]api.Vec3 {
	tip := api.Vec3{Z: -1}
	switch data := c.Data.(type) {
	case *scene.Light:
		return [][]api.Vec3{{{}, tip}, {{X: 0.15, Z: -0.75}, tip, {X: -0.15, Z: -0.75}}}
	case *scene.Camera3D:
		up := 0.5
		if data.Angle > 0 {
			up = min(math.Tan(data.Angle*math.Pi/360), 2)
		}
		a, b := api.Vec3{X: -1.6 * up, Y: -up, Z: -1}, api.Vec3{X: 1.6 * up, Y: -up, Z: -1}
		c, d := api.Vec3{X: 1.6 * up, Y: up, Z: -1}, api.Vec3{X: -1.6 * up, Y: up, Z: -1}
		return [][]api.Vec3{{a, b, c, d, a, {}, b}, {c, {}, d}}
	}
	return nil
}

package engine

import (
	"errors"
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/space"
)

// pictures is what the systems of a game let the player see besides the entities, as they
// listed it at the end of the last update.
type pictures struct {
	flat  []systemPicture
	in3D  []systemPicture3D
	looks map[spriteLook]*pictureVisual
}

type systemPicture struct {
	api.Picture
	visual *pictureVisual // nil if there is nothing to see
}

type systemPicture3D struct {
	api.Picture3D
	visual *pictureVisual // nil if there is nothing to see
}

// pictureVisual is the image of a picture.
type pictureVisual struct {
	spriteVisual
	plain bool // it is a color, which has no size of its own
}

// spriteLook is what decides which image a sprite shows.
type spriteLook struct {
	image            api.ImageRef
	sheet            api.SheetRef
	animation        api.AnimationRef
	direction, frame int
}

// paint asks the systems what is to be seen now.
func (g *game) paint() {
	all := &g.pictures
	was3D := len(all.in3D) > 0
	all.flat, all.in3D = all.flat[:0], all.in3D[:0]
	each(g, func(s painter) {
		for _, p := range s.Pictures() {
			if g.canBeSeen(p.Tint, p.Position.X, p.Position.Y, p.Offset.X, p.Offset.Y, p.Rotation, p.Size.X, p.Size.Y) {
				all.flat = append(all.flat, systemPicture{p, g.visualOfSprite(p.Sprite)})
			}
		}
	})
	each(g, func(s painter3D) {
		for _, p := range s.Pictures3D() {
			if g.canBeSeen(p.Tint, p.Position.X, p.Position.Y, p.Position.Z, p.Offset.X, p.Offset.Y, p.Rotation, p.Size.X, p.Size.Y, p.Along.X, p.Along.Y, p.Along.Z) {
				all.in3D = append(all.in3D, systemPicture3D{p, g.visualOfSprite(p.Sprite)})
			}
		}
	})
	if was3D != (len(all.in3D) > 0) {
		g.arranged = false
	}
}

// wipe forgets the pictures and the overlays, because the systems that listed them are gone.
func (g *game) wipe() {
	g.pictures.flat, g.pictures.in3D, g.arranged = nil, nil, false
	g.overlays.listed, g.overlays.fresh = false, false
}

// lookAtPictures finds out what the pictures can show now that images or sheets have changed.
func (g *game) lookAtPictures() {
	clear(g.pictures.looks)
	for i := range g.pictures.flat {
		p := &g.pictures.flat[i]
		p.visual = g.visualOfSprite(p.Sprite)
	}
	for i := range g.pictures.in3D {
		p := &g.pictures.in3D[i]
		p.visual = g.visualOfSprite(p.Sprite)
	}
}

// canBeSeen says if there is something to see with a tint, and with numbers that say where and
// how large a picture is.
func (g *game) canBeSeen(tint api.Color, numbers ...float64) bool {
	sum := tint.R + tint.G + tint.B + tint.A
	for _, n := range numbers {
		sum += math.Abs(n)
	}
	if math.IsNaN(sum) || math.IsInf(sum, 0) {
		g.failOnce("picture not shown", errors.New("one of its numbers is not a number, or endless"))
		return false
	}
	return tint.A > 0
}

// visualOfSprite returns how the sprite of a picture looks, or nil if there is nothing to see.
// What is not there is looked for only once.
func (g *game) visualOfSprite(s api.Sprite) *pictureVisual {
	look := spriteLook{s.Image, s.Sheet, s.Animation, s.Direction, s.Frame}
	if v, known := g.pictures.looks[look]; known {
		return v
	}
	var v *pictureVisual
	if !s.Image.IsSet() && !s.Shown().IsSet() {
		white, _ := g.plain.frame(api.HexWhite, api.NoColor, unchanged)
		v = &pictureVisual{spriteVisual{image: white.image, style: g.style(api.NoFilter).OfPlain()}, true}
	} else {
		if err := g.fetchSprite(&s); err != nil {
			g.failOnce("picture not shown", err)
		}
		if shown, ok := g.spriteVisualOf(&s); ok {
			v = &pictureVisual{shown, false}
		}
	}
	if g.pictures.looks == nil {
		g.pictures.looks = map[spriteLook]*pictureVisual{}
	}
	g.pictures.looks[look] = v
	return v
}

// drawnPictures returns the flat pictures of which something can be seen.
func (g *game) drawnPictures() (parts []drawn) {
	for i := range g.pictures.flat {
		p := &g.pictures.flat[i]
		if under, ok := g.isUnder(p.Under); ok && p.visual != nil {
			parts = append(parts, drawn{entity: under, strip: allStrips, picture: p})
		}
	}
	return parts
}

// isUnder returns what a picture moves with, which is nil for the scene. It is false if that is
// gone or hidden.
func (g *game) isUnder(ref api.EntityRef) (*scene.Entity, bool) {
	if !ref.IsSet() {
		return nil, true
	}
	e := g.Entity(ref.ID())
	return e, e != nil && !e.IsHidden()
}

// sized returns the matrix that gives an image a size in units. Zero is its own size, for which
// a unit has this many pixels.
func (v *pictureVisual) sized(size api.Vec2, unit float64) scene.Matrix {
	if size == (api.Vec2{}) && !v.plain {
		return scene.Matrix{A: 1 / unit, D: 1 / unit}
	}
	own := v.image.Bounds().Size()
	return scene.Matrix{A: size.X / float64(own.X), D: size.Y / float64(own.Y)}
}

// inUnder returns the matrix from the picture, in pixels of its image, to what it is under, in
// units. unit is how many pixels one has there.
func (p *systemPicture) inUnder(under *scene.Entity, unit float64) scene.Matrix {
	at := p.Position
	if under != nil {
		at = under.Grid().Apply(at)
	}
	t := scene.Transform{Position: at.Add(p.Offset), Rotation: p.Rotation, Scale: api.Vec2{X: 1, Y: 1}}
	return t.Matrix().Mul(p.visual.sized(p.Size, unit))
}

// drawPicture draws a flat picture. look is the matrix for what the entity that it is under
// looks like.
func (g *game) drawPicture(target *graphics.Target, p drawn, look scene.Matrix) {
	p.picture.visual.draw(target, look.Mul(g.inLook(p)), tinted(tintOf(p.entity), p.picture.Tint, p.picture.Glow))
}

// inLook returns the matrix from a flat picture, in pixels of its image, to what the entity
// that it is under looks like.
func (g *game) inLook(p drawn) scene.Matrix {
	unit := g.unit(p.entity)
	return scene.Matrix{A: unit, D: unit}.Mul(p.picture.inUnder(p.entity, unit))
}

// addPictures adds the pictures of the 3D world, for a picture of a height.
func (g *game) addPictures(w *space.World, height float64) {
	for i := range g.pictures.in3D {
		p := &g.pictures.in3D[i]
		under, place, ok := g.placeOf(p)
		if !ok {
			continue
		}
		unit := g.unit(nil)
		fine := g.fineAt(place, unit, w.Camera, height)
		turned := scene.Transform{Position: p.Offset, Rotation: p.Rotation + w.Camera.Turned(place.Origin(), p.Along), Scale: api.Vec2{X: 1, Y: 1}}
		sheet := &graphics.Sheet{}
		p.visual.draw(sheet.Target(),
			scene.Matrix{A: fine, D: fine}.Mul(turned.Matrix()).Mul(p.visual.sized(p.Size, unit)),
			tinted(tintOf(under), p.Tint, p.Glow))
		w.Things = append(w.Things, space.Thing{Layer: under.Layer() + p.Layer, Flat: &space.Flat{
			Drawings: sheet.Drawings,
			Plane:    space.Plane(place, api.TurnCamera, w.Camera.Place).Mul(scene.Stretch(api.Vec3{X: 1 / fine, Y: 1 / fine, Z: 1})),
			Turned:   true,
			NoDepth:  true,
		}})
	}
}

// placeOf returns what a picture in the 3D world is under, and the matrix from its own space to
// the world. It is false if there is nothing to see.
func (g *game) placeOf(p *systemPicture3D) (under *scene.Entity, place scene.Matrix3D, ok bool) {
	under, ok = g.isUnder(p.Under)
	if !ok || p.visual == nil {
		return nil, place, false
	}
	if under != nil && !under.Is3D() {
		g.failOnce("picture not shown", fmt.Errorf("it is in the 3D world, so it cannot move with %s, which is 2D", under))
		return nil, place, false
	}
	return under, under.World3D().Mul(scene.MoveTo(p.Position)), true
}

// around3D returns the smallest box that a picture of the 3D world is in, from wherever it is
// seen.
func (g *game) around3D(p *systemPicture3D) (box scene.Box, ok bool) {
	_, place, ok := g.placeOf(p)
	if !ok {
		return box, false
	}
	area := p.visual.sized(p.Size, g.unit(nil)).Around(p.visual.area())
	far := 0.
	for _, corner := range cornersOf(area) {
		far = max(far, corner.Length())
	}
	far = (far + p.Offset.Length()) * max(place.Axis(0).Length(), place.Axis(1).Length())
	at, out := place.Origin(), api.Vec3{X: far, Y: far, Z: far}
	return scene.Box{Min: at.Sub(out), Max: at.Add(out)}, true
}

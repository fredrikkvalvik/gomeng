package engine

import (
	"cmp"
	"iter"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// visual is how a component looks. Everything that has to do with seeing it
// uses this: drawing, clicking and outlines. If it is a shape as well, that says
// where it can be clicked instead of its area.
type visual interface {
	// area is what it covers, in pixels relative to the entity.
	area() scene.Rect
	// draw draws it with the entity's origin at that of place, and its colors
	// multiplied with tint.
	draw(target *graphics.Target, place scene.Matrix, tint graphics.Tint)
}

// visualOf returns how a component looks, or nil if there is nothing to see.
// This is the place to add a kind of component that can be seen.
func (g *game) visualOf(e *scene.Entity, c *scene.Component) visual {
	switch data := c.Data.(type) {
	case *scene.Sprite:
		if v, ok := g.spriteVisualOf(data); ok {
			return v
		}
	case *scene.Tilemap:
		return g.tilemapVisual(e, data)
	case *scene.Text:
		words := g.themed(e, data)
		if buttons := scene.ComponentsOf[scene.Button](e); len(buttons) > 0 && buttons[0].Disabled {
			return g.fonts.visual(words, faint)
		}
		return g.fonts.visual(words, 1)
	case *scene.Panel:
		return g.panelVisual(e, data)
	case *scene.Button:
		return g.buttonVisual(e, data)
	case *scene.View3D:
		return viewVisual{g, c, data}
	}
	return nil
}

// spriteVisual is an image that has its origin at the entity.
type spriteVisual struct {
	image  *graphics.Image
	style  draw.Style
	origin api.Origin
	offset api.Vec2 // of its sheet
}

// spriteVisualOf returns how a sprite looks, or false if there is nothing to see.
func (g *game) spriteVisualOf(s *scene.Sprite) (spriteVisual, bool) {
	img := g.imageOf(s)
	if img == nil {
		return spriteVisual{}, false
	}
	sheet := g.sheetOf(s)
	return spriteVisual{img, g.style(sheet.Filter), sheet.Origin, sheet.DrawOffset}, true
}

func (v spriteVisual) area() scene.Rect {
	size := v.image.Bounds().Size()
	area := around(api.Vec2{X: float64(size.X), Y: float64(size.Y)})
	if v.origin == api.OriginBottom {
		area.Min.Y, area.Max.Y = -float64(size.Y), 0
	}
	return scene.Rect{
		Min: api.Vec2{X: area.Min.X + v.offset.X, Y: area.Min.Y + v.offset.Y},
		Max: api.Vec2{X: area.Max.X + v.offset.X, Y: area.Max.Y + v.offset.Y},
	}
}

func (v spriteVisual) draw(target *graphics.Target, place scene.Matrix, tint graphics.Tint) {
	draw.Image(target, v.image, from(v.area().Min, place), tint, v.style, draw.Whole(v.image)...)
}

// from returns place for something that begins at a corner instead of the origin.
func from(corner api.Vec2, place scene.Matrix) scene.Matrix {
	return place.Mul(scene.Matrix{A: 1, D: 1, X: corner.X, Y: corner.Y})
}

// style is how an image with a filter is drawn. An empty one is that of the game.
func (g *game) style(filter api.Filter) draw.Style {
	switch {
	case g.settings.SmallScreen:
		return draw.Pixels
	case cmp.Or(filter, g.settings.Filter) == api.Smooth:
		return draw.Smooth
	}
	return draw.Crisp
}

// drawScene draws all entities and pictures as a lens shows them, over what the camera of the
// 3D world sees. view turns places on the game's screen into places in target.
func (g *game) drawScene(target *graphics.Target, view scene.Matrix, lens lens) {
	g.arrange()
	parts := g.order(lens, g.drawnPictures()...)
	if lens.eye != nil {
		g.drawFor(target, view, lens.eye, parts)
		return
	}
	if g.in3D {
		if camera, ok := g.eye(); ok {
			camera.Part = g.partOf(view, target)
			height := view.D * float64(g.settings.Height)
			g.show3D(target, g.world3D(camera, parts, height), g.settings.SmallScreen)
		}
	}
	for _, p := range parts {
		if g.in3D && p.entity.Space() != nil {
			continue
		}
		g.drawPart(target, p, func() scene.Matrix { return view.Mul(lens.look(p.entity)) })
	}
}

// drawPart draws a picture, or what is 2D of a part of an entity. place returns the matrix for
// what the entity looks like, and is only called if there is something to see.
func (g *game) drawPart(target *graphics.Target, p drawn, place func() scene.Matrix) {
	if p.picture != nil {
		g.drawPicture(target, p, place())
		return
	}
	var at scene.Matrix
	var tint graphics.Tint
	placed := false
	for _, c := range p.entity.Components {
		v := g.visualOf(p.entity, c)
		if v = ofRow(v, p); v == nil {
			continue
		}
		if !placed {
			at, tint, placed = place(), tintOf(p.entity), true
		}
		v.draw(target, at, tint)
	}
}

// At returns the topmost entity that can be seen at a point on the game's
// screen. If there is none, it returns the topmost one with an Area there, or
// nil. With an eye, only the 3D world is seen, from there.
func (g *game) At(p api.Vec2, eye *scene.Eye) *scene.Entity {
	lens := g.lensOf(eye)
	e := g.topmost(lens, p, g.seen).entity
	if e == nil {
		e = g.topmost(lens, p, g.touched).entity
	}
	if e != nil {
		if maker := g.scenery.maker(e); maker.IsSet() {
			return g.Entity(maker)
		}
	}
	return e
}

// topmost returns the first entity from the top that has one of its shapes at a
// point on the game's screen, or a hit of nothing.
func (g *game) topmost(lens lens, p api.Vec2, shapes func(*scene.Entity) []shape) hit {
	for h := range g.under(lens, p, shapes) {
		return h
	}
	return hit{}
}

// ofRow returns what is seen of a visual in a part of an entity, or nil.
func ofRow(v visual, p drawn) visual {
	if tiles, ok := v.(tilemapVisual); ok {
		tiles.strip = p.strip
		return tiles
	}
	if p.first() {
		return v
	}
	return nil
}

// ofPart returns those of the shapes of an entity that are in a part of it.
func ofPart(shapes []shape, p drawn) (found []shape) {
	for _, s := range shapes {
		if v, ok := s.(tilemapVisual); ok {
			v.strip = p.strip
			found = append(found, v)
		} else if p.first() {
			found = append(found, s)
		}
	}
	return found
}

// under goes through the entities that have one of their shapes at a point on the
// game's screen, from the top. The 3D world is behind all others, or in a View3D.
func (g *game) under(lens lens, p api.Vec2, shapes func(*scene.Entity) []shape) iter.Seq[hit] {
	return func(yield func(hit) bool) {
		g.arrange()
		done := map[*scene.Entity]bool{} // of those with more than one part
		parts := g.order(lens)
		for _, part := range slices.Backward(parts) {
			e := part.entity
			if done[e] || lens.eye != nil || g.in3D && e.Space() != nil {
				continue
			}
			if g.in3D && !g.underView(e, p, parts, shapes, yield) {
				return
			}
			found := ofPart(shapes(e), part)
			if len(found) == 0 {
				continue
			}
			inverse, ok := lens.look(e).Inverse()
			if !ok {
				continue // it is flat
			}
			local := inverse.Apply(p)
			if !slices.ContainsFunc(found, func(s shape) bool { return s.Contains(local) }) {
				continue
			}
			if part.strip != allStrips {
				done[e] = true
			}
			if !yield(hit{entity: e}) {
				return
			}
		}
		if s, ok := g.sightOf(lens); ok {
			for _, h := range g.seenAt(p, s, parts, shapes) {
				if !yield(h) {
					return
				}
			}
		}
	}
}

// underView is under for what is seen in the View3D of an entity. It is false if there is
// no more to do.
func (g *game) underView(e *scene.Entity, p api.Vec2, parts []drawn, shapes func(*scene.Entity) []shape, yield func(hit) bool) bool {
	for _, v := range scene.ComponentsOf[scene.View3D](e) {
		s, ok := g.through(e, v)
		if !ok || !s.shows(p) {
			continue
		}
		for _, h := range g.seenAt(p, s, parts, shapes) {
			if !yield(h) {
				return false
			}
		}
	}
	return true
}

// pointable returns the shapes in which an entity can be seen or touched.
func (g *game) pointable(e *scene.Entity) []shape { return append(g.seen(e), g.touched(e)...) }

// shape is a part of an entity that can be pointed at.
type shape interface {
	// Contains says if a point, in pixels relative to the entity, is on it.
	Contains(p api.Vec2) bool
}

// seen returns the shapes of what an entity shows.
func (g *game) seen(e *scene.Entity) (shapes []shape) {
	for _, c := range e.Components {
		if v := g.visualOf(e, c); v != nil {
			if s, ok := v.(shape); ok {
				shapes = append(shapes, s)
			} else {
				shapes = append(shapes, v.area())
			}
		}
	}
	if b, ok := g.bodyOf(e); ok {
		shapes = append(shapes, b)
	}
	return shapes
}

// touched returns the shapes in which an entity takes what the pointer does.
// This is the place to add a kind of Area.
func (g *game) touched(e *scene.Entity) (shapes []shape) {
	for _, button := range scene.ComponentsOf[scene.Button](e) {
		if v := g.buttonVisual(e, button); v != nil {
			shapes = append(shapes, v.area())
		}
	}
	for _, area := range scene.ComponentsOf[scene.Area](e) {
		if area.Size == (api.Vec2{}) {
			shapes = append(shapes, g.seen(e)...)
		} else {
			shapes = append(shapes, around(area.Size))
		}
	}
	return shapes
}

// Areas returns what the components of an entity cover, in pixels relative to it.
func (g *game) Areas(e *scene.Entity) []scene.Rect {
	g.arrange()
	return g.areasOf(e)
}

// areasOf is Areas for arrange itself.
func (g *game) areasOf(e *scene.Entity) (areas []scene.Rect) {
	for _, c := range e.Components {
		if v := g.visualOf(e, c); v != nil {
			areas = append(areas, v.area())
		} else if area, ok := c.Data.(*scene.Area); ok && area.Size != (api.Vec2{}) {
			areas = append(areas, around(area.Size))
		}
	}
	return areas
}

// around returns the area of a size that is centred on the entity.
func around(size api.Vec2) scene.Rect {
	half := api.Vec2{X: size.X / 2, Y: size.Y / 2}
	return scene.Rect{Min: api.Vec2{X: -half.X, Y: -half.Y}, Max: half}
}

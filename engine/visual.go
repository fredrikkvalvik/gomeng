package engine

import (
	"cmp"
	"iter"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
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
	draw(target *ebiten.Image, place ebiten.GeoM, tint ebiten.ColorScale)
}

// visualOf returns how a component looks, or nil if there is nothing to see.
// This is the place to add a kind of component that can be seen.
func (g *game) visualOf(e *scene.Entity, c *scene.Component) visual {
	switch data := c.Data.(type) {
	case *scene.Sprite:
		if img := g.imageOf(data); img != nil {
			sheet := g.sheetOf(data)
			return spriteVisual{img, g.style(sheet.Filter), sheet.Origin, sheet.DrawOffset}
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
	}
	return nil
}

// spriteVisual is an image that has its origin at the entity.
type spriteVisual struct {
	image  *ebiten.Image
	style  draw.Style
	origin api.Origin
	offset api.Vec2 // of its sheet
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

func (v spriteVisual) draw(target *ebiten.Image, place ebiten.GeoM, tint ebiten.ColorScale) {
	draw.Image(target, v.image, from(v.area().Min, place), tint, v.style, draw.Whole(v.image)...)
}

// from returns place for something that begins at a corner instead of the origin.
func from(corner api.Vec2, place ebiten.GeoM) ebiten.GeoM {
	var moved ebiten.GeoM
	moved.Translate(corner.X, corner.Y)
	moved.Concat(place)
	return moved
}

// style is how an image with a filter is drawn. An empty one is that of the game.
func (g *game) style(filter api.Filter) draw.Style {
	switch {
	case g.config.SmallScreen:
		return draw.Pixels
	case cmp.Or(filter, g.config.Filter) == api.Smooth:
		return draw.Smooth
	}
	return draw.Crisp
}

// drawScene draws all entities. view turns places on the game's screen into
// places in target.
func (g *game) drawScene(target *ebiten.Image, view scene.Matrix) {
	g.arrange()
	lens := g.lens()
	for _, p := range g.order() {
		e := p.entity
		var place ebiten.GeoM
		var tint ebiten.ColorScale
		placed := false
		for _, c := range e.Components {
			v := g.visualOf(e, c)
			if v = ofRow(v, p); v == nil {
				continue
			}
			if !placed {
				place, tint, placed = geoM(view.Mul(lens.look(e))), tintOf(e), true
			}
			v.draw(target, place, tint)
		}
	}
}

// At returns the topmost entity that can be seen at a point on the game's
// screen. If there is none, it returns the topmost one with an Area there, or
// nil.
func (g *game) At(p api.Vec2) *scene.Entity {
	if e := g.topmost(p, g.seen); e != nil {
		return e
	}
	return g.topmost(p, g.touched)
}

// topmost returns the first entity from the top that has one of its shapes at a
// point on the game's screen, or nil.
func (g *game) topmost(p api.Vec2, shapes func(*scene.Entity) []shape) *scene.Entity {
	for e := range g.under(p, shapes) {
		return e
	}
	return nil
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

// under goes through the entities that have one of their shapes at a point on the
// game's screen, from the top.
func (g *game) under(p api.Vec2, shapes func(*scene.Entity) []shape) iter.Seq[*scene.Entity] {
	return func(yield func(*scene.Entity) bool) {
		g.arrange()
		lens := g.lens()
		done := map[*scene.Entity]bool{} // of those with more than one part
		for _, part := range slices.Backward(g.order()) {
			e := part.entity
			if done[e] {
				continue
			}
			var found []shape
			for _, s := range shapes(e) {
				if v, ok := s.(tilemapVisual); ok {
					v.strip = part.strip
					found = append(found, v)
				} else if part.first() {
					found = append(found, s)
				}
			}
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
			if !yield(e) {
				return
			}
		}
	}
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

func geoM(m scene.Matrix) ebiten.GeoM {
	var g ebiten.GeoM
	g.SetElement(0, 0, m.A)
	g.SetElement(0, 1, m.C)
	g.SetElement(0, 2, m.X)
	g.SetElement(1, 0, m.B)
	g.SetElement(1, 1, m.D)
	g.SetElement(1, 2, m.Y)
	return g
}

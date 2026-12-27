package engine

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// visual is how a component looks. Everything that has to do with seeing it
// uses this: drawing, clicking and outlines.
type visual interface {
	// area is what it covers, relative to the entity.
	area() scene.Rect
	// draw draws it with the entity's origin at that of place.
	draw(target *ebiten.Image, place ebiten.GeoM)
}

// visualOf returns how a component looks, or nil if there is nothing to see.
// This is the place to add a kind of component that can be seen.
func (g *game) visualOf(c *scene.Component) visual {
	switch data := c.Data.(type) {
	case *scene.Sprite:
		if img := g.images[data.Image]; img != nil {
			return spriteVisual{img}
		}
	}
	return nil
}

// spriteVisual is an image centred on the entity.
type spriteVisual struct{ image *ebiten.Image }

func (v spriteVisual) area() scene.Rect {
	size := v.image.Bounds().Size()
	half := api.Vec2{X: float64(size.X) / 2, Y: float64(size.Y) / 2}
	return scene.Rect{Min: api.Vec2{X: -half.X, Y: -half.Y}, Max: half}
}

func (v spriteVisual) draw(target *ebiten.Image, place ebiten.GeoM) {
	var op ebiten.DrawImageOptions
	corner := v.area().Min
	op.GeoM.Translate(corner.X, corner.Y)
	op.GeoM.Concat(place)
	target.DrawImage(v.image, &op)
}

// entities returns all entities in the order they are drawn: the last one is on
// top, and the global scene is below the current one.
func (g *game) entities() []*scene.Entity {
	var all []*scene.Entity
	for _, w := range g.worlds() {
		all = append(all, w.scene.Entities()...)
	}
	return all
}

// drawScene draws all entities. view turns places in the scene into places in
// target.
func (g *game) drawScene(target *ebiten.Image, view ebiten.GeoM) {
	for _, e := range g.entities() {
		var place ebiten.GeoM
		placed := false
		for _, c := range e.Components {
			v := g.visualOf(c)
			if v == nil {
				continue
			}
			if !placed {
				place, placed = geoM(e.World()), true
				place.Concat(view)
			}
			v.draw(target, place)
		}
	}
}

// At returns the topmost entity that can be seen at a point in the scene, or
// nil.
func (g *game) At(p api.Vec2) *scene.Entity {
	entities := g.entities()
	for i := len(entities) - 1; i >= 0; i-- {
		inverse, ok := entities[i].World().Inverse()
		if !ok {
			continue // it is flat, so it cannot be seen
		}
		local := inverse.Apply(p)
		for _, area := range g.Areas(entities[i]) {
			if area.Contains(local) {
				return entities[i]
			}
		}
	}
	return nil
}

// Areas returns what the components of an entity cover, relative to it.
func (g *game) Areas(e *scene.Entity) []scene.Rect {
	var areas []scene.Rect
	for _, c := range e.Components {
		if v := g.visualOf(c); v != nil {
			areas = append(areas, v.area())
		}
	}
	return areas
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

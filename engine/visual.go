package engine

import (
	"cmp"
	"image"
	"iter"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/api"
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
		if img := g.images[data.Image]; img != nil {
			return spriteVisual{frameOf(img, data), g.config.PixelArt}
		}
	case *scene.Tilemap:
		return tilemapVisual{data, g.images[data.Image], g.config.PixelArt}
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

// frameOf returns the part of a sheet that a sprite shows.
func frameOf(sheet *ebiten.Image, s *scene.Sprite) *ebiten.Image {
	w, h := int(s.FrameSize.X), int(s.FrameSize.Y)
	if w <= 0 || h <= 0 {
		return sheet
	}
	columns, frame := max(sheet.Bounds().Dx()/w, 1), s.First+s.Frame
	corner := image.Pt(frame%columns*w, frame/columns*h)
	return sheet.SubImage(image.Rectangle{Min: corner, Max: corner.Add(image.Pt(w, h))}).(*ebiten.Image)
}

// checkSprite loads the image of a sprite and says what is wrong with it.
func (g *game) checkSprite(s *scene.Sprite) error {
	if s.Image == "" {
		return nil // it has not been chosen yet
	}
	if err := g.images.load(s.Image); err != nil {
		return err
	}
	size := g.images[s.Image].Bounds().Size()
	return s.Check(size.X, size.Y)
}

// playSprites lets sprites that play go on. The two times are as in step.
func (g *game) playSprites(gameTime, realTime float64) {
	for _, w := range g.worlds() {
		for _, e := range w.scene.Entities() {
			for _, s := range scene.ComponentsOf[scene.Sprite](e) {
				if s.Frames <= 1 {
					continue
				}
				if e.IsRealtime() {
					s.Advance(realTime)
				} else {
					s.Advance(gameTime)
				}
			}
		}
	}
}

// spriteVisual is an image centred on the entity.
type spriteVisual struct {
	image    *ebiten.Image
	pixelArt bool
}

func (v spriteVisual) area() scene.Rect {
	size := v.image.Bounds().Size()
	return around(api.Vec2{X: float64(size.X), Y: float64(size.Y)})
}

func (v spriteVisual) draw(target *ebiten.Image, place ebiten.GeoM, tint ebiten.ColorScale) {
	var op ebiten.DrawImageOptions
	corner := v.area().Min
	op.GeoM.Translate(corner.X, corner.Y)
	op.GeoM.Concat(place)
	if v.pixelArt {
		snap(&op.GeoM)
	}
	op.ColorScale = tint
	target.DrawImage(v.image, &op)
}

// entities returns all entities that are not hidden, in the order they are
// drawn: the last one is on top. Layers count first, then the scenes, the global one below the current
// one, and then the place in the scene.
func (g *game) entities() []*scene.Entity {
	var all []*scene.Entity
	for _, w := range g.worlds() {
		for _, e := range w.scene.Entities() {
			if !e.IsHidden() {
				all = append(all, e)
			}
		}
	}
	layers, layered := make(map[*scene.Entity]int), false
	for _, e := range all {
		if layer := e.Layer(); layer != 0 {
			layers[e], layered = layer, true
		}
	}
	if layered {
		slices.SortStableFunc(all, func(a, b *scene.Entity) int { return cmp.Compare(layers[a], layers[b]) })
	}
	return all
}

// drawScene draws all entities. view turns places on the game's screen into
// places in target.
func (g *game) drawScene(target *ebiten.Image, view scene.Matrix) {
	g.arrange()
	lens := g.lens()
	for _, e := range g.entities() {
		var place ebiten.GeoM
		var tint ebiten.ColorScale
		placed := false
		for _, c := range e.Components {
			v := g.visualOf(e, c)
			if v == nil {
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

// under goes through the entities that have one of their shapes at a point on the
// game's screen, from the top.
func (g *game) under(p api.Vec2, shapes func(*scene.Entity) []shape) iter.Seq[*scene.Entity] {
	return func(yield func(*scene.Entity) bool) {
		g.arrange()
		lens := g.lens()
		for _, e := range slices.Backward(g.entities()) {
			found := shapes(e)
			if len(found) == 0 {
				continue
			}
			inverse, ok := lens.look(e).Inverse()
			if !ok {
				continue // it is flat
			}
			local := inverse.Apply(p)
			if slices.ContainsFunc(found, func(s shape) bool { return s.Contains(local) }) && !yield(e) {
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

// snap moves what is drawn to a whole pixel, so that its own pixels fall on
// those of the target.
func snap(g *ebiten.GeoM) {
	x, y := g.Element(0, 2), g.Element(1, 2)
	g.Translate(whole(x)-x, whole(y)-y)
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

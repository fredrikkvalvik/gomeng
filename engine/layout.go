package engine

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// arrange places what has a Stack or an Anchor to place it, by setting its
// position. Everything else then works as for any other entity. It also
// finds the themes, and if there is a 3D world. It only does something after
// g.arranged was set to false, which everything must do that changes how large an entity
// is, or if it is there.
func (g *game) arrange() {
	if g.arranged {
		return
	}
	g.arranged = true
	g.themes = nil
	if g.global != nil {
		for _, e := range g.global.scene.Entities() {
			g.themes = append(g.themes, scene.ComponentsOf[scene.Theme](e)...)
		}
	}
	clear(g.stacked)
	// Most games have nothing in 3D, and this keeps them from doing any work for it.
	g.in3D = len(g.pictures.in3D) > 0 || g.find((*scene.Entity).Is3D) != nil || slices.ContainsFunc(g.scenery.shown(), (*scene.Entity).Is3D)
	for _, w := range g.worlds() {
		g.arrangeWorld(w)
	}
	if g.scenery.game != nil {
		g.arrangeWorld(g.scenery.game.current)
	}
}

func (g *game) arrangeWorld(w *world) {
	entities := w.scene.Entities()
	a := arranger{game: g, children: map[*scene.Entity][]*scene.Entity{}, boxes: map[*scene.Entity]box{}}
	var stacks, anchored []*scene.Entity
	for _, e := range entities {
		if scene.Has[scene.Stack](e) {
			stacks = append(stacks, e)
		}
		if scene.Has[scene.Anchor](e) {
			anchored = append(anchored, e)
		}
	}
	if len(stacks) > 0 {
		for _, e := range entities {
			if e.Parent() != nil {
				a.children[e.Parent()] = append(a.children[e.Parent()], e)
			}
		}
	}
	for _, e := range stacks {
		a.box(e)
	}
	for _, e := range anchored {
		a.anchor(e, scene.ComponentsOf[scene.Anchor](e)[0])
	}
}

// arranger places the entities of one scene. It counts in pixels, as sizes do.
type arranger struct {
	game     *game
	children map[*scene.Entity][]*scene.Entity
	boxes    map[*scene.Entity]box // the ones that are known
}

// box is what an entity covers without its children, in pixels relative to it.
type box struct {
	scene.Rect
	some bool // it covers something
}

// box returns the box of an entity. If it has a Stack, it places the children.
func (a *arranger) box(e *scene.Entity) box {
	if b, known := a.boxes[e]; known {
		return b
	}
	if stacks := scene.ComponentsOf[scene.Stack](e); len(stacks) > 0 {
		size := a.stack(a.children[e], stacks[0])
		if a.game.stacked == nil {
			a.game.stacked = map[*scene.Entity]api.Vec2{}
		}
		a.game.stacked[e] = size
	}
	b := a.game.boxOf(e)
	a.boxes[e] = b
	return b
}

// boxOf returns the box of an entity. The children of its Stack must have been
// placed.
func (g *game) boxOf(e *scene.Entity) box {
	var b box
	if size, ok := g.stacked[e]; ok {
		b = box{around(size), true}
	}
	for _, area := range g.areasOf(e) {
		if !b.some {
			b = box{area, true}
			continue
		}
		b.Min = api.Vec2{X: min(b.Min.X, area.Min.X), Y: min(b.Min.Y, area.Min.Y)}
		b.Max = api.Vec2{X: max(b.Max.X, area.Max.X), Y: max(b.Max.Y, area.Max.Y)}
	}
	return b
}

// coversBeside returns what an entity covers without its children, counted as its
// position is.
func (g *game) coversBeside(e *scene.Entity) scene.Rect {
	g.arrange()
	at, unit := e.Transform.Position, g.unit(e)
	b := inParent(e, g.boxOf(e))
	return scene.Rect{
		Min: api.Vec2{X: at.X + b.Min.X/unit, Y: at.Y + b.Min.Y/unit},
		Max: api.Vec2{X: at.X + b.Max.X/unit, Y: at.Y + b.Max.Y/unit},
	}
}

// inParent returns the box around an entity as its parent sees it, but with the
// entity at the parent's origin. b is the entity's own box.
func inParent(e *scene.Entity, b box) box {
	turned := e.Transform
	turned.Position = api.Vec2{}
	return box{turned.Matrix().Around(b.Rect), b.some}
}

// stack places children and returns the size of all of them together. Those that are 3D
// have a place of their own.
func (a *arranger) stack(children []*scene.Entity, s *scene.Stack) api.Vec2 {
	row := s.Direction == api.DirectionRow
	// Along is the direction of the stack, and across the other one.
	turn := func(v api.Vec2) (along, across float64) {
		if row {
			return v.X, v.Y
		}
		return v.Y, v.X
	}
	type item struct {
		entity        *scene.Entity
		box           scene.Rect
		along, across float64
	}
	var items []item
	var length, width float64
	for _, child := range children {
		if child.Transform.Hidden || scene.Has[scene.Anchor](child) || child.Is3D() {
			continue
		}
		b := inParent(child, a.box(child))
		if !b.some {
			continue
		}
		along, across := turn(api.Vec2{X: b.Max.X - b.Min.X, Y: b.Max.Y - b.Min.Y})
		if len(items) > 0 {
			length += s.Gap
		}
		length, width = length+along, max(width, across)
		items = append(items, item{child, b.Rect, along, across})
	}
	length, width = length+2*s.Padding, width+2*s.Padding
	at := -length/2 + s.Padding
	from := api.Vec2{X: -width / 2, Y: -length / 2}
	if row {
		from = api.Vec2{X: -length / 2, Y: -width / 2}
	}
	for _, i := range items {
		across := -i.across / 2
		switch s.Align {
		case api.StackStart:
			across = -width/2 + s.Padding
		case api.StackEnd:
			across = width/2 - s.Padding - i.across
		case api.StackCenter: // as it is
		}
		corner := api.Vec2{X: across, Y: at}
		if row {
			corner = api.Vec2{X: at, Y: across}
		}
		a.put(i.entity, i.box, from, corner)
		at += i.along + s.Gap
	}
	if row {
		return api.Vec2{X: length, Y: width}
	}
	return api.Vec2{X: width, Y: length}
}

// anchor places an entity at a side of its parent or the screen.
func (a *arranger) anchor(e *scene.Entity, anchor *scene.Anchor) {
	var in scene.Rect // a point, if the parent covers nothing
	if e.Parent() != nil {
		in = a.box(e.Parent()).Rect
	} else {
		screen := a.game.screen()
		in.Max = api.Vec2{X: float64(screen.X), Y: float64(screen.Y)}
	}
	b := inParent(e, a.box(e)).Rect
	x, y := sideOf(anchor.Side)
	a.put(e, b, in.Min, api.Vec2{
		X: in.Min.X + x*(in.Max.X-in.Min.X-b.Max.X+b.Min.X) + anchor.Offset.X,
		Y: in.Min.Y + y*(in.Max.Y-in.Min.Y-b.Max.Y+b.Min.Y) + anchor.Offset.Y,
	})
}

// sideOf returns where a side is, from 0 at the left or the top to 1 at the right or the
// bottom.
func sideOf(side api.Side) (x, y float64) {
	i := max(slices.Index(side.Choices(), string(side)), 0)
	return float64(i%3) / 2, float64(i/3) / 2
}

// put moves an entity so that the corner of its box is at a place, a whole number
// of pixels from the corner of what it is in. That corner is itself between two
// pixels if the size is odd, because a parent's position is its middle.
func (a *arranger) put(e *scene.Entity, b scene.Rect, from, corner api.Vec2) {
	unit := a.game.unit(e)
	at := api.Vec2{
		X: (from.X + draw.Round(corner.X-from.X) - b.Min.X) / unit,
		Y: (from.Y + draw.Round(corner.Y-from.Y) - b.Min.Y) / unit,
	}
	if e.Parent() != nil {
		if grid, ok := e.Parent().Grid().Inverse(); ok {
			at = grid.Apply(at)
		}
	}
	e.Transform.Position = at
}

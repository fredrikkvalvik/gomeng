package engine

import (
	"cmp"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// drawn is what is drawn of an entity at one place in the order. A map between things
// that are sorted by depth has a part for each of its strips, all others have one.
type drawn struct {
	entity *scene.Entity
	strip  int // of its map, or allStrips
}

const allStrips = -1

// first says if this is the only part of an entity, or the first of them.
func (p drawn) first() bool { return p.strip <= 0 }

// order returns the parts of all entities that are not hidden, in the order they are
// drawn: the last one is on top. Layers count first, then the scenes, the global one
// below the current one, and then the place in the scene. What moves with an entity
// that has a DepthSort comes right after that, sorted by its depth in a lens.
func (g *game) order(lens lens) []drawn {
	var all []*scene.Entity
	var sorting bool
	for _, w := range g.worlds() {
		for _, e := range w.scene.Entities() {
			if !e.IsHidden() {
				all = append(all, e)
				sorting = sorting || scene.Has[scene.DepthSort](e)
			}
		}
	}
	parts := make([]drawn, 0, len(all))
	if sorting {
		parts = g.sorted(lens, all, parts)
	} else {
		for _, e := range all {
			parts = append(parts, drawn{e, allStrips})
		}
	}
	layers := map[*scene.Entity]int{}
	for _, e := range all {
		if layer := e.Layer(); layer != 0 {
			layers[e] = layer
		}
	}
	if len(layers) > 0 {
		slices.SortStableFunc(parts, func(a, b drawn) int { return cmp.Compare(layers[a.entity], layers[b.entity]) })
	}
	return parts
}

// entities is order for those that do not care about the parts.
func (g *game) entities() []*scene.Entity {
	var all []*scene.Entity
	for _, p := range g.order(g.lens()) {
		if p.first() {
			all = append(all, p.entity)
		}
	}
	return all
}

// sorted adds the parts of entities, in their order except for what a DepthSort
// changes.
func (g *game) sorted(lens lens, all []*scene.Entity, parts []drawn) []drawn {
	below := map[*scene.Entity]bool{} // a DepthSort
	for _, e := range all {
		for up := e.Parent(); up != nil && !below[e]; up = up.Parent() {
			below[e] = scene.Has[scene.DepthSort](up)
		}
	}
	s := depthSorter{lens: lens, children: map[*scene.Entity][]*scene.Entity{}}
	for _, e := range all {
		if below[e] {
			s.children[e.Parent()] = append(s.children[e.Parent()], e)
		}
	}
	for _, e := range all {
		switch {
		case below[e]: // it comes with the one it moves with
		case scene.Has[scene.DepthSort](e):
			parts = s.family(e, parts)
		default:
			parts = append(parts, drawn{e, allStrips})
		}
	}
	return parts
}

type depthSorter struct {
	lens     lens
	children map[*scene.Entity][]*scene.Entity // only of what is below a DepthSort, or has one
}

// clump is what stays together, at one depth.
type clump struct {
	depth float64
	parts []drawn
}

// family adds an entity and what moves with it.
func (s depthSorter) family(e *scene.Entity, parts []drawn) []drawn {
	parts = append(parts, drawn{e, allStrips})
	if !scene.Has[scene.DepthSort](e) {
		for _, child := range s.children[e] {
			parts = s.family(child, parts)
		}
		return parts
	}
	clumps := s.clumps(e, nil)
	slices.SortStableFunc(clumps, func(a, b clump) int { return cmp.Compare(a.depth, b.depth) })
	for _, c := range clumps {
		parts = append(parts, c.parts...)
	}
	return parts
}

// clumps adds what moves with an entity. A map is spread over many depths, so what
// moves with it is not held together by it. Neither is what is below another
// DepthSort: that is sorted along with the rest.
func (s depthSorter) clumps(e *scene.Entity, found []clump) []clump {
	for _, child := range s.children[e] {
		look := s.lens.look(child)
		if maps := scene.ComponentsOf[scene.Tilemap](child); len(maps) > 0 {
			strips := stripsOf(maps[0], child.Grid())
			for _, strip := range strips.all() { // the first also has the other components
				found = append(found, clump{depthAt(look, strips.middle(strip)), []drawn{{child, strip}}})
			}
			found = s.clumps(child, found)
			continue
		}
		if scene.Has[scene.DepthSort](child) {
			found = append(found, clump{depthAt(look, api.Vec2{}), []drawn{{child, allStrips}}})
			found = s.clumps(child, found)
			continue
		}
		found = append(found, clump{depthAt(look, api.Vec2{}), s.family(child, nil)})
	}
	return found
}

// depthAt returns how far down the screen a place of an entity is. It is not exact,
// because things next to each other would else change places by rounding.
func depthAt(look scene.Matrix, p api.Vec2) float64 { return math.Round(look.Apply(p).Y*1024) / 1024 }

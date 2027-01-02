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
//
// It can also be a picture. That is no part of the entity that it is under, which is nil for
// the scene.
type drawn struct {
	entity  *scene.Entity
	strip   int // of its map, or allStrips
	picture *systemPicture
	layer   int // set by order
}

const allStrips = -1

// allOf returns the only part of an entity.
func allOf(e *scene.Entity) drawn { return drawn{entity: e, strip: allStrips} }

// first says if this is the only part of an entity, or the first of them.
func (p drawn) first() bool { return p.strip <= 0 }

// order returns the parts of all entities that are not hidden, in the order they are
// drawn: the last one is on top. Layers count first, then the scenes, the global one
// below the current one, then the scenery, and then the place in the scene. What moves with an entity
// that has a DepthSort comes right after that, sorted by its depth in a lens.
//
// Pictures are only in it if they are given. They come after the entities of their layer, or
// between them below a DepthSort.
func (g *game) order(lens lens, pictures ...drawn) []drawn {
	var all []*scene.Entity
	var sorting bool
	add := func(entities []*scene.Entity) {
		for _, e := range entities {
			if !e.IsHidden() {
				all = append(all, e)
				sorting = sorting || scene.Has[scene.DepthSort](e)
			}
		}
	}
	for _, w := range g.worlds() {
		add(w.scene.Entities())
	}
	add(g.scenery.shown())
	parts := make([]drawn, 0, len(all)+len(pictures))
	if sorting {
		parts = g.sorted(lens, all, pictures, parts)
	} else {
		for _, e := range all {
			parts = append(parts, allOf(e))
		}
		parts = append(parts, pictures...)
	}
	for i := range parts {
		p := &parts[i]
		p.layer = p.entity.Layer()
		if p.picture != nil {
			p.layer += p.picture.Layer
		}
	}
	slices.SortStableFunc(parts, func(a, b drawn) int { return cmp.Compare(a.layer, b.layer) })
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

// sorted adds the parts of entities and then pictures, in their order except for what a
// DepthSort changes.
func (g *game) sorted(lens lens, all []*scene.Entity, pictures, parts []drawn) []drawn {
	below := map[*scene.Entity]bool{} // a DepthSort
	for _, e := range all {
		for up := e.Parent(); up != nil && !below[e]; up = up.Parent() {
			below[e] = scene.Has[scene.DepthSort](up)
		}
	}
	s := depthSorter{lens: lens, children: map[*scene.Entity][]*scene.Entity{}, pictures: map[*scene.Entity][]drawn{}}
	for _, e := range all {
		if below[e] {
			s.children[e.Parent()] = append(s.children[e.Parent()], e)
		}
	}
	var last []drawn
	for _, p := range pictures {
		if below[p.entity] || p.entity != nil && scene.Has[scene.DepthSort](p.entity) {
			s.pictures[p.entity] = append(s.pictures[p.entity], p)
		} else {
			last = append(last, p)
		}
	}
	for _, e := range all {
		switch {
		case below[e]: // it comes with the one it moves with
		case scene.Has[scene.DepthSort](e):
			parts = s.family(e, parts)
		default:
			parts = append(parts, allOf(e))
		}
	}
	return append(parts, last...)
}

type depthSorter struct {
	lens lens
	// These are only of what is below a DepthSort, or has one.
	children map[*scene.Entity][]*scene.Entity
	pictures map[*scene.Entity][]drawn
}

// clump is what stays together, at one depth.
type clump struct {
	depth float64
	parts []drawn
}

// family adds an entity and what moves with it.
func (s depthSorter) family(e *scene.Entity, parts []drawn) []drawn {
	parts = append(parts, allOf(e))
	if !scene.Has[scene.DepthSort](e) {
		for _, child := range s.children[e] {
			parts = s.family(child, parts)
		}
		return append(parts, s.pictures[e]...)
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
				found = append(found, clump{depthAt(look, strips.middle(strip)), []drawn{{entity: child, strip: strip}}})
			}
			found = s.clumps(child, found)
			continue
		}
		if scene.Has[scene.DepthSort](child) {
			found = append(found, clump{depthAt(look, api.Vec2{}), []drawn{allOf(child)}})
			found = s.clumps(child, found)
			continue
		}
		found = append(found, clump{depthAt(look, api.Vec2{}), s.family(child, nil)})
	}
	if pictures := s.pictures[e]; len(pictures) > 0 {
		place := s.lens.of(e).Mul(e.Inside())
		for i, p := range pictures {
			found = append(found, clump{depthAt(place, p.picture.Position), pictures[i : i+1]})
		}
	}
	return found
}

// depthAt returns how far down the screen a place of an entity is. It is not exact,
// because things next to each other would else change places by rounding.
func depthAt(look scene.Matrix, p api.Vec2) float64 { return math.Round(look.Apply(p).Y*1024) / 1024 }

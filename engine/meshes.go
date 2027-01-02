package engine

import (
	"maps"
	"weak"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/space"
)

// meshes has what the meshes of scripts look like. It does not keep the meshes themselves, so
// that one that is replaced goes away.
type meshes map[weak.Pointer[api.Mesh]]space.Thing

// texture is an image as a mesh has it.
type texture struct {
	from    *graphics.Image // another one once the file has changed
	smooth  bool
	made    *graphics.Texture // nil if it could not be loaded
	through bool              // what is behind it can be seen
}

// meshSolids returns what a MeshShape looks like, relative to its entity.
func (g *game) meshSolids(s *scene.MeshShape) []space.Thing {
	mesh := s.Drawn()
	if mesh == nil || len(mesh.Triangles) == 0 {
		return nil
	}
	thing := g.meshes.thing(mesh)
	solid := *thing.Solid // who gets it places it
	solid.Both = s.BothSides
	if image := g.images[s.Image]; image != nil {
		t := g.textureOf(s.Image, image)
		solid.Texture, thing.Through = t.made, thing.Through || t.through
	}
	thing.Solid = &solid
	return []space.Thing{thing}
}

// textureOf returns an image as a texture, which it makes once.
func (g *game) textureOf(ref api.ImageRef, image *graphics.Image) texture {
	smooth := g.style(api.NoFilter) == draw.Smooth
	t, ok := g.textures[ref]
	if ok && t.from == image && t.smooth == smooth {
		return t
	}
	t.from, t.smooth = image, smooth
	// The image may have its pixels only on the graphics card.
	if pixels, err := readImage(g.source, ref); err != nil {
		g.logger().Warn("image on a mesh not loaded", "error", err)
	} else {
		look, ok := pixels.(interface{ Opaque() bool })
		t.made, t.through = graphics.NewTexture(pixels, smooth, true), !ok || !look.Opaque()
	}
	g.textures[ref] = t
	return t
}

// thing returns what a mesh looks like without an image.
func (ms meshes) thing(mesh *api.Mesh) space.Thing {
	key := weak.Make(mesh)
	if made, ok := ms[key]; ok {
		return made
	}
	maps.DeleteFunc(ms, func(old weak.Pointer[api.Mesh], _ space.Thing) bool { return old.Value() == nil })
	shown := &graphics.Mesh{Points: make([]graphics.Point, len(mesh.Points)), Corners: make([]uint32, len(mesh.Triangles))}
	through := false
	for i, p := range mesh.Points {
		a := float32(p.Color.A) // the others are multiplied with it in a Tint
		through = through || a < 1
		shown.Points[i] = graphics.Point{At: p.At, Normal: p.Normal, From: p.From, Tint: graphics.Tint{
			R: float32(p.Color.R) * a, G: float32(p.Color.G) * a, B: float32(p.Color.B) * a, A: a,
		}}
	}
	for i, c := range mesh.Triangles {
		shown.Corners[i] = uint32(c)
	}
	ms[key] = space.Thing{Around: shown.Box(), Through: through, Solid: &graphics.Solid{
		Mesh: shown, Place: scene.Unmoved(), Tint: graphics.White, Lit: true,
	}}
	return ms[key]
}

// shownMeshes returns the meshes of a scene, for a State. One that several entities have is
// there once.
func shownMeshes(s *scene.Scene) (all []scene.MeshState) {
	known := map[*api.Mesh]int{}
	for _, e := range s.Entities() {
		for i, c := range e.Components {
			shape, ok := c.Data.(*scene.MeshShape)
			if !ok || shape.Drawn() == nil {
				continue
			}
			at, ok := known[shape.Drawn()]
			if !ok {
				at = len(all)
				known[shape.Drawn()] = at
				all = append(all, scene.MeshState{Mesh: *shape.Drawn()})
			}
			all[at].On = append(all[at].On, scene.MeshPlace{Entity: e.ID(), Component: i})
		}
	}
	return all
}

// showMeshes puts the meshes of a State back.
func showMeshes(s *scene.Scene, all []scene.MeshState) {
	for _, m := range all {
		var shown scene.MeshShape
		shown.Show(&m.Mesh)
		for _, on := range m.On {
			e := s.Entity(on.Entity)
			if e == nil || on.Component < 0 || on.Component >= len(e.Components) {
				continue
			}
			if shape, ok := e.Components[on.Component].Data.(*scene.MeshShape); ok {
				shown.Image, shown.BothSides = shape.Image, shape.BothSides
				*shape = shown
			}
		}
	}
}

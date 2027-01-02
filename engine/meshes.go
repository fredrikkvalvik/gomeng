package engine

import (
	"maps"
	"weak"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/space"
)

// meshes has what the meshes of scripts look like. It does not keep the meshes themselves, so
// that one that is replaced goes away.
type meshes map[weak.Pointer[api.Mesh]]space.Thing

// solids returns what a mesh looks like, relative to its entity. There is none for nil.
func (ms meshes) solids(mesh *api.Mesh) []space.Thing {
	if mesh == nil {
		return nil
	}
	key := weak.Make(mesh)
	made, ok := ms[key]
	if !ok {
		maps.DeleteFunc(ms, func(old weak.Pointer[api.Mesh], _ space.Thing) bool { return old.Value() == nil })
		made = thingOf(mesh)
		ms[key] = made
	}
	if len(made.Solid.Mesh.Corners) == 0 {
		return nil
	}
	solid := *made.Solid // who gets it places it
	made.Solid = &solid
	return []space.Thing{made}
}

// thingOf makes of a mesh what can be drawn.
func thingOf(mesh *api.Mesh) space.Thing {
	points, corners := mesh.Parts()
	shown := &graphics.Mesh{Points: make([]graphics.Point, len(points)), Corners: corners}
	through := false
	for i, p := range points {
		a := float32(p.Color.A) // the others are multiplied with it in a Tint
		tint := graphics.Tint{R: float32(p.Color.R) * a, G: float32(p.Color.G) * a, B: float32(p.Color.B) * a, A: a}
		through = through || tint.A < 1
		shown.Points[i] = graphics.Point{At: p.At, Normal: p.Normal, Tint: tint}
	}
	return space.Thing{Around: shown.Box(), Through: through, Solid: &graphics.Solid{
		Mesh: shown, Place: scene.Unmoved(), Tint: graphics.White, Lit: true,
	}}
}

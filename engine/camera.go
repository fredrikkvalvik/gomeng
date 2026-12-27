package engine

import (
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// lens turns places in the scene into places on the game's screen.
type lens struct{ camera scene.Matrix }

// lens looks through the first camera of the current scene, or else of the
// global one. Without a camera, the scene's origin is the corner of the screen.
func (g *game) lens() lens {
	e := g.find(scene.Has[scene.Camera])
	if e == nil {
		return lens{scene.NewTransform().Matrix()}
	}
	zoom := scene.ComponentsOf[scene.Camera](e)[0].Zoom
	at, screen := e.World(), g.screen()
	return lens{scene.Matrix{
		A: zoom, X: float64(screen.X)/2 - at.X*zoom,
		D: zoom, Y: float64(screen.Y)/2 - at.Y*zoom,
	}}
}

// of returns the matrix for one entity: fixed ones stay where they are.
func (l lens) of(e *scene.Entity) scene.Matrix {
	if e.IsFixed() {
		return scene.NewTransform().Matrix()
	}
	return l.camera
}

// View returns the matrix that turns places in the scene into places on the
// game's screen, for an entity.
func (g *game) View(e *scene.Entity) scene.Matrix { return g.lens().of(e) }

package engine

import (
	"image"
	"image/color"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func (w *editedGame) Draw(screen *graphics.Target) {
	w.overlays.wanted, w.overlays.fresh = w.editor.Overlays(), false
	if w.shown {
		w.game.Draw(screen)
	}
	w.sendPicture()
	w.previews.draw(w.game)
	w.drawThumbnail()
}

// sendPicture gives the editor a picture of the scene, if it wants one now.
func (w *editedGame) sendPicture() {
	wanted, ok := w.editor.WantsPicture()
	if !ok {
		return
	}
	w.picture.black = true
	w.editor.SendPicture(w.picture.take(w.game, wanted))
}

// picture is what a part of a game's screen looks like, for the editor.
type picture struct {
	black  bool // behind everything; or else it is transparent
	target *graphics.Target
	canvas *graphics.Target // the part in the game's own pixels, for a SmallScreen
}

// take draws the picture that the editor wants of a game.
func (p *picture) take(g *game, wanted editorlink.Wanted) editorlink.Picture {
	screen := g.screen()
	look := scene.WholeScreen(screen, wanted.Size, g.settings.WholeSteps)
	if wanted.Look != nil {
		look = *wanted.Look
	}
	corner, l := look.Corner(wanted.Size), g.lensOf(wanted.Eye)
	g.views.forget()
	p.draw(g, wanted.Size, corner, look.Scale, l)
	return editorlink.Picture{
		Size: wanted.Size, Screen: screen, Corner: corner, Scale: look.Scale, Whole: g.settings.WholeSteps,
		Scene: l.camera, World: g.worldTo(l), Unit: l.unit, Read: p.target.Read,
	}
}

// draw draws a picture of a size. corner is the place on the game's screen in its corner,
// and scale says how many pixels it has for each of the screen's.
func (p *picture) draw(g *game, size image.Point, corner api.Vec2, scale float64, lens lens) {
	p.target = p.empty(p.target, size)
	if !g.overlays.wanted.HidePictures {
		p.drawScene(g, size, corner, scale, lens)
	}
	g.drawOverlays(p.target, scene.Matrix{A: scale, D: scale, X: -corner.X * scale, Y: -corner.Y * scale}, lens, true)
}

// drawScene draws a picture without the overlays.
func (p *picture) drawScene(g *game, size image.Point, corner api.Vec2, scale float64, lens lens) {
	if !g.settings.SmallScreen || lens.eye != nil || scale < 1 { // or else the canvas would be larger than the picture
		g.drawScene(p.target, scene.Matrix{A: scale, D: scale, X: -corner.X * scale, Y: -corner.Y * scale}, lens)
		return
	}
	first := api.Vec2{X: math.Floor(corner.X), Y: math.Floor(corner.Y)}
	side := func(first, corner float64, side int) int {
		return int(math.Ceil(corner+float64(side)/scale-1e-6) - first)
	}
	p.canvas = p.empty(p.canvas, image.Pt(side(first.X, corner.X, size.X), side(first.Y, corner.Y, size.Y)))
	g.drawScene(p.canvas, scene.Matrix{A: 1, D: 1, X: -first.X, Y: -first.Y}, lens)
	shown := p.canvas.Image()
	enlarge := scene.Matrix{A: scale, D: scale, X: (first.X - corner.X) * scale, Y: (first.Y - corner.Y) * scale}
	draw.Image(p.target, shown, enlarge, graphics.White, draw.Crisp, draw.Whole(shown)...)
}

// empty returns a target of a size with nothing on it, the old one if that fits.
func (p *picture) empty(old *graphics.Target, size image.Point) *graphics.Target {
	target := sized(old, size)
	if p.black {
		target.Fill(color.Black)
	}
	return target
}

// fit returns the largest size with the shape of screen that fits in space. If
// whole is set, that is a whole number of times the screen, unless not even one
// fits.
func fit(screen, space image.Point, whole bool) image.Point {
	scale := scene.WholeScreen(screen, space, whole).Scale
	side := func(length int) int { return max(1, int(math.Round(float64(length)*scale))) }
	return image.Pt(side(screen.X), side(screen.Y))
}

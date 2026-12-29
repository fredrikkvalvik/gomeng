package engine

import (
	"image"
	"image/color"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
)

func (w *editedGame) Draw(screen *graphics.Target) {
	if w.shown {
		w.game.Draw(screen)
	}
	w.sendPicture()
	w.previewer.draw(w.game)
}

// sendPicture gives the editor a picture of the scene, if it wants one now.
func (w *editedGame) sendPicture() {
	space, pan, eye, wanted := w.editor.WantsPicture()
	if !wanted {
		return
	}
	screen := w.screen()
	size := fit(screen, space, w.config.WholeSteps)
	w.picture = sized(w.picture, size)
	w.picture.Fill(color.Black)
	w.render(w.picture, image.Rectangle{Max: size}, pan, w.lensOf(eye))
	l := w.lensOf(eye)
	w.editor.SendPicture(editorlink.Picture{
		Size: size, Screen: screen, Pan: pan, Whole: w.config.WholeSteps, Scene: l.camera, World: w.worldTo(l), Unit: l.unit, Read: w.picture.Read,
	})
}

// fit returns the largest size with the shape of screen that fits in space. If
// whole is set, that is a whole number of times the screen, unless not even one
// fits.
func fit(screen, space image.Point, whole bool) image.Point {
	scale := min(float64(space.X)/float64(screen.X), float64(space.Y)/float64(screen.Y))
	if whole && scale > 1 {
		scale = math.Floor(scale)
	}
	side := func(length int) int { return max(1, int(math.Round(float64(length)*scale))) }
	return image.Pt(side(screen.X), side(screen.Y))
}

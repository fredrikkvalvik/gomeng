package engine

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
)

func (w *editedGame) Draw(screen *ebiten.Image) {
	if w.shown {
		w.game.Draw(screen)
	}
	w.sendPicture()
}

// sendPicture gives the editor a picture of the scene, if it wants one now.
func (w *editedGame) sendPicture() {
	space, pan, wanted := w.editor.WantsPicture()
	if !wanted {
		return
	}
	screen := w.screen()
	size := fit(screen, space, w.config.PixelArt)
	if w.picture == nil || w.picture.Bounds().Size() != size {
		if w.picture != nil {
			w.picture.Deallocate()
		}
		w.picture = ebiten.NewImageWithOptions(image.Rectangle{Max: size}, &ebiten.NewImageOptions{Unmanaged: true})
	}
	w.picture.Fill(color.Black)
	w.render(w.picture, image.Rectangle{Max: size}, pan)
	w.editor.SendPicture(editorlink.Picture{Size: size, Screen: screen, Pan: pan, Whole: w.config.PixelArt, Read: w.picture.ReadPixels})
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

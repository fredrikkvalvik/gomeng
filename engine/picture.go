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
	space, wanted := w.editor.WantsPicture()
	if !wanted {
		return
	}
	screen := image.Pt(w.config.Width, w.config.Height)
	size := fit(screen, space)
	if w.picture == nil || w.picture.Bounds().Size() != size {
		if w.picture != nil {
			w.picture.Deallocate()
		}
		w.picture = ebiten.NewImageWithOptions(image.Rectangle{Max: size}, &ebiten.NewImageOptions{Unmanaged: true})
	}
	w.picture.Fill(color.Black)
	var view ebiten.GeoM
	view.Scale(float64(size.X)/float64(screen.X), float64(size.Y)/float64(screen.Y))
	w.drawScene(w.picture, view)
	w.editor.SendPicture(editorlink.Picture{Size: size, Scene: screen, Read: w.picture.ReadPixels})
}

// fit returns the largest size with the shape of screen that fits in space.
func fit(screen, space image.Point) image.Point {
	scale := min(float64(space.X)/float64(screen.X), float64(space.Y)/float64(screen.Y))
	side := func(length int) int { return max(1, int(math.Round(float64(length)*scale))) }
	return image.Pt(side(screen.X), side(screen.Y))
}

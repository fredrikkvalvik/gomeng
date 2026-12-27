package ui

import (
	"image"
	"image/draw"
	_ "image/png" // the only image format games use
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// pictureFile is an image of the game, as the editor draws it.
type pictureFile struct {
	bitmap  *fluidui.Bitmap
	size    image.Point // in the pixels of the file
	path    string
	changed time.Time // of the file
}

// load reads the file if it is another one than last time, or has changed.
func (p *pictureFile) load(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if p.bitmap != nil && path == p.path && info.ModTime().Equal(p.changed) {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	picture, _, err := image.Decode(file)
	if err != nil {
		return err
	}
	bitmap, err := fluidui.NewBitmap(enlarged(picture))
	if err != nil {
		return err
	}
	p.bitmap, p.size, p.path, p.changed = bitmap, picture.Bounds().Size(), path, info.ModTime()
	return nil
}

// enlarged makes small pictures larger with hard edges, because FluidUI would
// blur them.
func enlarged(picture image.Image) image.Image {
	const wanted = 1024
	size := picture.Bounds().Size()
	times := wanted / max(size.X, size.Y, 1)
	if times <= 1 {
		return picture
	}
	source := image.NewNRGBA(image.Rectangle{Max: size})
	draw.Draw(source, source.Bounds(), picture, picture.Bounds().Min, draw.Src)
	large := image.NewNRGBA(image.Rectangle{Max: size.Mul(times)})
	for y := range large.Rect.Max.Y {
		for x := range large.Rect.Max.X {
			copy(large.Pix[large.PixOffset(x, y):], source.Pix[source.PixOffset(x/times, y/times):][:4])
		}
	}
	return large
}

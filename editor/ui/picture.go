package ui

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/png" // the only image format games use
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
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
func enlarged(picture image.Image) image.Image { return enlargedTo(picture, 1024) }

// enlargedTo makes a picture so many whole times larger that no side is longer than most.
func enlargedTo(picture image.Image, most int) image.Image {
	size := picture.Bounds().Size()
	times := most / max(size.X, size.Y, 1)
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

// sheetPicture is the image of a sheet, as it is on a surface.
type sheetPicture struct {
	pictureFile
	where fluidui.Rect // relative to the surface
	scale float64      // from the pixels of the file; 0 without a picture
}

func (s *sheetPicture) loadImage(m *model, name string) error {
	if name == "" {
		return errors.New("the sheet has no image yet: write its path next to Image, such as assets/hero.png")
	}
	err := s.load(filepath.Join(m.dir.Get(), name))
	var inPath *fs.PathError
	if errors.As(err, &inPath) {
		err = inPath.Err // without the whole path, which leaves no room for the reason
	}
	if err != nil {
		return fmt.Errorf("%s cannot be shown: %w", name, err)
	}
	return nil
}

// draw draws all of it, or says that it could not.
func (s *sheetPicture) draw(r *fluidui.Renderer, at fluidui.Rect) bool {
	if err := r.DrawBitmap(at, s.bitmap, fluidui.ImageFill, 0); err != nil {
		s.bitmap = nil // so that it is loaded again
		return false
	}
	return true
}

// scaleFor returns the largest scale at which something fits, in whole pixels of the
// screen for each of its own if it is not larger than the space.
func scaleFor(width, height, spaceX, spaceY, device float64) float64 {
	fits := max(min(spaceX/width, spaceY/height), 0)
	if whole := math.Floor(fits * device); whole >= 1 {
		return whole / device
	}
	return fits
}

func onPixel(v, device float64) float64 { return math.Round(v*device) / device }

// frameIn returns where a frame is in a picture that is drawn at a place.
func (s *sheetPicture) frameIn(at fluidui.Rect, sheet *api.Sheet, frame int) (fluidui.Rect, bool) {
	part, ok := sheet.Cut(frame, s.size)
	return fluidui.Rect{
		X: at.X + float64(part.Min.X)*s.scale, Y: at.Y + float64(part.Min.Y)*s.scale,
		W: float64(part.Dx()) * s.scale, H: float64(part.Dy()) * s.scale,
	}, ok
}

// frameAt returns the frame at a point on the surface.
func (s *sheetPicture) frameAt(sheet *api.Sheet, x, y float64) (int, bool) {
	if s.scale == 0 {
		return 0, false
	}
	columns, rows := sheet.Grid(s.size)
	for frame := range columns * rows {
		if box, _ := s.frameIn(s.where, sheet, frame); box.Contains(x, y) {
			return frame, true
		}
	}
	return 0, false
}

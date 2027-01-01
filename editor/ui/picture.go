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
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// pictureFile is an image of the game, as the editor draws it.
type pictureFile struct {
	picture image.Image
	bitmap  *fluidui.Bitmap // all of it
	near    nearPart
	size    image.Point // in the pixels of the file
	path    paths.OnDisk
	written time.Time // when the file was, as load was told
	problem error     // why there is no bitmap, or nil
}

// nearPart is what is seen of a picture that is drawn so large that all of it would be too
// much to enlarge.
type nearPart struct {
	bitmap *fluidui.Bitmap
	part   image.Rectangle // of the picture
	times  int             // how much larger it is
}

// load reads the file if it is another one than last time, or has been written since. It is
// called whenever the picture is painted, so it is told when the file was written and does not
// look.
func (p *pictureFile) load(path paths.OnDisk, written time.Time) error {
	if (p.bitmap != nil || p.problem != nil) && path == p.path && written.Equal(p.written) {
		return p.problem
	}
	*p = pictureFile{path: path, written: written}
	p.problem = p.read()
	return p.problem
}

func (p *pictureFile) read() error {
	file, err := os.Open(string(p.path))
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
	p.picture, p.bitmap, p.size = picture, bitmap, picture.Bounds().Size()
	return nil
}

// enlarged makes small pictures larger with hard edges, because FluidUI would
// blur them.
func enlarged(picture image.Image) image.Image { return enlargedTo(picture, 1024) }

// enlargedTo makes a picture so many whole times larger that no side is longer than most.
func enlargedTo(picture image.Image, most int) image.Image {
	size := picture.Bounds().Size()
	if times := most / max(size.X, size.Y, 1); times > 1 {
		return enlargedPart(picture, picture.Bounds(), times)
	}
	return picture
}

// enlargedPart makes a part of a picture so many times larger, with hard edges.
func enlargedPart(picture image.Image, part image.Rectangle, times int) *image.NRGBA {
	source := image.NewNRGBA(image.Rectangle{Max: part.Size()})
	draw.Draw(source, source.Rect, picture, part.Min, draw.Src)
	large := image.NewNRGBA(image.Rectangle{Max: part.Size().Mul(times)})
	for y := range source.Rect.Max.Y {
		first := large.Pix[large.PixOffset(0, y*times):][:large.Stride]
		for x := range large.Rect.Max.X {
			copy(first[4*x:], source.Pix[source.PixOffset(x/times, y):][:4])
		}
		for again := 1; again < times; again++ {
			copy(large.Pix[large.PixOffset(0, y*times+again):], first)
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

func (s *sheetPicture) loadImage(m *workbench, image api.ImageRef) error {
	if !image.IsSet() {
		return errors.New("the sheet has no image yet: choose one next to Image")
	}
	file := filekind.FileOf(image)
	err := s.load(file.OnDisk(m.dir.Get()), m.writtenAt(file))
	if inPath, ok := errors.AsType[*fs.PathError](err); ok {
		err = inPath.Err // without the whole path, which leaves no room for the reason
	}
	if err != nil {
		return fmt.Errorf("%s cannot be shown: %w", image, err)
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

// drawPart draws a part of it, such as a frame, in the middle of a box and as large as fits.
func (s *sheetPicture) drawPart(r *fluidui.Renderer, box fluidui.Rect, part image.Rectangle) {
	w, h := float64(part.Dx()), float64(part.Dy())
	scale := scaleFor(w, h, box.W, box.H, r.Scale())
	frame := fluidui.Rect{X: onPixel(box.X+(box.W-w*scale)/2, r.Scale()), Y: onPixel(box.Y+(box.H-h*scale)/2, r.Scale()), W: w * scale, H: h * scale}
	all := fluidui.Rect{
		X: frame.X - float64(part.Min.X)*scale, Y: frame.Y - float64(part.Min.Y)*scale,
		W: float64(s.size.X) * scale, H: float64(s.size.Y) * scale,
	}
	if r.DrawBitmapClipped(all, frame, s.bitmap, fluidui.ImageFill, 0) != nil {
		s.bitmap = nil // so that it is loaded again
	}
}

// drawIn draws what is seen of it on a surface, with hard edges at every scale. at is where
// all of it would be.
func (s *sheetPicture) drawIn(r *fluidui.Renderer, surface, at fluidui.Rect) (drawn bool) {
	times := int(math.Ceil(s.scale * r.Scale()))
	if width, _ := s.bitmap.Size(); times*s.size.X <= width || times <= 1 {
		r.Clip(surface, 0, func() { drawn = s.draw(r, at) })
		return drawn
	}
	first := func(at, surface float64) int { return int(math.Floor((surface - at) / s.scale)) }
	last := func(at, surface float64) int { return int(math.Ceil((surface - at) / s.scale)) }
	part := image.Rect(first(at.X, surface.X), first(at.Y, surface.Y), last(at.X, surface.X+surface.W), last(at.Y, surface.Y+surface.H)).
		Intersect(image.Rectangle{Max: s.size})
	if part.Empty() {
		return true
	}
	if s.near.bitmap == nil || s.near.part != part || s.near.times != times {
		bitmap, err := fluidui.NewBitmap(enlargedPart(s.picture, part.Add(s.picture.Bounds().Min), times))
		if err != nil {
			return false
		}
		s.near = nearPart{bitmap, part, times}
	}
	box := fluidui.Rect{
		X: at.X + float64(part.Min.X)*s.scale, Y: at.Y + float64(part.Min.Y)*s.scale,
		W: float64(part.Dx()) * s.scale, H: float64(part.Dy()) * s.scale,
	}
	var err error
	r.Clip(surface, 0, func() { err = r.DrawBitmap(box, s.near.bitmap, fluidui.ImageFill, 0) })
	return err == nil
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

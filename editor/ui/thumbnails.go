package ui

import (
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// thumbnailSide is the longest side of a thumbnail, in pixels. FluidUI keeps every bitmap
// in memory, so they must be small.
const thumbnailSide = 128

// thumbnails has small pictures of images. They are made in the background, one after the
// other, when they are first painted.
type thumbnails struct {
	wake func() // paints again

	mu      sync.Mutex
	made    map[string]thumbnail // by the whole path
	waiting []thumbnailJob
	working bool
}

// thumbnail has no bitmap if the file is no image that can be read, or is still waiting.
type thumbnail struct {
	bitmap  *fluidui.Bitmap
	changed time.Time // of the file
}

type thumbnailJob struct {
	path    string
	changed time.Time
}

func newThumbnails(wake func()) *thumbnails {
	return &thumbnails{wake: wake, made: map[string]thumbnail{}}
}

// of returns the thumbnail of an image in the directory of a game, or nil while there is
// none. Then it is on its way.
func (t *thumbnails) of(dir string, file session.File) *fluidui.Bitmap {
	path := filepath.Join(dir, filepath.FromSlash(file.Path))
	t.mu.Lock()
	defer t.mu.Unlock()
	known, ok := t.made[path]
	if ok && known.changed.Equal(file.Changed) {
		return known.bitmap
	}
	t.made[path] = thumbnail{bitmap: known.bitmap, changed: file.Changed} // the old one shows until then
	t.waiting = append(t.waiting, thumbnailJob{path, file.Changed})
	if !t.working {
		t.working = true
		go t.work()
	}
	return known.bitmap
}

func (t *thumbnails) work() {
	for {
		t.mu.Lock()
		if len(t.waiting) == 0 {
			t.working = false
			t.mu.Unlock()
			return
		}
		job := t.waiting[0]
		t.waiting = t.waiting[1:]
		t.mu.Unlock()
		bitmap := makeThumbnail(job.path)
		t.mu.Lock()
		if t.made[job.path].changed.Equal(job.changed) {
			t.made[job.path] = thumbnail{bitmap, job.changed}
		}
		t.mu.Unlock()
		t.wake()
	}
}

func makeThumbnail(path string) *fluidui.Bitmap {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	picture, _, err := image.Decode(file)
	if err != nil {
		return nil // the game says so where the image is used
	}
	bitmap, err := fluidui.NewBitmap(fitted(picture, thumbnailSide))
	if err != nil {
		return nil
	}
	return bitmap
}

// fitted makes a picture smaller until no side is longer than most. A small one gets
// larger with hard edges, by whole steps.
func fitted(picture image.Image, most int) image.Image {
	size := picture.Bounds().Size()
	longest := max(size.X, size.Y, 1)
	if longest <= most {
		return enlargedTo(picture, most)
	}
	source := image.NewRGBA(image.Rectangle{Max: size}) // premultiplied, so that averages are right
	draw.Draw(source, source.Bounds(), picture, picture.Bounds().Min, draw.Src)
	small := image.NewRGBA(image.Rect(0, 0, max(size.X*most/longest, 1), max(size.Y*most/longest, 1)))
	for y := range small.Rect.Max.Y {
		for x := range small.Rect.Max.X {
			small.SetRGBA(x, y, average(source, image.Rect(
				x*size.X/small.Rect.Max.X, y*size.Y/small.Rect.Max.Y,
				(x+1)*size.X/small.Rect.Max.X, (y+1)*size.Y/small.Rect.Max.Y)))
		}
	}
	return small
}

func average(source *image.RGBA, part image.Rectangle) color.RGBA {
	var sum [4]int
	for y := part.Min.Y; y < part.Max.Y; y++ {
		row := source.Pix[source.PixOffset(part.Min.X, y):source.PixOffset(part.Max.X, y)]
		for i, v := range row {
			sum[i%4] += int(v)
		}
	}
	count := max(part.Dx()*part.Dy(), 1)
	return color.RGBA{R: uint8(sum[0] / count), G: uint8(sum[1] / count), B: uint8(sum[2] / count), A: uint8(sum[3] / count)}
}

package ui

import (
	"image"
	"image/color"
	"image/draw"
	"maps"
	"os"
	"reflect"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// thumbnailSide is the longest side of a thumbnail, in pixels. FluidUI keeps every bitmap
// in memory, so they must be small.
const thumbnailSide = 128

// thumbnails has small pictures of files. Those of images are made here, in the background.
// The game draws those of models and templates. Both are made one after the other, when they
// are first painted.
type thumbnails struct {
	wake func()                  // paints again
	ask  func(file paths.InGame) // lets the game draw one, which it gives to take

	mu      sync.Mutex
	dir     paths.OnDisk               // the game's
	changed map[paths.InGame]time.Time // see session.View; a new map each time
	sheets  []api.DataEntry
	round   int // another number whenever the sheets are others
	made    map[paths.InGame]thumbnail
	images  []thumbnailJob // that wait
	working bool
	others  []thumbnailJob // the same for what the game draws
	drawing *thumbnailJob  // what the game draws now
}

// thumbnail has no bitmap if there is nothing to see in the file, or if it is still waiting.
type thumbnail struct {
	bitmap *fluidui.Bitmap
	uses   map[paths.InGame]time.Time // the files that it depends on, and when they were written
	round  int                        // of the sheets, or 0 if it does not depend on those
}

// thumbnailJob is a thumbnail to make. changed is from before it begins, so that nothing
// that is written meanwhile gets lost.
type thumbnailJob struct {
	dir     paths.OnDisk
	path    paths.InGame
	changed map[paths.InGame]time.Time
	round   int
}

func newThumbnails(wake func(), ask func(file paths.InGame)) *thumbnails {
	return &thumbnails{wake: wake, ask: ask, made: map[paths.InGame]thumbnail{}, round: 1}
}

// follow takes over what has changed in the game.
func (t *thumbnails) follow(dir paths.OnDisk, changed map[paths.InGame]time.Time, sheets []api.DataEntry) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if maps.EqualFunc(changed, t.changed, time.Time.Equal) && dir == t.dir && reflect.DeepEqual(sheets, t.sheets) {
		return
	}
	if dir != t.dir {
		t.dir, t.made, t.images, t.others, t.drawing = dir, map[paths.InGame]thumbnail{}, nil, nil, nil
	}
	if !reflect.DeepEqual(sheets, t.sheets) {
		t.sheets = sheets
		t.round++
	}
	t.changed = changed
	go t.wake() // painting finds out which ones are old
}

// sheetsIn returns the entries of the table of sheets.
func sheetsIn(tables []session.Table) []api.DataEntry {
	for _, t := range tables {
		if t.Name == api.SheetTable {
			return t.Entries
		}
	}
	return nil
}

// hasThumbnail says if files of a kind can have one.
func hasThumbnail(kind api.RefType) bool {
	return kind == api.RefImage || kind == api.RefModel || kind == api.RefTemplate
}

// of returns the thumbnail of a file, or nil while there is none. Then it may be on its way.
func (t *thumbnails) of(file session.File) *fluidui.Bitmap {
	t.mu.Lock()
	defer t.mu.Unlock()
	known, ok := t.made[file.Path]
	if ok && t.isRight(known) {
		return known.bitmap
	}
	job := thumbnailJob{dir: t.dir, path: file.Path, changed: t.changed}
	if file.Kind != api.RefImage {
		job.round = t.round
	}
	known.uses, known.round = job.timesOf([]paths.InGame{file.Path}), job.round
	t.made[file.Path] = known // the old one shows until then
	if file.Kind != api.RefImage {
		t.others = append(t.others, job)
		go t.drawNext() // it calls the session, which must not wait for this
	} else if t.images = append(t.images, job); !t.working {
		t.working = true
		go t.work()
	}
	return known.bitmap
}

// isRight says if nothing that a thumbnail depends on has changed.
func (t *thumbnails) isRight(known thumbnail) bool {
	for path, written := range known.uses {
		if !t.changed[path].Equal(written) {
			return false
		}
	}
	return known.round == 0 || known.round == t.round
}

func (j thumbnailJob) timesOf(files []paths.InGame) map[paths.InGame]time.Time {
	times := map[paths.InGame]time.Time{}
	for _, file := range files {
		times[file] = j.changed[file]
	}
	return times
}

// work makes the thumbnails of images.
func (t *thumbnails) work() {
	for {
		t.mu.Lock()
		if len(t.images) == 0 {
			t.working = false
			t.mu.Unlock()
			return
		}
		job := t.images[0]
		t.images = t.images[1:]
		t.mu.Unlock()
		t.keep(job, makeThumbnail(job.path.OnDisk(job.dir)), []paths.InGame{job.path})
	}
}

// keep puts a new thumbnail in the place of the old one.
func (t *thumbnails) keep(job thumbnailJob, bitmap *fluidui.Bitmap, uses []paths.InGame) {
	t.mu.Lock()
	if job.dir == t.dir {
		t.made[job.path] = thumbnail{bitmap: bitmap, uses: job.timesOf(uses), round: job.round}
	}
	t.mu.Unlock()
	t.wake()
}

// drawNext lets the game draw the next one, if it is not at one.
func (t *thumbnails) drawNext() {
	t.mu.Lock()
	if t.drawing != nil || len(t.others) == 0 {
		t.mu.Unlock()
		return
	}
	job := t.others[0]
	t.others, t.drawing = t.others[1:], &job
	t.mu.Unlock()
	t.ask(job.path)
}

// take gets what the game has drawn. The session waits for it to return.
func (t *thumbnails) take(drawn protocol.Thumbnail) {
	t.mu.Lock()
	job := t.drawing
	if job == nil || job.path != drawn.File {
		t.mu.Unlock()
		if job != nil {
			go t.ask(job.path) // the game has got them in the wrong order, and does only the last
		}
		return
	}
	t.drawing = nil
	t.mu.Unlock()
	var bitmap *fluidui.Bitmap
	if len(drawn.Pixels) == 4*thumbnailSide*thumbnailSide {
		// It fails only for a picture without a size.
		bitmap, _ = fluidui.NewBitmap(&image.RGBA{Pix: drawn.Pixels, Stride: 4 * thumbnailSide, Rect: image.Rect(0, 0, thumbnailSide, thumbnailSide)})
	}
	t.keep(*job, bitmap, append(drawn.Uses, job.path))
	go t.drawNext()
}

func makeThumbnail(path paths.OnDisk) *fluidui.Bitmap {
	file, err := os.Open(string(path))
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

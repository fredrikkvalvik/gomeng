package ui

import (
	"image"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/media"

	"github.com/fredrikkvalvik/gomeng/protocol"
)

// pictures shows the newest picture from the game in a surface. Everything but
// what mu guards belongs to the UI thread.
type pictures struct {
	m *workbench

	mu     sync.Mutex // guards the two fields below
	newest *protocol.Picture
	count  uint64 // of changes to newest so far

	painted uint64 // the count of the picture on screen
	// presenter keeps one texture for all pictures. A fluidui.Bitmap each would
	// stay in memory.
	presenter fluidui.VideoPresenter
}

// take gets a picture from the session, on any goroutine.
func (p *pictures) take(picture protocol.Picture) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.replace(&picture)
}

// clear forgets the last picture, on any goroutine.
func (p *pictures) clear() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.replace(nil)
}

// replace needs mu.
func (p *pictures) replace(picture *protocol.Picture) {
	if p.newest != nil {
		p.newest.Release() // nobody reads it: that needs mu
	}
	p.newest = picture
	p.count++
	p.wake()
}

func (p *pictures) wake() {
	if ui := p.m.ui.Load(); ui != nil {
		ui.Post(func() {})
	}
}

func (p *pictures) changed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.count != p.painted
}

func (p *pictures) close() {
	if p.presenter != nil {
		_ = p.presenter.Close() // there is nothing to do about it
		p.presenter = nil
	}
}

// paintNewest needs mu, because the pixels are in use. at is relative to the
// surface.
func (p *pictures) paintNewest(r *fluidui.Renderer, surface, at fluidui.Rect) {
	if p.presenter == nil {
		var err error
		if p.presenter, err = r.NewVideoPresenter(); err != nil {
			p.m.report(err)
			return
		}
	}
	size := p.newest.Size
	frame := media.Frame{
		Pixels:   &image.RGBA{Pix: p.newest.Pixels, Stride: 4 * size.X, Rect: image.Rectangle{Max: size}},
		Sequence: p.count,
	}
	at.X, at.Y = surface.X+at.X, surface.Y+at.Y
	if err := r.DrawVideoFrame(at, p.presenter, frame, fluidui.ImageFill, 0); err != nil {
		p.close() // it may belong to a renderer that is gone, so the next paint makes a new one
	}
}

// sizeOnScreen returns how large a surface is, without its place, or nothing if it has no
// size yet. Surfaces work out where things are in Update as well as in Paint: the pointer can
// come first.
func (m *workbench) sizeOnScreen(id string) (fluidui.Rect, bool) {
	ui := m.ui.Load()
	if ui == nil {
		return fluidui.Rect{}, false
	}
	w, ok := ui.Lookup(id)
	if !ok {
		return fluidui.Rect{}, false
	}
	return fluidui.Rect{W: w.Bounds.W, H: w.Bounds.H}, w.Bounds.W > 0 && w.Bounds.H > 0
}

// spaceFor returns how large a picture for a surface can be, in pixels.
func spaceFor(bounds fluidui.Rect, scale float64) image.Point {
	side := func(length float64) int { return min(int(length*scale), protocol.MaxPictureSide) }
	return image.Pt(side(bounds.W), side(bounds.H))
}

package ui

import (
	"image"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	previewID     = "preview"
	previewPaneID = "preview-pane"
	previewHeight = 170
)

// previewPanel shows what the selected entry looks like in the game, above its
// form. The game draws it. The fields of its own belong to the UI thread, apart from
// what the mutex of pictures guards.
type previewPanel struct {
	pictures

	wanted  session.Place // guarded: the entry that pictures are taken of, or none
	problem string        // guarded: why there is no picture

	space    image.Point // of the surface when it was last painted
	askedFor image.Point // the space that the session was asked to fill
	asked    *controls   // who was asked
}

func newPreviewPanel(m *model) *previewPanel { return &previewPanel{pictures: pictures{m: m}} }

// previewed returns the place of an entry that the game can show by itself, or none.
func previewed(t session.Table, key string) session.Place {
	if !t.Preview || entryIndex(t, key) < 0 {
		return session.Place{}
	}
	return session.Place{Table: t.Name, Key: key}
}

func (p *previewPanel) element() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{
			Update: p.changed, Paint: p.paint, Pointer: p.pointer, Removed: p.close,
		}).ID(previewID).AccessibleName("Preview").Grow(1).Width(fluidui.Percent(100)),
		line(),
	).ID(previewPaneID).Height(fluidui.Px(previewHeight)).Width(fluidui.Percent(100)).NoShrink().
		BindVisible(fluidui.Computed(p.m.preview, func(at session.Place) bool { return at != session.Place{} }))
}

// follow asks for pictures of the selected entry, or for no more if there is none
// to show.
func (p *previewPanel) follow() {
	at, space, current := p.m.preview.Get(), p.space, p.m.current.Load()
	if at == (session.Place{}) {
		space = image.Point{}
	}
	p.mu.Lock()
	same := at == p.wanted && space == p.askedFor && current == p.asked
	if at.Table != p.wanted.Table || current != p.asked {
		p.replace(nil) // within a table, the old picture stays for the moment that a new one takes
	}
	if at != p.wanted {
		p.problem = ""
	}
	p.wanted = at
	p.mu.Unlock()
	if !same {
		p.askedFor, p.asked = space, current
		(*current).ShowEntry(at, space)
	}
}

// takeEntry gets a picture from the session, on any goroutine.
func (p *previewPanel) takeEntry(picture protocol.EntryPicture) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if picture.Table != p.wanted.Table || picture.Key != p.wanted.Key {
		picture.Picture.Release()
		return
	}
	p.problem = picture.Problem
	if picture.Problem != "" {
		p.replace(nil)
		return
	}
	p.replace(&picture.Picture)
}

func (p *previewPanel) paint(r *fluidui.Renderer, bounds fluidui.Rect) {
	p.space = spaceFor(bounds, r.Scale())
	p.follow()
	r.Fill(bounds, 0, r.Theme.Muted)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.painted = p.count
	if p.newest == nil {
		p.write(r, bounds, p.message())
		return
	}
	opacity := 1.0
	if !p.m.running.Get() {
		opacity = 0.35
	}
	at := place(p.newest, bounds.W, bounds.H, r.Scale()).bounds
	r.WithOpacity(opacity, func() { p.paintNewest(r, bounds, at) })
}

// message says why there is no picture. It needs mu.
func (p *previewPanel) message() string {
	switch {
	case !p.m.running.Get():
		return "The game is not running."
	case p.problem != "":
		return p.problem
	}
	return "Loading the preview…"
}

// write puts a text in the middle, on as many lines as it takes.
func (p *previewPanel) write(r *fluidui.Renderer, bounds fluidui.Rect, text string) {
	const size, height = 12, 17
	lines := r.WrapText(text, bounds.W-4*space, size, 400)
	lines = lines[:min(len(lines), int(bounds.H/height))]
	top := bounds.Y + (bounds.H-height*float64(len(lines)))/2
	for i, l := range lines {
		r.Text(fluidui.Rect{X: bounds.X + 2*space, Y: top + height*float64(i), W: bounds.W - 4*space, H: height}, l, size, 400, r.Theme.MutedForeground, true)
	}
}

// pointer starts the preview over when it is clicked.
func (p *previewPanel) pointer(event fluidui.SurfacePointer) {
	if event.Phase == "down" && p.askedFor != (image.Point{}) {
		p.m.session().ShowEntry(p.m.preview.Get(), p.askedFor)
	}
}

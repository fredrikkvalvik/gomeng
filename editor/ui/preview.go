package ui

import (
	"image"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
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
	gripped

	wanted  session.Place // guarded: the entry that pictures are taken of, or none
	taken   session.Place // guarded: the entry in the newest picture
	problem string        // guarded: why there is no picture

	space       image.Point // of the surface
	askedFor    image.Point // the space that the session was asked to fill
	askedAround scene.Rect  // what it was asked to show around the entry
	asked       *controls   // who was asked

	size    fluidui.Rect // of the surface
	wide    bool         // it shows all gizmos until the pointer leaves
	outside bool         // the pointer has left the surface; it can be on the button in it
	pressed bool         // the button is down, and not on a grip
}

func newPreviewPanel(m *model) *previewPanel {
	p := &previewPanel{gripped: gripped{pictures: pictures{m: m}}}
	p.gizmos = func(at *protocol.Placement) []gizmo { // with mu held
		if at == nil || p.taken != p.wanted || !m.running.Get() {
			return nil
		}
		return m.entryGizmos(m.opened.Get(), p.wanted.Key)
	}
	return p
}

// previewed returns the place of an entry that the game can show by itself, or none.
func previewed(t session.Table, key string) session.Place {
	if !t.Preview || entryIndex(t, key) < 0 {
		return session.Place{}
	}
	return session.Place{Table: t.Name, Key: key}
}

func (p *previewPanel) element() fluidui.Element {
	edge, free := fluidui.Px(space), fluidui.Length{}
	return fluidui.FlexColumn(
		fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{
			Update: p.changed, Paint: p.paint, Pointer: p.pointer, Key: p.key, Removed: p.close,
		}).ID(previewID).AccessibleName("Preview").Grow(1).Width(fluidui.Percent(100)),
		line(),
		iconButton(wideID, "maximize", "Show all gizmos", p.toggle).Absolute(edge, edge, free, free).
			BindVisible(fluidui.Computed2(p.m.opened, p.m.entry, func(t session.Table, key string) bool {
				return slices.ContainsFunc(p.m.entryGizmos(t, key), func(g gizmo) bool { return !g.unset })
			})),
	).ID(previewPaneID).Height(fluidui.Px(previewHeight)).Width(fluidui.Percent(100)).NoShrink().
		BindVisible(fluidui.Computed(p.m.preview, func(at session.Place) bool { return at != session.Place{} }))
}

// wideID is the ID of the button that shows all gizmos.
const wideID = previewID + "/gizmos"

func (p *previewPanel) toggle() {
	ui := p.m.ui.Load()
	p.wide, p.stale = !p.wide, true
	p.outside = ui != nil && ui.Hovered() == wideID // or else a key pressed it, and nothing leaves
}

func (p *previewPanel) changed() bool {
	if ui := p.m.ui.Load(); p.wide && p.outside && ui != nil && ui.Hovered() != wideID {
		p.wide = false
	}
	if size, ok := p.m.sizeOnScreen(previewID); ok {
		p.arrange(size)
	}
	return p.pictures.changed() || p.stale
}

// focused returns the ID of the gizmo whose field the user is in, or nothing.
func (p *previewPanel) focused() string {
	if p.m.active == nil {
		return ""
	}
	p.m.mu.Lock()
	defer p.m.mu.Unlock()
	return p.m.active.gizmo
}

// around is what has to be in the picture besides the entry. It has no size while the
// preview shows only that. It never changes during a drag.
func (p *previewPanel) around() (all scene.Rect) {
	if p.held != nil {
		return p.askedAround
	}
	at, focused := p.m.preview.Get(), p.focused()
	if at == (session.Place{}) || !p.wide && focused == "" {
		return all
	}
	for _, g := range p.m.entryGizmos(p.m.opened.Get(), at.Key) {
		if g.unset && g.id != focused {
			continue
		}
		reach := g.reach()
		all.Min = api.Vec2{X: min(all.Min.X, reach.Min.X), Y: min(all.Min.Y, reach.Min.Y)}
		all.Max = api.Vec2{X: max(all.Max.X, reach.Max.X), Y: max(all.Max.Y, reach.Max.Y)}
	}
	return all
}

// follow asks for pictures of the selected entry, or for no more if there is none
// to show.
func (p *previewPanel) follow() {
	at, space, around, current := p.m.preview.Get(), p.space, p.around(), p.m.current.Load()
	if at == (session.Place{}) {
		space = image.Point{}
	}
	p.mu.Lock()
	same := at == p.wanted && space == p.askedFor && around == p.askedAround && current == p.asked
	if at.Table != p.wanted.Table || current != p.asked {
		p.replace(nil) // within a table, the old picture stays for the moment that a new one takes
	}
	if at != p.wanted {
		p.problem = ""
	}
	another := at != p.wanted
	p.wanted = at
	p.mu.Unlock()
	if another {
		p.held, p.hovered, p.pressed = nil, nil, false
	}
	if !same {
		p.askedFor, p.askedAround, p.asked = space, around, current
		(*current).ShowEntry(at, space, around)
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
	p.taken = p.wanted
	p.replace(&picture.Picture)
}

// arrange asks for the picture that the preview needs, and works out where the newest is.
func (p *previewPanel) arrange(size fluidui.Rect) {
	p.space, p.size = spaceFor(size, p.m.density), size
	p.follow()
	p.mu.Lock()
	defer p.mu.Unlock()
	shown := place(p.newest, size.W, size.H, p.m.density)
	p.stale = p.stale || shown != p.shown
	p.shown = shown
}

func (p *previewPanel) paint(r *fluidui.Renderer, bounds fluidui.Rect) {
	p.m.density = r.Scale()
	p.arrange(bounds)
	r.Fill(bounds, 0, r.Theme.Muted)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.painted, p.stale = p.count, false
	if p.newest == nil {
		p.write(r, bounds, p.message())
		return
	}
	opacity := 1.0
	if !p.m.running.Get() {
		opacity = 0.35
	}
	r.WithOpacity(opacity, func() { p.paintNewest(r, bounds, p.shown.bounds) })
	r.Clip(bounds, 0, func() { p.paintGrips(r, bounds) })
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

// pointer drags the grips, and starts the preview over when it is clicked.
func (p *previewPanel) pointer(event fluidui.SurfacePointer) {
	if event.Phase == "leave" {
		p.leave() // it has no coordinates
		p.outside = true
		return
	}
	p.outside = false
	if event.Phase == "cancel" {
		p.pressed = false
		p.putBack()
		return
	}
	if p.focused() != "" {
		p.wide = true // the field is about to lose the focus, but the user is not done
	}
	in, at := api.Vec2{X: event.X, Y: event.Y}, p.shown.toScreen(event.X, event.Y)
	switch {
	case event.Phase == "down":
		p.pressed = p.shown.scale == 0 || !p.grab(in, at)
	case p.held != nil:
		p.pull(in, at)
		if event.Phase == "up" {
			if p.held != nil && !p.letGo() {
				p.restart()
			}
			p.hover(in)
		}
	case event.Phase == "up" && p.pressed:
		p.pressed = false
		p.restart()
	default:
		p.hover(in)
	}
	if event.Phase == "up" && (in.X < 0 || in.Y < 0 || in.X > p.size.W || in.Y > p.size.H) {
		p.outside = true // no leave comes after a drag that ends there
	}
}

func (p *previewPanel) restart() {
	if p.askedFor != (image.Point{}) {
		p.m.session().ShowEntry(p.m.preview.Get(), p.askedFor, p.askedAround)
	}
}

func (p *previewPanel) key(key fluidui.Key, _ fluidui.Modifiers) bool {
	return key == fluidui.KeyEscape && p.putBack()
}

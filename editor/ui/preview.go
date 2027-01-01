package ui

import (
	"reflect"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	previewID    elementID = "preview"       // above the fields
	previewLarge elementID = "preview-large" // in a panel of its own
	// slowly is how fast the time of a preview goes when the user wants to see more.
	slowly = 0.2
)

// previewPanel shows what the selected entry looks like in the game: in a small scene of its
// own, in which the user looks around. The game draws it. The fields of its own belong to
// the UI thread, apart from what the mutex of pictures guards.
type previewPanel struct {
	looking

	wanted  session.Place           // guarded: the entry that pictures are taken of, or none
	taken   session.Place           // guarded: the entry in the newest picture
	problem string                  // guarded: why there is no picture
	about   protocol.PreviewPicture // guarded: the rest of what came with the newest picture

	in3D          *fluidui.Property[bool]
	playing, slow *fluidui.Property[bool]
	small, large  *viewControls
	inMiddle      bool // the large one is the surface of the window

	views   map[api.TableName]*sceneView          // what the user looks at
	reached map[elementID]scene.Rect              // by the gizmo: what has to be in the first view as well
	all     bool                                  // the first view shows everything there is now
	handles map[api.TableName][]api.PreviewHandle // where the user has dragged them
	try     data.Edit                             // what a drag would change, or nil

	askedFor protocol.ShowPreview
	asked    *controls // who was asked
}

func newPreviewPanel(m *workbench) *previewPanel {
	p := &previewPanel{
		in3D: fluidui.NewProperty(false), playing: fluidui.NewProperty(true), slow: fluidui.NewProperty(false),
		views: map[api.TableName]*sceneView{}, reached: map[elementID]scene.Rect{}, handles: map[api.TableName][]api.PreviewHandle{},
	}
	p.looking = looking{
		m: m, gizmos: p.gizmosNow,
		here: p.view, free: p.in3D.Get, click: func(api.Vec2) {},
	}
	p.tools, p.surface = p.toolsNow, p.surfaceOf
	p.small, p.large = newViewControls(m, previewID, p), newViewControls(m, previewLarge, p)
	p.controls = p.small
	return p
}

// previewed returns the place of an entry that the game can show by itself, or none.
func previewed(t session.Table, key api.EntryKey) session.Place {
	if !t.Preview || entryIndex(t, key) < 0 {
		return session.Place{}
	}
	return session.Place{Table: t.Name, Key: key}
}

// view returns the view of the entries of the open table.
func (p *previewPanel) view() *sceneView {
	table := p.m.preview.Get().Table
	if p.views[table] == nil {
		p.views[table] = &sceneView{}
	}
	return p.views[table]
}

// above puts the preview above the fields while no panel shows it, with an edge between them.
func (p *previewPanel) above(fields fluidui.Element) fluidui.Element {
	panels := p.m.panels
	shown := fluidui.Computed2(p.m.preview, p.m.panels.layout, func(at session.Place, _ session.Layout) bool {
		return at != session.Place{} && !p.m.panels.shows(session.PreviewView)
	})
	both := fluidui.NewResizable(fluidui.ResizableProps{
		Options:  fluidui.ResizableOptions{Vertical: true, Panels: map[string]fluidui.ResizablePanelOptions{string(previewPaneID): {MinSize: 10}, string(inspectorID): {MinSize: 10}}},
		OnCommit: panels.resized,
	}, fluidui.FlexColumn(p.element(p.small)).ID(string(previewPaneID)).BindVisible(shown), fields).ID(string(inspectorPartsID))
	return bind(both, shown, fluidui.Target[bool]{
		Name: "sizes", OneWay: true,
		Apply: func(ui *fluidui.UI, _ *fluidui.Widget, _ bool) error {
			ui.Post(func() { panels.resize(ui) }) // it has to be seen or hidden first
			return nil
		},
	})
}

// element is the surface with its buttons. Both elements can be there, but only one is seen.
func (p *previewPanel) element(v *viewControls) fluidui.Element {
	surface := fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{
		Paint: func(r *fluidui.Renderer, bounds fluidui.Rect) { p.controls = v; p.paint(r, bounds) },
		Key:   p.key, Text: v.text, Removed: p.close,
	}).ID(string(v.id)).AccessibleName("Preview picture")
	surface = inFrames(surface, func(*fluidui.UI) bool { return p.isIn(v) && p.changed(v) }, nil)
	some := fluidui.Computed(p.m.preview, func(at session.Place) bool { return at != session.Place{} })
	edge, free := fluidui.Px(space), fluidui.Length{}
	pressed := func(id elementID, icon lucide.Icon, name string, state *fluidui.Property[bool], when bool, variant fluidui.Variant) fluidui.Element {
		return iconButton(id, icon, name, func() { state.Set(!state.Get()) }).Variant(variant).
			BindVisible(fluidui.Computed(state, func(now bool) bool { return now == when }))
	}
	buttons := v.onPicture(v.id+"/time",
		pressed(v.id+"/pause", lucide.Pause, "Pause the preview", p.playing, true, fluidui.Ghost),
		pressed(v.id+"/play", lucide.Play, "Play the preview", p.playing, false, fluidui.Secondary),
		pressed(v.id+"/slower", lucide.Turtle, "Slower", p.slow, false, fluidui.Ghost),
		pressed(v.id+"/faster", lucide.Turtle, "As fast as in the game", p.slow, true, fluidui.Secondary),
		iconButton(v.id+"/again", lucide.RotateCcw, "Start over", p.restart),
	).Align(fluidui.AlignCenter).BindVisible(some)
	above := []fluidui.Element{buttons}
	if p.inMiddle {
		above = append(above, p.m.modesElement(v))
	}
	return fluidui.FlexColumn(
		v.around(surface, p.pointer, p.in3D, some),
		// In a narrow window, the modes come below the buttons.
		fluidui.FlexRow(above...).Wrap().Gap(space).Align(fluidui.AlignStart).Justify(fluidui.SpaceBetween).Absolute(edge, edge, free, edge),
	).Grow(1).Width(fluidui.Percent(100))
}

// isIn says if the preview is seen in the surface with these controls.
func (p *previewPanel) isIn(v *viewControls) bool {
	return (v == p.large) == (p.inMiddle || p.m.panels.shows(session.PreviewView))
}

// gizmosNow returns those of the entry, and the handles of the preview. Call it with mu held.
func (p *previewPanel) gizmosNow(at *protocol.Placement) (all []gizmo) {
	if p.newest == nil || p.taken != p.wanted || !p.m.running.Get() {
		return nil
	}
	if p.newest.World != nil && p.about.First.World != nil {
		at = &protocol.Placement{Outline: &scene.Outline{Seen: true, Beside: p.newest.World.Mul(scene.Ground(0)).Flat()}}
	}
	if at == nil {
		return nil // the entity in the middle is gone
	}
	table := p.m.tableNamed(p.wanted.Table)
	if p.m.dragged != nil { // a gizmo that is held shows by itself where it goes
		table = p.tried(table)
	}
	for _, g := range p.m.entryGizmos(table, p.wanted.Key) {
		g.at = at
		all = append(all, g)
	}
	for _, h := range p.about.Handles {
		move := func(place api.Vec3) {
			p.moveHandle(p.wanted.Table, api.PreviewHandle{Name: h.Name, Place: place, Is3D: h.Is3D})
		}
		g := gizmo{id: "handle/" + elementID(h.Name), name: inWords(h.Name), echoes: true}
		if h.Is3D && p.newest.World != nil {
			world := *p.newest.World
			place := scene.Transform3D{Position: h.Place, Scale: api.Vec3{X: 1, Y: 1, Z: 1}}
			g.kind, g.value = gizmoMove3D, valueOf(h.Place)
			g.preview = func(v api.Value) { move(vector3Of(v)) }
			g.at = &protocol.Placement{Outline: &scene.Outline{Seen: true, Beside: at.Outline.Beside, Frame: &scene.Frame{Transform: place, Parent: world, Own: world.Mul(scene.MoveTo(h.Place))}}}
		} else if !h.Is3D && at.Outline == nil {
			g.kind, g.value, g.at = gizmoPlace, valueOf(api.Vec2{X: h.Place.X, Y: h.Place.Y}), at
			g.preview = func(v api.Value) { to := vectorOf(v); move(api.Vec3{X: to.X, Y: to.Y}) }
		} else {
			continue // a 2D handle in a 3D scene is nowhere
		}
		g.change = g.preview
		all = append(all, g)
	}
	return all
}

// tried returns a table with the change in it that is only shown.
func (p *previewPanel) tried(t session.Table) session.Table {
	if p.try == nil {
		return t
	}
	if edited, _, err := data.Apply([]api.DataTable{{Name: t.Name, Entries: t.Entries}}, p.try); err == nil && len(edited) == 1 {
		t.Entries = edited[0].Entries
	}
	return t
}

func (p *previewPanel) moveHandle(table api.TableName, h api.PreviewHandle) {
	moved := slices.Clone(p.handles[table]) // the game may still be told about the others
	if at := slices.IndexFunc(moved, func(other api.PreviewHandle) bool { return other.Name == h.Name }); at >= 0 {
		moved[at] = h
	} else {
		moved = append(moved, h)
	}
	p.handles[table], p.stale = moved, true
}

func (p *previewPanel) changed(v *viewControls) bool {
	p.controls = v
	if size, ok := p.m.sizeOnScreen(v.id); ok {
		p.arrange(size)
	}
	if here := p.here(); here.whole.Scale > 0 {
		p.controls.percent.Set(here.percent())
	}
	return p.pictures.changed() || p.stale || p.marksChanged()
}

// focused returns the gizmo whose field the user is in, or nothing.
func (p *previewPanel) focused() elementID {
	if p.m.active == nil {
		return noElement
	}
	p.m.mu.Lock()
	defer p.m.mu.Unlock()
	return p.m.active.gizmo
}

// widen makes room in the first view for a gizmo whose field the user is in, and for all of
// them if everything has to be seen. It stays until another entry is selected, so that
// nothing jumps when the field loses the focus.
func (p *previewPanel) widen() {
	focused := p.focused()
	if p.held != nil || !p.all && !focused.IsSet() {
		return
	}
	at := p.m.preview.Get()
	for _, g := range p.m.entryGizmos(p.m.tableNamed(at.Table), at.Key) {
		if g.id == focused || p.all && !g.unset {
			p.reached[g.id] = g.reach()
		}
	}
}

// begin works out the first view of the newest picture. Call it with mu held.
func (p *previewPanel) begin(size fluidui.Rect) {
	if p.newest == nil || p.taken != p.wanted || p.held != nil {
		return
	}
	seen := p.about.First
	if p.all {
		seen = p.about.Now
	}
	for _, r := range p.reached {
		if seen.World != nil {
			box := scene.Box{Min: api.Vec3{X: r.Min.X, Z: r.Min.Y}, Max: api.Vec3{X: r.Max.X, Z: r.Max.Y}}.With(*seen.World)
			seen.World = &box
		} else if at := p.newest.Selected; at != nil {
			seen.Screen = boundsOf([]api.Vec2{seen.Screen.Min, seen.Screen.Max, at.Beside(r.Min), at.Beside(r.Max)})
		}
	}
	look, eye := seen.LookAll(p.newest.Screen, spaceFor(size, p.m.density), p.newest.Whole)
	here := p.here()
	here.first = &look
	if eye != nil {
		here.home = *eye
	}
}

// ask tells the game which pictures the surface needs, or that it needs none.
func (p *previewPanel) ask(size fluidui.Rect) {
	at, current := p.m.preview.Get(), p.m.current.Load()
	if at == (session.Place{}) {
		size = fluidui.Rect{}
	}
	p.mu.Lock()
	if at.Table != p.wanted.Table || current != p.asked {
		p.replace(nil) // within a table, the old picture stays for the moment that a new one takes
	}
	if at != p.wanted {
		p.problem, p.all = "", false
		clear(p.reached)
	}
	another := at != p.wanted
	p.wanted = at
	p.mu.Unlock()
	if another {
		if p.held != nil && p.held.putBack != nil {
			p.held.putBack()
		}
		p.dropStroke()
		p.held, p.hovered, p.turning, p.try = nil, nil, nil, nil
	}
	if current != p.asked {
		clear(p.views)
		clear(p.handles)
	}
	p.widen()
	p.mu.Lock()
	p.begin(size)
	known := p.taken == p.wanted
	p.mu.Unlock()
	show := protocol.ShowPreview{Of: at.DataID, Surface: p.m.of != session.Place{}, Round: p.askedFor.Round, Handles: p.handles[at.Table], Try: p.try}
	p.m.mu.Lock()
	show.Remembered, show.Selected = p.m.tools.remembered[sharedBy{table: at.Table}], p.m.tools.selectedIn(at)
	p.m.mu.Unlock()
	show.Show = p.request(size, p.m.density)
	if here := p.here(); !known && here.look == nil && here.moved == nil {
		show.Look, show.Eye = nil, nil // the game knows what there is to see at first
	}
	if p.playing.Get() {
		show.Speed = 1
		if p.slow.Get() {
			show.Speed = slowly
		}
	}
	if current != p.asked || !reflect.DeepEqual(show, p.askedFor) {
		p.askedFor, p.asked = show, current
		p.m.session().ShowPreview(show)
	}
}

// rest asks for no more pictures if there is nothing to show.
func (p *previewPanel) rest() {
	if p.m.preview.Get() == (session.Place{}) {
		p.ask(fluidui.Rect{})
	}
}

func (p *previewPanel) restart() {
	p.askedFor.Round++
	p.stale = true
	p.m.session().ShowPreview(p.askedFor)
}

// takePreview gets a picture from the session, on any goroutine.
func (p *previewPanel) takePreview(picture protocol.PreviewPicture) {
	if p.keep(picture) {
		p.m.tellHandles(picture)
	}
}

// keep is false for a picture of something else, or if there is none.
func (p *previewPanel) keep(picture protocol.PreviewPicture) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if picture.Of != p.wanted.DataID {
		picture.Picture.Release()
		return false
	}
	p.problem = picture.Problem
	if picture.Problem != "" {
		p.replace(nil)
		return false
	}
	p.taken = p.wanted
	p.replace(&picture.Picture)
	p.about = picture
	p.in3D.Set(picture.First.World != nil)
	return true
}

// arrange asks for the picture that the preview needs, and works out where the newest is.
func (p *previewPanel) arrange(size fluidui.Rect) {
	p.ask(size)
	p.showNewest()
}

func (p *previewPanel) paint(r *fluidui.Renderer, bounds fluidui.Rect) {
	p.m.density = r.Scale()
	p.arrange(bounds)
	r.Fill(bounds, 0, r.Theme.Muted)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.painted, p.stale = p.count, false
	p.paintedMarks()
	if p.newest == nil {
		if p.wanted != (session.Place{}) {
			p.write(r, bounds, p.message())
		}
		return
	}
	opacity := 1.0
	if !p.m.running.Get() {
		opacity = 0.35
	}
	r.WithOpacity(opacity, func() {
		r.Clip(bounds, 0, func() { p.paintNewest(r, bounds, p.shown.areaOf(p.newest, r.Scale())) })
	})
	r.Clip(bounds, 0, func() {
		p.paintMarks(r, bounds)
		p.paintGrips(r, bounds)
		p.paintBox(r, bounds)
	})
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

// pointer drags the grips, and looks around with a drag anywhere else.
func (p *previewPanel) pointer(event surfaceEvent, shift bool) {
	in := event.Vec2
	switch {
	case p.controls.drag(event):
		return
	case event.phase == pointerLeave:
		p.leave() // it has no coordinates
		p.leaveTool()
		return
	case event.phase == pointerCancel:
		p.cancel()
		return
	case p.shown.scale == 0:
		return
	}
	p.mu.Lock()
	old := p.taken != p.wanted
	p.mu.Unlock()
	if old && p.held == nil {
		return // it is a picture of what was here before
	}
	if event.phase == pointerDown {
		p.drawing.adds = shift
	}
	at := p.shown.toScreen(event.X, event.Y)
	if p.drawing.stroke != nil || p.held == nil && p.draws() && p.gripAt(in) == nil {
		p.leave()
		if event.phase == pointerDown && p.m.clicks.isDouble(string(previewID)) && p.pressLine(in, true) {
			return
		}
		p.draw(event.phase, in, at)
		return
	}
	p.leaveTool()
	if event.phase == pointerDown {
		if p.m.clicks.isDouble(string(previewID)) && p.gripAt(in) == nil && p.pressLine(in, true) {
			return
		}
	}
	switch {
	case p.drawing.box != nil:
		p.selectWith(event.phase, in)
	case p.held != nil:
		p.pull(in, at)
		if event.phase == pointerUp {
			ofTool := p.held != nil && p.held.putBack != nil
			if p.held != nil {
				p.letGo()
			}
			if !ofTool { // that shows the last try until the game has answered
				p.try = nil
			}
			p.hover(in)
		}
	case p.in3D.Get():
		p.lookWith(event.phase, in, at)
		if event.phase == pointerDown {
			p.chooseMark()
		}
	case event.phase == pointerDown && !p.grab(in, at) && p.boxes():
		p.selectWith(event.phase, in)
	case event.phase == pointerDown:
		p.chooseMark()
		if p.held == nil {
			p.controls.take(in)
		}
	default:
		p.hover(in)
	}
}

// boxes says if a drag on an empty place draws a box to select with: in 2D, where the pointer is
// for the modes of a workbench. Then something else moves the view.
func (p *previewPanel) boxes() bool {
	own := p.m.tableNamed(p.m.of.Table).Workbench
	return p.inMiddle && !p.in3D.Get() && own != nil && len(own.Modes) > 0
}

// cancel puts back what is being dragged. It returns false if nothing is.
func (p *previewPanel) cancel() bool {
	p.turning = nil
	was := p.dropStroke() || p.dropBox() || p.putBack()
	p.try = nil
	return was
}

func (p *previewPanel) key(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	if key == fluidui.KeyEscape {
		return p.cancel() || p.m.leaveSections() || p.closeDrawing()
	}
	return p.deleteMarks(key, modifiers) || p.controls.key(key, modifiers) || p.eyeNow() != nil && p.keyForEye(key, modifiers)
}

// showAll goes back to the first view, but with everything there is now and all gizmos in it.
func (p *previewPanel) showAll() {
	p.goBack()
	p.all, p.stale = true, true
}

func (p *previewPanel) showSelected() { p.showAll() }

// tryOut shows in the preview, or in the scene, what a change would do. It counts only until
// the drag that it is for ends: then make the change, and call endTry.
func (m *workbench) tryOut(change func()) {
	p := m.shownEntry
	was := p.try
	m.trying, p.try = true, nil
	change()
	if m.trying = false; p.try == nil {
		p.try = was
	}
}

// tryToo shows an edit beside the others of the same change.
func (p *previewPanel) tryToo(edit data.Edit) {
	switch others := p.try.(type) {
	case nil:
		p.try = edit
	case data.Together:
		p.try = data.Together{Edits: append(slices.Clone(others.Edits), edit)}
	default:
		p.try = data.Together{Edits: []data.Edit{others, edit}}
	}
	p.stale = true
}

func (m *workbench) endTry() { m.shownEntry.try, m.shownEntry.stale = nil, true }

package ui

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	sceneID elementID = "scene"
	// clickSlack is how far the pointer can move in a click.
	clickSlack = 3
	// markerSize is the distance from the middle of a marker to its corners.
	markerSize = 7
)

// scenePanel shows the running scene, and lets the user click and drag what is
// in it. The game draws the scene, and the panel draws the selection on top.
type scenePanel struct {
	looking
	painting

	m *model

	hasPicture *fluidui.Property[bool] // also an old one, of a game that has ended

	snapping  *snapping               // see addSnapping
	has3D     fluidui.Ref[bool]       // something of the scene is in the 3D world
	ownEye    *fluidui.Property[bool] // the user looks at that with an eye of their own
	ownView3D fluidui.Ref[bool]       // that is so now: never while the game plays
	lentFocus bool                    // the panel has the focus of the list while F is held

	handledHeader *fluidui.Property[elementID] // the key of the header of the component that is handled

	// The mu of the workbench guards this, not that of the pictures: it belongs to the state of
	// the selected entity there.
	handled handled // the component of that with the gizmos

	askedFor protocol.Show
	views    map[paths.InGame]*sceneView // what the user looks at in each scene
	asked    *controls                   // who was asked for pictures of that size
	press    *press                      // nil unless a button is down on the panel

	drawn *protocol.EntityState // what the grips were drawn for
}

// placedPicture is where a picture is in the panel. Without a picture, the scale
// is zero.
type placedPicture struct {
	bounds fluidui.Rect // relative to the panel, like the pointer
	scale  float64      // from the game's screen to the panel
	pan    api.Vec2     // the place on the game's screen in its corner
}

// press is what the user does between pressing and releasing the button.
type press struct {
	from, to api.Vec2            // on the game's screen
	hit      *protocol.Placement // what is dragged; nil until the game has answered
	moved    bool                // it is a drag, not a click
	released bool
	position api.Vec2 // where hit is now
}

func newScenePanel(m *model) *scenePanel {
	p := &scenePanel{
		m: m, views: map[paths.InGame]*sceneView{}, hasPicture: fluidui.NewProperty(false),
		ownEye: fluidui.NewProperty(true), has3D: fluidui.Computed(m.entities, in3D),
		handledHeader: fluidui.NewProperty(noElement), brushText: fluidui.NewProperty(""),
	}
	both := func(a, b bool) bool { return a && b }
	p.ownView3D = fluidui.Computed2(fluidui.Computed2(p.has3D, p.ownEye, both), m.playing, func(own, playing bool) bool { return own && !playing })
	p.looking = looking{
		m: m.workbench, gizmos: p.entityGizmos,
		here: p.view, free: func() bool { return p.ownView3D.Get() }, click: p.clicked,
	}
	p.tools, p.surface = p.toolsNow, p.surfaceOf
	p.controls = newViewControls(m.workbench, sceneID, p)
	return p
}

// showAll looks at everything in the scene that is not hidden, when the game has said
// where that is.
func (p *scenePanel) showAll() {
	here, ui := p.here(), p.m.ui.Load()
	if !p.m.running.Get() || ui == nil {
		return
	}
	p.m.session().Measure(func(extent scene.Extent) {
		ui.Post(func() {
			switch {
			case p.eyeNow() == nil:
				here.show(extent.Screen)
			case extent.World != nil:
				here.see(extent.World.Min.Add(extent.World.Max).Mul(0.5), extent.World.Max.Sub(extent.World.Min).Length()/2)
			}
			p.stale = true
		})
	})
}

// showSelected looks at the selected entity, or at everything if there is none.
func (p *scenePanel) showSelected() {
	p.mu.Lock()
	var at *protocol.Placement
	if p.newest != nil {
		at = p.newest.Selected
	}
	p.mu.Unlock()
	switch {
	case at == nil || at.Entity != p.m.selected.Get():
		p.showAll()
	case p.eyeNow() == nil:
		if places := seenOf(at); len(places) > 0 {
			p.here().show(boundsOf(places))
		}
	case at.Outline != nil:
		p.here().see(at.Outline.Middle, at.Outline.Size)
	}
}

// view returns the view of the open scene.
func (p *scenePanel) view() *sceneView {
	file := p.m.sceneFile.Get()
	if p.views[file] == nil {
		p.views[file] = &sceneView{home: home}
	}
	return p.views[file]
}

func (p *scenePanel) element() fluidui.Element {
	picture := fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{
		Paint:   p.paint,
		Key:     p.key,
		Text:    p.controls.text,
		Removed: p.close,
	}).ID(string(sceneID)).AccessibleName("Scene")
	picture = inFrames(picture, func(*fluidui.UI) bool { return p.changed() }, nil)
	column := p.controls.around(picture, p.pointer, p.ownView3D, p.m.running)
	p.takeDrops(column.Widget)
	return column
}

// pictured shows what the scene looks like, on any goroutine.
func (p *scenePanel) pictured(picture protocol.Picture) {
	p.snapping.measure(picture.Unit)
	p.take(picture)
	p.hasPicture.Set(true)
}

func (p *scenePanel) projectOpened(ProjectOpened) error {
	p.clear()
	p.hasPicture.Set(false)
	return nil
}

func (p *scenePanel) changed() bool {
	if size, ok := p.m.sizeOnScreen(sceneID); ok && !p.m.tableInMiddle.Get() {
		p.arrange(size)
	}
	p.m.mu.Lock()
	state := p.m.state
	p.m.mu.Unlock()
	if here := p.here(); here.whole.Scale > 0 {
		p.controls.percent.Set(here.percent())
	}
	return p.pictures.changed() || p.stale || p.drawn != state || p.marksChanged()
}

// arrange asks for the pictures that the panel needs, and works out where the newest is.
func (p *scenePanel) arrange(size fluidui.Rect) {
	p.ask(size, p.m.density)
	p.showNewest()
}

func (p *scenePanel) paint(r *fluidui.Renderer, bounds fluidui.Rect) {
	if p.m.tableInMiddle.Get() {
		return // it is about to be hidden
	}
	p.m.density = r.Scale()
	p.arrange(bounds)
	r.Fill(bounds, 0, r.Theme.Muted)
	if isTemplate(p.m.sceneFile.Get()) {
		tint := templateInk
		tint.A = 0x14
		r.Fill(bounds, 0, tint)
		defer r.Border(bounds, 0, 2, templateInk)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.painted, p.stale = p.count, false
	p.paintedMarks()
	p.m.mu.Lock()
	p.drawn = p.m.state
	p.m.mu.Unlock()
	if p.newest == nil {
		return
	}
	p.paintPicture(r, bounds)
	if p.eyeNow() == nil {
		p.paintOutside(r, bounds)
	}
	if p.m.running.Get() {
		r.Clip(bounds, 0, func() { p.paintSelection(r, bounds) })
	}
}

// ask tells the session which pictures the panel needs.
func (p *scenePanel) ask(bounds fluidui.Rect, scale float64) {
	session := p.m.current.Load()
	if session != p.asked {
		p.views = map[paths.InGame]*sceneView{} // it is another project
	}
	show := p.request(bounds, scale)
	same := show.Space == p.askedFor.Space && equal(show.Look, p.askedFor.Look) && equal(show.Eye, p.askedFor.Eye)
	if !same || session != p.asked {
		p.askedFor, p.asked = show, session
		(*session).ShowPictures(show)
	}
}

// equal says if two things, which can be nil, are the same.
func equal[T comparable](a, b *T) bool { return a == b || a != nil && b != nil && *a == *b }

// rest asks for no more pictures, until the panel is painted again.
func (p *scenePanel) rest() { p.ask(fluidui.Rect{}, 1) }

// areaOf returns where a picture is, which can be of a moment before.
func (s placedPicture) areaOf(picture *protocol.Picture, density float64) fluidui.Rect {
	x, y := s.fromScreen(picture.Corner)
	times := s.scale / picture.Scale
	return fluidui.Rect{X: onPixel(x, density), Y: onPixel(y, density), W: onPixel(float64(picture.Size.X)*times, density), H: onPixel(float64(picture.Size.Y)*times, density)}
}

// paintOutside makes darker what the player does not see. It needs mu.
func (p *scenePanel) paintOutside(r *fluidui.Renderer, panel fluidui.Rect) {
	left, top := p.shown.fromScreen(api.Vec2{})
	right, bottom := p.shown.fromScreen(api.Vec2{X: float64(p.newest.Screen.X), Y: float64(p.newest.Screen.Y)})
	inside := func(v, most float64) float64 { return min(max(v, 0), most) }
	x1, y1, x2, y2 := inside(left, panel.W), inside(top, panel.H), inside(right, panel.W), inside(bottom, panel.H)
	r.WithOpacity(0.45, func() {
		for _, area := range []fluidui.Rect{{W: panel.W, H: y1}, {Y: y2, W: panel.W, H: panel.H - y2}, {Y: y1, W: x1, H: y2 - y1}, {X: x2, Y: y1, W: panel.W - x2, H: y2 - y1}} {
			if area.W > 0 && area.H > 0 {
				area.X, area.Y = panel.X+area.X, panel.Y+area.Y
				r.Fill(area, 0, r.Theme.Muted)
			}
		}
	})
	r.Clip(panel, 0, func() {
		r.Border(fluidui.Rect{X: panel.X + left - 1, Y: panel.Y + top - 1, W: right - left + 2, H: bottom - top + 2}, 0, 1, r.Theme.MutedForeground)
	})
}

// paintSelection draws around what the selected entity covers, or marks where
// it is if that is nothing.
func (p *scenePanel) paintSelection(r *fluidui.Renderer, panel fluidui.Rect) {
	drawIn := func(ink color.Color) func(points ...[2]float64) {
		return func(points ...[2]float64) {
			for i := range points {
				points[i][0] += panel.X
				points[i][1] += panel.Y
			}
			r.Stroke(points, 1.5, ink)
		}
	}
	line := drawIn(r.Theme.Ring)
	selected := p.newest.Selected
	if selected == nil {
		return
	}
	b, tiles := p.brushed()
	if b != nil && b.entity == selected.Entity {
		p.paintPointed(tiles, line)
	}
	if selected.Outline != nil {
		p.paintOutline(selected.Outline, line)
	} else {
		p.paintAreas(selected, line)
	}
	if b == nil {
		p.paintMarks(r, panel)
		p.paintGrips(r, panel)
	}
}

// paintAreas is paintSelection for something on the game's screen.
func (p *scenePanel) paintAreas(selected *protocol.Placement, line func(points ...[2]float64)) {
	for _, area := range selected.Areas {
		var outline [][2]float64
		for _, corner := range []api.Vec2{area.Min, {X: area.Max.X, Y: area.Min.Y}, area.Max, {X: area.Min.X, Y: area.Max.Y}, area.Min} {
			x, y := p.shown.fromScreen(selected.Seen(corner))
			outline = append(outline, [2]float64{x, y})
		}
		line(outline...)
	}
	if len(selected.Areas) == 0 {
		p.paintMarker(selected.Seen(api.Vec2{}), line)
	}
}

// paintMarker shows where something is that covers nothing.
func (p *scenePanel) paintMarker(at api.Vec2, line func(points ...[2]float64)) {
	x, y := p.shown.fromScreen(at)
	line([2]float64{x - markerSize, y}, [2]float64{x, y - markerSize}, [2]float64{x + markerSize, y},
		[2]float64{x, y + markerSize}, [2]float64{x - markerSize, y})
}

// paintOutline is paintSelection for something in the 3D world.
func (p *scenePanel) paintOutline(o *scene.Outline, line func(points ...[2]float64)) {
	for _, l := range o.Lines {
		var points [][2]float64
		for _, at := range l {
			x, y := p.shown.fromScreen(at)
			points = append(points, [2]float64{x, y})
		}
		line(points...)
	}
	if len(o.Lines) == 0 && o.Seen {
		p.paintMarker(o.At, line)
	}
}

func (s placedPicture) fromScreen(at api.Vec2) (x, y float64) {
	return s.bounds.X + (at.X-s.pan.X)*s.scale, s.bounds.Y + (at.Y-s.pan.Y)*s.scale
}

func (s placedPicture) toScreen(x, y float64) api.Vec2 {
	return api.Vec2{X: (x-s.bounds.X)/s.scale + s.pan.X, Y: (y-s.bounds.Y)/s.scale + s.pan.Y}
}

// pointer handles the mouse. Its coordinates are relative to the panel.
func (p *scenePanel) pointer(event surfaceEvent, shift bool) {
	if p.controls.drag(event) {
		return
	}
	if event.phase == pointerCancel {
		p.cancel()
		return
	}
	if event.phase == pointerLeave {
		p.leave() // it has no coordinates
		p.leaveTool()
		return
	}
	if p.shown.scale == 0 || !p.m.running.Get() {
		p.press, p.held, p.hovered = nil, nil, nil
		p.dropStroke()
		return
	}
	if event.phase == pointerDown {
		p.drawing.adds = shift
	}
	at := p.shown.toScreen(event.X, event.Y)
	if b, tiles := p.brushed(); b != nil {
		p.paintWith(b, tiles, event.phase, at)
		return
	}
	in := event.Vec2
	if p.drawing.stroke != nil || p.held == nil && p.draws() && p.gripAt(in) == nil {
		p.leave()
		if event.phase == pointerDown && p.m.clicks.isDouble(string(sceneID)) && p.pressLine(in, true) {
			return
		}
		p.draw(event.phase, in, at)
		return
	}
	p.leaveTool()
	if event.phase == pointerDown {
		defer p.chooseMark()
		if double := p.m.clicks.isDouble(string(sceneID)); p.gripAt(in) == nil && p.pressLine(in, double) {
			return
		}
	}
	if p.eyeNow() != nil && p.press == nil && p.held == nil || p.turning != nil {
		p.lookWith(event.phase, in, at)
		return
	}
	switch {
	case event.phase == pointerDown:
		if !p.grab(in, at) {
			p.begin(at)
		}
	case p.held != nil:
		p.pull(in, at)
		if event.phase == pointerUp {
			if from := p.held.from; !p.letGo() {
				p.clicked(from)
			}
			p.hover(in)
		}
	case p.press == nil || p.press.released:
		if event.phase == pointerMove {
			p.hover(in)
		}
	case event.phase == pointerMove:
		p.press.to = at
		p.drag()
	case event.phase == pointerUp:
		p.press.to, p.press.released = at, true
		p.drag()
		p.finish()
	}
}

// clicked selects what is at a point, without dragging it.
func (p *scenePanel) clicked(at api.Vec2) {
	p.begin(at)
	p.press.released = true
	p.finish()
}

// begin asks the game what the button was pressed on.
func (p *scenePanel) begin(at api.Vec2) {
	press := &press{from: at, to: at}
	p.press = press
	if marked := p.markerAt(at); marked != nil {
		press.take(marked)
		return
	}
	ui := p.m.ui.Load()
	p.m.session().Pick(at, func(hit *protocol.Placement) {
		ui.Post(func() {
			if p.press != press {
				return // the user has gone on with something else
			}
			if hit == nil {
				p.press = nil
				p.m.selected.Set(api.NoEntity)
				return
			}
			p.m.selected.Set(hit.Entity)
			p.m.closeTable() // also if it was selected already
			press.take(hit)
			p.drag()
			p.finish()
		})
	})
}

// markerAt returns the selected entity if there is a marker for it at a point.
func (p *scenePanel) markerAt(at api.Vec2) *protocol.Placement {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.newest == nil || p.newest.Selected == nil || len(p.newest.Selected.Areas) > 0 || p.newest.Selected.Outline != nil {
		return nil
	}
	marked := p.newest.Selected.Seen(api.Vec2{})
	if math.Hypot(at.X-marked.X, at.Y-marked.Y)*p.shown.scale > markerSize+clickSlack {
		return nil
	}
	return p.newest.Selected
}

func (pr *press) take(hit *protocol.Placement) { pr.hit, pr.position = hit, hit.Transform.Position }

// drag shows the entity where the pointer has taken it.
func (p *scenePanel) drag() {
	press := p.press
	if press.hit == nil || press.hit.Outline != nil || !p.canMove() {
		return
	}
	delta := api.Vec2{X: press.to.X - press.from.X, Y: press.to.Y - press.from.Y}
	if !press.moved && math.Hypot(delta.X, delta.Y)*p.shown.scale < clickSlack {
		return
	}
	press.moved = true
	delta = api.Vec2{X: math.Round(delta.X), Y: math.Round(delta.Y)}
	position, ok := scene.Moved(press.hit.Transform.Position, delta, press.hit.Parent)
	position = snapped(position, press.hit.Transform.Position, p.snapping.of(press.hit))
	if !ok || position == press.position {
		return
	}
	press.position = position
	if !press.hit.Placed { // or else finish shows why it cannot be moved
		p.m.session().Preview(moveTo(press.hit.Entity, position))
	}
}

// finish makes a drag that has ended one edit.
func (p *scenePanel) finish() {
	press := p.press
	if !press.released || press.hit == nil {
		return // the button is down, or the game has not answered yet
	}
	p.press = nil
	if press.position != press.hit.Transform.Position {
		_ = p.m.edit(moveTo(press.hit.Entity, press.position)) // edit shows the error
	}
}

// cancel puts back what is being dragged. It returns false if nothing is.
func (p *scenePanel) cancel() bool {
	p.turning = nil
	if p.unpaint() || p.dropStroke() || p.putBack() {
		return true
	}
	press := p.press
	p.press = nil
	if press == nil || press.hit == nil || press.position == press.hit.Transform.Position {
		return press != nil
	}
	if !press.hit.Placed {
		p.m.session().Preview(moveTo(press.hit.Entity, press.hit.Transform.Position))
	}
	return true
}

func (p *scenePanel) key(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	if key == fluidui.KeyEscape {
		if p.cancel() {
			return true
		}
		b, _ := p.brushed()
		p.takeBrush(nil)
		return b != nil || p.m.leaveSections() || p.closeDrawing() || p.handleTransform()
	}
	if p.deleteMarks(key, modifiers) || p.controls.key(key, modifiers) || p.nudge3D(key, modifiers) {
		return true
	}
	if p.eyeNow() != nil {
		return p.keyForEye(key, modifiers)
	}
	delta, ok := map[fluidui.Key]api.Vec2{
		fluidui.KeyLeft: {X: -1}, fluidui.KeyRight: {X: 1}, fluidui.KeyUp: {Y: -1}, fluidui.KeyDown: {Y: 1},
	}[key]
	if !ok || modifiers.Meta || modifiers.Control || modifiers.Alt {
		return false
	}
	p.nudge(keyStep(delta, modifiers))
	return true
}

// keyInList does what a key of the view means while the list has the focus. Its letter comes as
// text too, and the list would go to a name with it. So the panel has the focus until the key is
// up.
func (p *scenePanel) keyInList(ui *fluidui.UI, key fluidui.Key, modifiers fluidui.Modifiers) bool {
	if !p.controls.key(key, modifiers) {
		return false
	}
	p.lentFocus = ui.Focus(string(sceneID)) == nil
	return true
}

// takeBackFocus gives the focus back to the list after F.
func (p *scenePanel) takeBackFocus(ui *fluidui.UI, key fluidui.Key) {
	if key != fluidui.KeyF || !p.lentFocus {
		return
	}
	p.lentFocus = false
	if focusedIn(ui) == sceneID {
		_ = ui.Focus(string(treeID))
	}
}

// keyStep makes the step of an arrow key longer with Shift.
func keyStep(delta api.Vec2, modifiers fluidui.Modifiers) api.Vec2 {
	if modifiers.Shift {
		return api.Vec2{X: 10 * delta.X, Y: 10 * delta.Y}
	}
	return delta
}

// nudge moves the selected entity.
func (p *scenePanel) nudge(delta api.Vec2) {
	p.m.mu.Lock()
	state := p.m.state // newer than the last picture
	p.m.mu.Unlock()
	p.mu.Lock()
	var selected *protocol.Placement
	if p.newest != nil {
		selected = p.newest.Selected
	}
	p.mu.Unlock()
	if state == nil || selected == nil || selected.Entity != state.ID || p.press != nil || p.held != nil || !p.canMove() {
		return
	}
	position, ok := scene.Moved(state.Transform.Position, delta, selected.Parent)
	if selected.Outline != nil {
		// On its plane, where a pixel of the screen is no whole number of anything.
		step := stepFor(1 / selected.Pixels())
		position, ok = state.Transform.Position, transform3DOf(state) < 0 && selected.Outline.Seen
		position = api.Vec2{X: roundTo(position.X+step*delta.X, step), Y: roundTo(position.Y+step*delta.Y, step)}
	}
	if step := p.snapping.of(selected); step > 0 && ok {
		// The key goes along the axis that looks most like it, to the next step.
		was, times := state.Transform.Position, step*max(math.Abs(delta.X), math.Abs(delta.Y))
		by := api.Vec2{X: position.X - was.X, Y: position.Y - was.Y}
		position = was
		if math.Abs(by.X) >= math.Abs(by.Y) {
			position.X = roundTo(was.X+math.Copysign(times, by.X), step)
		} else {
			position.Y = roundTo(was.Y+math.Copysign(times, by.Y), step)
		}
	}
	if ok {
		p.m.session().Nudge(func() { _ = p.m.edit(moveTo(state.ID, position)) }) // edit shows the error
	}
}

// canMove says if the selected entity stays where the user puts it. While the
// game plays, scripts move it.
func (p *scenePanel) canMove() bool {
	return p.m.running.Get() && !p.m.playing.Get() && p.m.hasEntity.Get()
}

func moveTo(entity api.EntityID, position api.Vec2) scene.Edit {
	v, err := value.Of(position)
	if err != nil {
		panic(err) // only for types that cannot be a value
	}
	return scene.SetField{Entity: entity, Component: scene.TransformIndex, Field: api.PositionField, Value: v}
}

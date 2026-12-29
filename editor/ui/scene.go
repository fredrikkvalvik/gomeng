package ui

import (
	"image"
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	sceneID = "scene"
	// clickSlack is how far the pointer can move in a click.
	clickSlack = 3
	// markerSize is the distance from the middle of a marker to its corners.
	markerSize = 7
)

// scenePanel shows the running scene, and lets the user click and drag what is
// in it. The game draws the scene, and the panel draws the selection on top.
type scenePanel struct {
	gripped

	askedFor protocol.Show
	look     looking // in the 3D world
	gestures *fluidui.PanZoom
	asked    *controls // who was asked for pictures of that size
	press    *press    // nil unless a button is down on the panel
	stroke   *stroke   // the same while painting
	pan      api.Vec2  // how far the picture is from the middle of the game's screen
	pointed  api.Cell  // the cell under the pointer while painting
	pointing bool      // there is one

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
	return &scenePanel{gripped: gripped{pictures: pictures{m: m}, gizmos: m.gizmos}}
}

func (p *scenePanel) element() fluidui.Element {
	picture := fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{
		Update:  p.changed,
		Paint:   p.paint,
		Pointer: p.pointer,
		Key:     p.key,
		Text:    p.text,
		Scroll:  p.scroll,
		Removed: p.close,
	}).ID(sceneID).AccessibleName("Scene")
	edge := fluidui.Px(0)
	column := fluidui.FlexColumn(p.newEyeGestures(), picture.Absolute(edge, edge, edge, edge)).Grow(1).Width(fluidui.Percent(100))
	p.takeDrops(column.Widget)
	return column
}

func (p *scenePanel) changed() bool {
	p.m.mu.Lock()
	state := p.m.state
	p.m.mu.Unlock()
	return p.pictures.changed() || p.stale || p.drawn != state
}

func (p *scenePanel) paint(r *fluidui.Renderer, bounds fluidui.Rect) {
	if p.m.hasTable.Get() {
		return // it is about to be hidden
	}
	p.ask(bounds, r.Scale())
	r.Fill(bounds, 0, r.Theme.Muted)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.painted, p.stale = p.count, false
	p.m.mu.Lock()
	p.drawn = p.m.state
	p.m.mu.Unlock()
	p.shown = place(p.newest, bounds.W, bounds.H, r.Scale())
	if p.newest == nil {
		return
	}
	opacity := 1.0
	if !p.m.running.Get() {
		opacity = 0.35
	}
	r.WithOpacity(opacity, func() { p.paintNewest(r, bounds, p.shown.bounds) })
	if opacity == 1 {
		r.Clip(bounds, 0, func() { p.paintSelection(r, bounds) })
	}
}

// ask tells the session how large pictures should be.
func (p *scenePanel) ask(bounds fluidui.Rect, scale float64) {
	space, session := spaceFor(bounds, scale), p.m.current.Load()
	if session != p.asked {
		p.pan, p.look = api.Vec2{}, looking{} // it is another project
	}
	show := protocol.Show{Space: space, Look: p.lookNow(space), Eye: p.eyeNow()}
	p.gestures.SetGestures(show.Eye != nil)
	if show.Eye != nil {
		show.Look = nil
	}
	same := show.Space == p.askedFor.Space && equal(show.Look, p.askedFor.Look) && equal(show.Eye, p.askedFor.Eye)
	if !same || session != p.asked {
		p.askedFor, p.asked = show, session
		(*session).ShowPictures(show)
	}
}

// lookNow returns the part of the scene that the user has moved the picture to.
func (p *scenePanel) lookNow(space image.Point) *scene.Look {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pan == (api.Vec2{}) || p.newest == nil {
		return nil
	}
	look := scene.WholeScreen(p.newest.Screen, space, p.newest.Whole)
	look.Middle = api.Vec2{X: look.Middle.X + p.pan.X, Y: look.Middle.Y + p.pan.Y}
	return &look
}

// equal says if two things, which can be nil, are the same.
func equal[T comparable](a, b *T) bool { return a == b || a != nil && b != nil && *a == *b }

// rest asks for no more pictures, until the panel is painted again.
func (p *scenePanel) rest() { p.ask(fluidui.Rect{}, 1) }

// place puts a picture in the middle of the panel.
func place(picture *protocol.Picture, width, height, density float64) placedPicture {
	if picture == nil {
		return placedPicture{}
	}
	w, h := float64(picture.Size.X), float64(picture.Size.Y)
	fit := min(width/w, height/h)
	if math.Abs(fit*density-1) < 0.02 {
		fit = 1 / density // made for this size, so every pixel stays sharp
	}
	whole := func(at float64) float64 { return math.Round(at*density) / density }
	return placedPicture{
		bounds: fluidui.Rect{X: whole((width - w*fit) / 2), Y: whole((height - h*fit) / 2), W: w * fit, H: h * fit},
		scale:  fit * picture.Scale,
		pan:    picture.Corner,
	}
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
	if p.eyeNow() == nil { // the eye sees no screen
		left, top := p.shown.fromScreen(api.Vec2{})
		right, bottom := p.shown.fromScreen(api.Vec2{X: float64(p.newest.Screen.X), Y: float64(p.newest.Screen.Y)})
		drawIn(r.Theme.MutedForeground)([2]float64{left, top}, [2]float64{right, top}, [2]float64{right, bottom}, [2]float64{left, bottom}, [2]float64{left, top})
	}
	selected := p.newest.Selected
	if selected == nil {
		return
	}
	b, tiles := p.m.brushed()
	if b != nil && b.entity == selected.Entity {
		p.paintPointed(tiles, line)
	}
	if selected.Outline != nil {
		p.paintOutline(selected.Outline, line)
	} else {
		p.paintAreas(selected, line)
	}
	if b == nil {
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
func (p *scenePanel) pointer(event fluidui.SurfacePointer) {
	if event.Phase == "cancel" {
		p.cancel()
		return
	}
	if event.Phase == "leave" {
		p.leave() // it has no coordinates
		return
	}
	if p.shown.scale == 0 || !p.m.running.Get() {
		p.press, p.held, p.hovered = nil, nil, nil
		return
	}
	at := p.shown.toScreen(event.X, event.Y)
	if b, tiles := p.m.brushed(); b != nil {
		p.paintWith(b, tiles, event.Phase, at)
		return
	}
	in := api.Vec2{X: event.X, Y: event.Y}
	if p.eyeNow() != nil && p.press == nil && p.held == nil || p.look.down {
		p.lookWith(event.Phase, in, at)
		return
	}
	switch {
	case event.Phase == "down":
		if !p.grab(in, at) {
			p.begin(at)
		}
	case p.held != nil:
		p.pull(in, at)
		if event.Phase == "up" {
			if from := p.held.from; !p.letGo() {
				p.begin(from)
				p.press.released = true
				p.finish()
			}
			p.hover(in)
		}
	case p.press == nil || p.press.released:
		if event.Phase == "move" {
			p.hover(in)
		}
	case event.Phase == "move":
		p.press.to = at
		p.drag()
	case event.Phase == "up":
		p.press.to, p.press.released = at, true
		p.drag()
		p.finish()
	}
}

// scroll looks at another part of a 2D scene. In 3D, p.gestures takes the scrolling.
func (p *scenePanel) scroll(_, _, dx, dy float64, _ bool) bool {
	if p.shown.scale == 0 {
		return false
	}
	p.panTo(api.Vec2{X: p.pan.X + dx/p.shown.scale, Y: p.pan.Y + dy/p.shown.scale})
	return true
}

func (p *scenePanel) panTo(at api.Vec2) { p.pan, p.stale = at, true }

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
				p.m.selected.Set("")
				return
			}
			p.m.selected.Set(hit.Entity)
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
	position = snapped(position, press.hit.Transform.Position, p.m.snapping.of(press.hit))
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
	p.look.down = false
	if p.unpaint() || p.putBack() {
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
		b, _ := p.m.brushed()
		p.m.takeBrush(nil)
		return b != nil
	}
	if p.nudge3D(key, modifiers) {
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
	if step := p.m.snapping.of(selected); step > 0 && ok {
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
		_ = p.m.edit(moveTo(state.ID, position)) // edit shows the error
	}
}

// canMove says if the selected entity stays where the user puts it. While the
// game plays, scripts move it.
func (p *scenePanel) canMove() bool {
	return p.m.running.Get() && !p.m.playing.Get() && p.m.hasEntity.Get()
}

func moveTo(entity string, position api.Vec2) scene.Edit {
	v, err := value.Of(position)
	if err != nil {
		panic(err) // only for types that cannot be a value
	}
	return scene.SetField{Entity: entity, Component: scene.TransformIndex, Field: "Position", Value: v}
}

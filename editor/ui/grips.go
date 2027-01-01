package ui

import (
	"image/color"
	"math"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// gripped is a surface with pictures, and with grips around what is selected in them.
// Apart from what the mutex of pictures guards, it belongs to the UI thread.
type gripped struct {
	pictures

	gizmos func(at *protocol.Placement) []gizmo // of what is selected, which is at a place
	// tools returns what the open tools of the game show here. Call it with mu held.
	tools func() []toolView
	// surface finds the places of the tools at points on the game's screen, now or later.
	// It can go through what is selected, which the user drags.
	surface func(at []api.Vec2, through bool, found func(places []api.Vec3))
	drawing drawing

	paintedLook int // which look of the tools is on the screen

	shown placedPicture
	stale bool // something of the surface's own has changed

	hovered   *grip     // what the pointer would grab
	hoveredAt api.Vec2  // where the pointer was then, in the surface
	held      *gripDrag // nil unless the user drags a grip
}

// selectedGrips returns all grips of what is selected. Call it with mu held.
func (p *gripped) selectedGrips() (all []grip) {
	if p.newest == nil || p.shown.scale == 0 {
		return nil
	}
	shown := p.toolGizmos()
	if _, draws := p.drawn(); !draws { // or they would be in the way of that
		shown = append(p.gizmos(p.newest.Selected), shown...)
	}
	for _, g := range shown {
		if p.held != nil && p.held.id == g.id {
			g.value = p.held.now
			if g.kind == gizmoPlace {
				g.at = p.held.at // what the drag changes can turn its plane
			}
		}
		if at := p.placeOf(g); at != nil {
			all = append(all, g.grips(at, p.shown)...)
		}
	}
	return all
}

// placeOf returns what a gizmo is relative to, or nil if nothing is. Call it with mu held.
func (p *gripped) placeOf(g gizmo) *protocol.Placement {
	if g.at != nil {
		return g.at
	}
	return p.newest.Selected
}

// gripAt returns the closest grip to a place in the surface, if one is close enough.
func (p *gripped) gripAt(at api.Vec2) (found *grip) {
	p.mu.Lock()
	defer p.mu.Unlock()
	best := float64(lineSlack)
	for _, g := range p.selectedGrips() {
		if g.still || g.faint {
			continue
		}
		if away := g.away(at); away < best {
			best, found = away, &g
		}
	}
	return found
}

// hover shows what the pointer would grab.
func (p *gripped) hover(at api.Vec2) {
	was := p.hovered
	p.hovered, p.hoveredAt = p.gripAt(at), at
	if p.hovered != nil || was != nil {
		p.stale = true
	}
}

func (p *gripped) leave() {
	p.stale = p.stale || p.hovered != nil
	p.hovered = nil
}

// grab starts to drag what is under the pointer. It returns false if that is no grip.
func (p *gripped) grab(in, at api.Vec2) bool {
	found := p.gripAt(in)
	if found == nil || found.change == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.held = &gripDrag{grip: *found, at: p.placeOf(found.gizmo), from: at, now: found.value, followed: p.m.playing.Get()}
	return true
}

// pull shows the value for where the pointer is now.
func (p *gripped) pull(in, at api.Vec2) {
	d := p.held
	p.hoveredAt, p.stale = in, true
	if p.outdated() {
		p.putBack()
		return
	}
	if !d.moved && distance(at, d.from)*p.shown.scale < clickSlack {
		return
	}
	d.moved = true
	if d.kind == gizmoOver {
		d.next = &at
		p.followSurface(d)
		return
	}
	place := d.at
	if d.followed {
		p.mu.Lock()
		if p.newest != nil && p.newest.Selected != nil && p.newest.Selected.Entity == d.at.Entity {
			place = p.newest.Selected
		}
		p.mu.Unlock()
	}
	from := d.from
	if place != d.at {
		// What was grabbed has moved along.
		grabbed, _ := d.at.Offset(d.from)
		from = place.Beside(grabbed)
	}
	if v, ok := d.dragged(place, from, at, p.shown.scale); ok && format(v) != format(d.now) {
		d.now = v
		if d.preview != nil {
			d.preview(v)
		}
	}
}

// outdated says if the value has changed in another way since the drag began. One that
// echoes changes all the time, so there it is always false.
func (p *gripped) outdated() bool {
	d := p.held
	if d.echoes {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.newest == nil {
		return true
	}
	return !slices.ContainsFunc(p.gizmos(p.newest.Selected), func(g gizmo) bool {
		return g.id == d.id && format(g.value) == format(d.value)
	})
}

// letGo makes one edit of the drag. It returns false if there was none: then it was a
// click on what is below.
func (p *gripped) letGo() bool {
	d := p.held
	outdated := p.outdated()
	p.held = nil
	if d.asked {
		d.done = true // followSurface does the rest
		return true
	}
	p.finish(d, outdated)
	return d.moved
}

// finish stores what a drag has changed.
func (p *gripped) finish(d *gripDrag, outdated bool) {
	if d.moved && !outdated && format(d.now) != format(d.value) {
		d.change(d.now)
	} else if d.moved && d.putBack != nil {
		d.putBack()
	}
	if !d.moved && d.click != nil {
		d.click()
	}
}

// followSurface moves a gizmoOver to what is under the pointer. Only the game knows that, so the
// answer can come after the button is up.
func (p *gripped) followSurface(d *gripDrag) {
	if d.asked || d.next == nil {
		return
	}
	at := *d.next
	d.asked, d.next = true, nil
	p.surface([]api.Vec2{at}, true, func(places []api.Vec3) {
		d.asked = false
		if p.held != d && !d.done {
			return // it was put back
		}
		if len(places) > 0 {
			if v := valueOf(p.rounded(*d.space, places)[0]); format(v) != format(d.now) {
				d.now, p.stale = v, true
				if d.next == nil && !d.done {
					d.preview(v)
				}
			}
		}
		p.followSurface(d)
		if d.done && !d.asked {
			p.finish(d, false)
		}
	})
}

// putBack ends a drag without an edit. It returns false if there is none.
func (p *gripped) putBack() bool {
	d := p.held
	p.held = nil
	if d == nil {
		return false
	}
	p.stale = true
	switch {
	case d.putBack != nil:
		d.putBack()
	case d.preview != nil && format(d.now) != format(d.value):
		d.preview(d.value)
	}
	return true
}

// paintGrips draws the grips, and the name and value of the one that the user is at.
// Call it with mu held.
func (p *gripped) paintGrips(r *fluidui.Renderer, panel fluidui.Rect) {
	active := p.hovered
	if p.held != nil {
		active = &p.held.grip
	}
	for _, g := range p.selectedGrips() {
		opacity := 1.0
		if g.faint {
			opacity = faintly
		}
		r.WithOpacity(opacity, func() { p.paintGrip(r, panel, g, g.is(active)) })
	}
	if active != nil && (active.turns || active.kind == gizmoRotate || active.kind == gizmoTurn3D) {
		from := p.shown.toScreen(p.hoveredAt.X, p.hoveredAt.Y)
		if p.held != nil {
			from = p.held.from
		}
		p.paintDial(r, panel, active, from)
	}
	if active != nil {
		v := active.value
		if p.held != nil {
			v = p.held.now
		}
		if active.turns {
			v = active.turnedTo(v)
		}
		paintLabel(r, panel, p.hoveredAt, active.name+" "+format(v))
	}
}

// paintGrip draws one, larger while the user is at it. Call it with mu held.
func (p *gripped) paintGrip(r *fluidui.Renderer, panel fluidui.Rect, g grip, active bool) {
	at := func(v api.Vec2) [2]float64 { return [2]float64{panel.X + v.X, panel.Y + v.Y} }
	ink, width := color.Color(r.Theme.Chart[1]), 1.5
	if g.ofEntity() {
		ink = r.Theme.Ring
	}
	if g.kind == gizmoMove3D && g.part != (api.Vec3{}) {
		ink, width = inkOf(g.part), width+1
	}
	if g.kind == gizmoAlong {
		width++
	}
	if active {
		width = 3
	}
	if len(g.line) > 1 {
		var line [][2]float64
		for _, v := range g.line {
			line = append(line, at(v))
		}
		for _, part := range within(panel, line) {
			if g.unset {
				r.StrokeDashed(part, width, ink, []float64{4, 4}, 0)
			} else {
				r.Stroke(part, width, ink)
			}
		}
		return
	}
	if g.kind == api.GizmoBox && !active {
		return // the corner of two lines is enough
	}
	on, size, radius := at(g.line[0]), gripSize+(width-1.5)/2, 1.0
	if g.kind == gizmoMove3D || g.kind == gizmoMove {
		size += 1.5 // it is the one to use most
	}
	if g.kind == gizmoRotate || g.kind == api.GizmoPoint || g.kind == gizmoPlace || g.kind == gizmoOver {
		size, radius = size+0.5, size+0.5
	}
	if g.corner {
		radius = 1
	}
	if g.kind == api.GizmoPoint {
		x, y := p.shown.fromScreen(p.placeOf(g.gizmo).Beside(api.Vec2{}))
		for _, part := range within(panel, [][2]float64{at(api.Vec2{X: x, Y: y}), on}) {
			r.StrokeDashed(part, 1, ink, []float64{3, 3}, 0)
		}
	}
	box := fluidui.Rect{X: on[0] - size, Y: on[1] - size, W: 2 * size, H: 2 * size}
	inside := r.Theme.Background
	if g.chosen {
		inside = r.Theme.Chart[1]
	}
	r.Fill(box, radius, inside)
	r.Border(box, radius, 1.5, ink)
}

// within returns the parts of a line that are in a panel or close to it. FluidUI makes
// every dash of a line, so one to a place far away would take forever.
func within(panel fluidui.Rect, line [][2]float64) (parts [][][2]float64) {
	const around = 20
	least, most := [2]float64{panel.X - around, panel.Y - around}, [2]float64{panel.X + panel.W + around, panel.Y + panel.H + around}
	goesOn := false // the last part ends where the next segment begins
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		from, to := 0., 1. // how far along the segment it is inside
		for axis := range 2 {
			step := b[axis] - a[axis]
			enter, leave := (least[axis]-a[axis])/step, (most[axis]-a[axis])/step
			switch {
			case step == 0 && (a[axis] < least[axis] || a[axis] > most[axis]):
				to = -1
			case step == 0:
			default:
				from, to = max(from, min(enter, leave)), min(to, max(enter, leave))
			}
		}
		if !(from < to) { // so that it is true for no number as well
			goesOn = false
			continue
		}
		along := func(t float64) [2]float64 { return [2]float64{a[0] + t*(b[0]-a[0]), a[1] + t*(b[1]-a[1])} }
		start, end := a, b
		if from > 0 {
			start = along(from)
		}
		if to < 1 {
			end = along(to)
		}
		if !goesOn || from > 0 {
			parts = append(parts, [][2]float64{start})
		}
		last := len(parts) - 1
		parts[last] = append(parts[last], end)
		goesOn = to == 1
	}
	return parts
}

// paintLabel draws a text next to a place in a panel, such as where the pointer is.
func paintLabel(r *fluidui.Renderer, panel fluidui.Rect, at api.Vec2, text string) {
	const size, weight, height = 11, 500, 20
	width, _ := r.Measure(text, size, weight)
	width += 12
	box := fluidui.Rect{
		X: panel.X + max(0, min(at.X+14, panel.W-width)),
		Y: panel.Y + max(0, min(at.Y+14, panel.H-height)),
		W: math.Ceil(width), H: height,
	}
	r.Fill(box, 4, r.Theme.Popover)
	r.Border(box, 4, 1, r.Theme.Border)
	r.Text(fluidui.Rect{X: box.X, Y: box.Y, W: box.W, H: box.H}, text, size, weight, r.Theme.PopoverForeground, true)
}

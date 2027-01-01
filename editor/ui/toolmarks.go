package ui

import (
	"image/color"
	"math"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// This file is what the open tools of the game show in a surface: that of the scene for the tool
// of a script, and that of the preview for one of data.

const (
	toolDot  = 1.75 // half the size of a dot of a tool
	toolSpot = 5    // the same for a spot
	// spotSlack is how far from a spot the pointer can be to be on it, in points.
	spotSlack = 9
	// strokeStep is how far apart the points of a stroke are, in points of the surface, and
	// mostSteps how many there can be between two moves of the pointer.
	strokeStep, mostSteps = 3, 100
)

// toolSpace is where the places of a tool are on the game's screen.
type toolSpace struct {
	flat  scene.Matrix
	world *scene.Matrix3D // nil in 2D
}

func (s toolSpace) see(place api.Vec3) (api.Vec2, bool) {
	if s.world != nil {
		return s.world.See(place)
	}
	return s.flat.Apply(api.Vec2{X: place.X, Y: place.Y}), true
}

// rightAndUp returns where those are for the user.
func (s toolSpace) rightAndUp() (right, up api.Vec3) {
	if s.world != nil {
		return s.world.RightAndUp()
	}
	return api.Vec3{X: 1}, api.Vec3{Y: -1}
}

// placed returns marks as they are in the world for the view that there is now: planes that face
// the user are turned to them, and lines on a plane have their places.
func (s toolSpace) placed(marks []api.ToolMark) []api.ToolMark {
	right, up := s.rightAndUp()
	all := slices.Clone(marks)
	for i, mark := range all {
		if mark.Plane == nil {
			continue
		}
		plane := mark.Plane.Seen(right, up)
		all[i].Plane = &plane
		if mark.Kind != api.ToolLine {
			continue
		}
		all[i].Plane, all[i].Points = nil, make([]api.Vec3, len(mark.Points))
		for j, at := range mark.Points {
			all[i].Points[j] = plane.At(at.X, at.Y)
		}
	}
	return all
}

// canDragOn says if the user sees enough of a plane to drag something on it, as for the ground.
func (s toolSpace) canDragOn(p api.Plane, place api.Vec3) bool {
	return s.world == nil || s.world.Facing(scene.Plane(p.Middle, p.X, p.Y), place) >= flattest
}

// on returns a placement whose offsets are X and Y on a plane.
func (s toolSpace) on(p api.Plane) *protocol.Placement {
	if s.world != nil {
		return &protocol.Placement{Outline: &scene.Outline{Seen: true, Beside: s.world.Mul(scene.Plane(p.Middle, p.X, p.Y)).Flat()}}
	}
	return &protocol.Placement{Transform: scene.NewTransform(), Parent: s.flat.Mul(scene.Matrix{A: p.X.X, B: p.X.Y, C: p.Y.X, D: p.Y.Y, X: p.Middle.X, Y: p.Middle.Y})}
}

// at returns the placement of something that has arrows. In 2D, the world is flat.
func (s toolSpace) at(place api.Vec3) *protocol.Placement {
	world := scene.Unmoved().Before(s.flat)
	if s.world != nil {
		world = *s.world
	}
	t := scene.Transform3D{Position: place, Scale: api.Vec3{X: 1, Y: 1, Z: 1}}
	return &protocol.Placement{Outline: &scene.Outline{
		Seen: true, Beside: world.Mul(scene.Ground(0)).Flat(),
		Frame: &scene.Frame{Transform: t, Parent: world, Own: world.Mul(scene.MoveTo(place))},
	}}
}

// toolView is what an open tool shows.
type toolView struct {
	toolSpace
	box      *toolbox
	marks    []api.ToolMark // in the world, see placed
	stroke   bool           // it wants what the pointer draws
	brush    float64        // see api.ToolAnswer
	selected []api.MarkName
	sections
}

// toolsOf returns what the open tools for a place show there.
func (m *workbench) toolsOf(at session.Place, in toolSpace) (all []toolView) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if whyReadOnly(m.tableNamed(at.Table), at.Key) != "" {
		return nil
	}
	for _, box := range m.tools.open {
		if of := box.of; of.at.Table == at.Table && of.at.Key == at.Key && of.at.Entity == at.Entity && of.call.Tool == box.asked.call.Tool {
			all = append(all, toolView{toolSpace: in, box: box, marks: in.placed(box.look.Marks), stroke: box.look.Stroke, brush: box.look.Brush, selected: box.selected, sections: box.sections()})
		}
	}
	return all
}

// toolsNow returns what the tools of the selected script show. Call it with mu held.
func (p *scenePanel) toolsNow() []toolView {
	if p.newest == nil || p.newest.Selected == nil || !p.canMove() {
		return nil
	}
	at := p.newest.Selected
	in := toolSpace{}
	switch {
	case at.Outline == nil:
		in.flat = at.Inside()
	case at.Outline.Frame == nil:
		return nil
	default:
		in.world = &at.Outline.Frame.Own
	}
	return p.m.toolsOf(session.Place{Entity: at.Entity}, in)
}

// space returns where the places of the tools of the entry are. Call it with mu held.
func (p *previewPanel) space() (in toolSpace, ok bool) {
	if p.newest == nil || p.taken != p.wanted || !p.m.running.Get() || p.newest.World == nil && p.newest.Selected == nil {
		return in, false
	}
	if in.world = p.newest.World; in.world == nil {
		middle := p.newest.Selected.Transform.Position
		in.flat = p.newest.Selected.Parent.Mul(scene.Matrix{A: 1, D: 1, X: middle.X, Y: middle.Y})
	}
	return in, true
}

// toolsNow returns what the tools of the entry show. Call it with mu held.
func (p *previewPanel) toolsNow() []toolView {
	in, ok := p.space()
	if !ok {
		return nil
	}
	return p.m.toolsOf(p.wanted, in)
}

// markOf is a mark of an open tool.
type markOf struct {
	box  *toolbox
	id   api.ControlID
	name api.MarkName // of a handle and a spot
}

// toolGizmos returns one for each handle of the tools. Call it with mu held.
func (p *gripped) toolGizmos() (all []gizmo) {
	for _, v := range p.tools() {
		for _, mark := range v.marks {
			if mark.Kind != api.ToolHandle || len(mark.Points) != 1 {
				continue
			}
			at := mark.Points[0]
			g := gizmo{id: "tool/" + elementID(v.box.name.String()) + "/" + elementID(mark.ID), mark: markOf{v.box, mark.ID, mark.Name}, name: mark.Label, chosen: slices.Contains(v.selected, mark.Name), corner: mark.Square, turns: mark.Turns, echoes: true, faint: v.isFaint(mark.ID)}
			place := vector3Of
			switch {
			case mark.Along:
				g.kind, g.value, g.at, g.way = gizmoAlong, valueOf(at.X), v.at(placeOfMark(mark)), mark.Plane.X
				place = func(v api.Value) api.Vec3 { return api.Vec3{X: v.Float} }
			case mark.Plane != nil && !v.canDragOn(*mark.Plane, placeOfMark(mark)):
				continue
			case mark.Plane != nil:
				g.kind, g.value, g.at = gizmoPlace, valueOf(api.Vec2{X: at.X, Y: at.Y}), v.on(*mark.Plane)
				place = func(v api.Value) api.Vec3 { to := vectorOf(v); return api.Vec3{X: to.X, Y: to.Y} }
			case v.world != nil && mark.Over:
				g.kind, g.value, g.at, g.space = gizmoOver, valueOf(at), v.at(at), &v.toolSpace
			case v.world != nil:
				g.kind, g.value, g.at = gizmoMove3D, valueOf(at), v.at(at)
			default:
				continue // a place in the 3D world is nowhere in 2D
			}
			drag := func(try bool) func(api.Value) {
				return func(to api.Value) {
					moved := mark
					moved.Points = []api.Vec3{place(to)}
					by := placeOfMark(moved).Sub(placeOfMark(mark))
					right, up := v.rightAndUp()
					p.m.actTool(v.box, api.ToolAct{Kind: api.ToolDrag, ID: mark.ID, Places: moved.Points, By: by, Right: right, Up: up}, try)
				}
			}
			g.preview, g.change, g.putBack = drag(true), drag(false), func() { p.m.putBackTool(v.box) }
			all = append(all, g)
		}
	}
	return all
}

// chooseMark selects the handle that was grabbed, or nothing. One of several that are selected
// stays with them, because they all go where it goes. After a click, it is the only one.
func (p *gripped) chooseMark() {
	adds := p.drawing.adds
	if p.held == nil || p.held.mark.box == nil {
		if !adds {
			p.m.selectMark(markOf{}, false)
		}
		return
	}
	mark := p.held.mark
	p.m.mu.Lock()
	already := slices.Contains(mark.box.selected, mark.name)
	p.m.mu.Unlock()
	if already {
		p.held.click = func() { p.m.selectMark(mark, adds) }
		return
	}
	p.m.selectMark(mark, adds)
}

// selectMark selects a mark, or nothing without one. If it adds, what is selected already stays,
// and only the mark itself goes if it was among that.
func (m *workbench) selectMark(mark markOf, adds bool) {
	if adds && mark.box == nil {
		return
	}
	m.chooseMarks(func(box *toolbox) []api.MarkName {
		at := slices.Index(box.selected, mark.name)
		switch {
		case box != mark.box && adds:
			return box.selected
		case box != mark.box:
			return nil
		case !adds:
			return []api.MarkName{mark.name}
		case at >= 0:
			return slices.Delete(slices.Clone(box.selected), at, at+1)
		}
		return append(slices.Clone(box.selected), mark.name)
	})
}

// chooseMarks is choose for what the user does on the surface. Rows without a mark there stay
// selected. Say the handles shape the selected row of a list: otherwise, taking one of them would
// select another row. A row with a mark of the same name is selected with that mark. A name with
// neither is of something that is gone, and does not stay.
func (m *workbench) chooseMarks(selected func(*toolbox) []api.MarkName) {
	m.choose(func(box *toolbox) (now []api.MarkName) {
		for _, c := range box.look.Controls {
			drawn := slices.ContainsFunc(box.look.Marks, func(m api.ToolMark) bool { return m.Name == c.Name })
			if c.Kind == api.ToolRow && !drawn && slices.Contains(box.selected, c.Name) {
				now = append(now, c.Name)
			}
		}
		for _, name := range selected(box) {
			if !slices.Contains(now, name) {
				now = append(now, name)
			}
		}
		return now
	})
}

// choose gives every open tool another selection.
func (m *workbench) choose(selected func(*toolbox) []api.MarkName) {
	m.mu.Lock()
	changed := false
	for _, box := range m.tools.open {
		now := selected(box)
		changed = changed || !slices.Equal(box.selected, now)
		box.selected = now
	}
	if changed {
		m.tools.looks++
	}
	m.mu.Unlock()
	if changed {
		m.shownEntry.stale = true // it can show what is selected
		m.refresh()
	}
}

// selectedIn returns what is selected with the tools for an entry: with those of the window
// itself, or else with the one that is open. Call it with mu held.
func (b *toolboxes) selectedIn(at session.Place) []api.MarkName {
	for _, box := range b.open {
		if of := box.asked.at; of.Place == at && !of.Field.IsSet() {
			return box.selected
		}
	}
	return nil
}

// deleteMarks lets the tools delete their selected handles with the key for that. It returns
// false if there are none. The names stay selected, so undo brings back all of it.
func (p *gripped) deleteMarks(key fluidui.Key, modifiers fluidui.Modifiers) (some bool) {
	if keys, ok := p.m.shortcutOf(key, modifiers); !ok || keys != deleteVerb.keys || p.held != nil {
		return false
	}
	own := p.m.menuItemsIn(ownMenu)
	if at := slices.IndexFunc(own, func(c command) bool { return c.label == api.DeleteCommand }); at >= 0 {
		p.m.perform(own[at], thing{})
		return true
	}
	p.mu.Lock()
	views := p.tools()
	p.mu.Unlock()
	for _, v := range views {
		if slices.ContainsFunc(v.marks, func(m api.ToolMark) bool { return m.Kind == api.ToolHandle && slices.Contains(v.selected, m.Name) }) {
			p.m.actTool(v.box, api.ToolAct{Kind: api.ToolDelete}, false)
			some = true
		}
	}
	return some
}

// lineAt finds the line of a tool at a place in the surface, and where on it that is.
func (p *gripped) lineAt(in api.Vec2) (line markOf, place api.Vec3, found bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	best := float64(lineSlack)
	for _, v := range p.tools() {
		for _, mark := range v.marks {
			if mark.Kind != api.ToolLine || v.isFaint(mark.ID) {
				continue
			}
			for i := 1; i < len(mark.Points); i++ {
				a, okA := p.inSurface(v.toolSpace, mark.Points[i-1])
				b, okB := p.inSurface(v.toolSpace, mark.Points[i])
				along, long := api.Vec2{X: b.X - a.X, Y: b.Y - a.Y}, distance(a, b)
				if !okA || !okB || long == 0 {
					continue
				}
				part := min(max(((in.X-a.X)*along.X+(in.Y-a.Y)*along.Y)/(long*long), 0), 1)
				if away := distance(in, api.Vec2{X: a.X + part*along.X, Y: a.Y + part*along.Y}); away < best {
					from, to := mark.Points[i-1], mark.Points[i]
					step := stepFor(to.Sub(from).Length() / long) // as for a handle, less than a pixel
					at := from.Mix(to, part)
					place = api.Vec3{X: roundTo(at.X, step), Y: roundTo(at.Y, step), Z: roundTo(at.Z, step)}
					best, line, found = away, markOf{box: v.box, id: mark.ID}, true
				}
			}
		}
	}
	return line, place, found
}

func (p *gripped) inSurface(v toolSpace, place api.Vec3) (api.Vec2, bool) {
	at, ok := v.see(place)
	x, y := p.shown.fromScreen(at)
	return api.Vec2{X: x, Y: y}, ok
}

// pressLine is for pressing the button on a line of a tool, which hears of it if it was the
// second time. It returns false if there is no line.
func (p *gripped) pressLine(in api.Vec2, double bool) bool {
	line, place, found := p.lineAt(in)
	if found && double {
		p.m.actTool(line.box, api.ToolAct{Kind: api.ToolClick, ID: line.id, Places: []api.Vec3{place}}, false)
	}
	return found
}

// paintMarks draws the lines, spots and dots of the tools, and the circle of a brush. Call it with mu held.
func (p *gripped) paintMarks(r *fluidui.Renderer, panel fluidui.Rect) {
	for _, v := range p.tools() {
		p.paintTool(r, panel, v)
	}
}

func (p *gripped) paintTool(r *fluidui.Renderer, panel fluidui.Rect, v toolView) {
	line := func(points []api.Vec3, ink color.Color, wide float64) {
		var part [][2]float64
		end := func() {
			for _, seen := range within(panel, part) {
				r.Stroke(seen, wide, ink)
			}
			part = nil
		}
		for _, place := range points {
			if at, ok := p.inSurface(v.toolSpace, place); ok {
				part = append(part, [2]float64{panel.X + at.X, panel.Y + at.Y})
			} else {
				end()
			}
		}
		end()
	}
	dots := func(places []api.Vec3) {
		for _, place := range places {
			if at, ok := p.inSurface(v.toolSpace, place); ok && !math.IsNaN(at.X+at.Y) {
				r.Fill(fluidui.Rect{X: panel.X + at.X - toolDot, Y: panel.Y + at.Y - toolDot, W: 2 * toolDot, H: 2 * toolDot}, toolDot, r.Theme.Foreground)
			}
		}
	}
	spot := func(place api.Vec3, chosen bool) {
		if at, ok := p.inSurface(v.toolSpace, place); ok {
			box := fluidui.Rect{X: panel.X + at.X - toolSpot, Y: panel.Y + at.Y - toolSpot, W: 2 * toolSpot, H: 2 * toolSpot}
			inside := r.Theme.Background
			if chosen {
				inside = r.Theme.Chart[1]
			}
			r.Fill(box, toolSpot, inside)
			r.Border(box, toolSpot, 1.5, r.Theme.Chart[1])
		}
	}
	for _, mark := range v.marks {
		opacity := 1.0
		if v.isFaint(mark.ID) {
			opacity = faintly
		}
		r.WithOpacity(opacity, func() {
			switch mark.Kind {
			case api.ToolSpot:
				if len(mark.Points) == 1 {
					spot(mark.Points[0], slices.Contains(v.selected, mark.Name))
				}
			case api.ToolLine:
				line(mark.Points, r.Theme.Chart[1], 1.5)
			case api.ToolDots:
				dots(mark.Points)
			default:
			}
		})
	}
	if v.brush == 0 {
		return
	}
	if middle := p.drawing.at; middle != nil {
		const points = 48
		var ring []api.Vec3
		for i := range points + 1 {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / points)
			way := api.Vec3{X: cos, Y: sin}
			if v.world != nil {
				way = api.Vec3{X: cos, Z: sin}
			}
			ring = append(ring, middle.Add(way.Mul(v.brush/2)))
		}
		line(ring, r.Theme.Ring, 1.5)
	}
}

// drawing is what the user draws for a tool.
type drawing struct {
	at     *api.Vec3   // where the pointer is, or nil if nothing is there
	points []api.Vec2  // on the game's screen, that there are no places for yet
	asked  bool        // the places of others are on their way
	last   api.Vec2    // where the pointer was, on the game's screen
	stroke *toolStroke // nil unless the button is down, or its last places are on their way
	box    *boxDrag    // the same while the user draws a box around what to select
	adds   bool        // Shift was down at the press, so it does not end what is selected
}

// toolStroke is what the pointer has drawn since the press.
type toolStroke struct {
	box       *toolbox
	from      api.Vec2 // where that was, in the surface
	mark      markOf   // the handle or the spot there
	line      bool     // there is a line
	moved     bool     // it is more than a click
	places    []api.Vec3
	begin, to api.MarkName // what is under the first and the last place
	done      bool         // the button is up
}

// drawn returns the tool that the pointer draws for, if there is one. The one that the user has
// opened comes before the one that stays. Call it with mu held.
func (p *gripped) drawn() (toolView, bool) {
	views := p.tools()
	for _, v := range slices.Backward(views) {
		if v.stroke {
			return v, true
		}
	}
	return toolView{}, false
}

// draws says if the pointer draws for a tool where there is no handle.
func (p *gripped) draws() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.drawn()
	return ok
}

// draw handles the pointer while a tool wants what is drawn. in is on the surface, and at the
// same on the game's screen. A click is a stroke with one place, unless it is on something that
// can be selected.
func (p *gripped) draw(phase surfacePhase, in, at api.Vec2) {
	d := &p.drawing
	switch s := d.stroke; {
	case phase == pointerDown && s == nil:
		p.mu.Lock()
		v, _ := p.drawn()
		p.mu.Unlock()
		_, _, line := p.lineAt(in)
		mark := p.spotAt(in)
		d.stroke, d.points = &toolStroke{box: v.box, from: in, mark: mark, line: line && !mark.name.IsSet(), begin: mark.name, to: mark.name}, []api.Vec2{at}
	case s != nil && !s.done:
		if !s.moved && distance(in, s.from) < clickSlack {
			if phase != pointerUp {
				return
			}
			d.stroke = nil
			if s.line {
				d.points = nil
				return // the second click is the one that counts
			}
			p.m.selectMark(s.mark, d.adds)
			if s.begin.IsSet() {
				d.points = nil
				return
			}
			d.stroke = s
		} else {
			// A fast pointer skips some.
			steps := min(max(1, math.Ceil(distance(d.last, at)*p.shown.scale/strokeStep)), mostSteps)
			for i := 1.; i <= steps; i++ {
				d.points = append(d.points, d.last.Mix(at, i/steps))
			}
			s.to = p.spotAt(in).name
			s.moved = true
		}
		s.done = phase == pointerUp
	case s == nil:
		d.points = []api.Vec2{at} // only the newest counts
	}
	d.last = at
	p.findPlaces()
}

// canSelect says if a mark is a handle or a spot that the user can select now.
func (v toolView) canSelect(mark api.ToolMark) bool {
	return (mark.Kind == api.ToolSpot || mark.Kind == api.ToolHandle) && len(mark.Points) == 1 && !v.isFaint(mark.ID)
}

// spotAt finds the handle or the spot of a tool at a place in the surface.
func (p *gripped) spotAt(in api.Vec2) (found markOf) {
	p.mu.Lock()
	defer p.mu.Unlock()
	best := float64(spotSlack)
	for _, v := range p.tools() {
		for _, mark := range v.marks {
			if !v.canSelect(mark) {
				continue
			}
			if at, ok := p.inSurface(v.toolSpace, placeOfMark(mark)); ok && distance(in, at) < best {
				best, found = distance(in, at), markOf{v.box, mark.ID, mark.Name}
			}
		}
	}
	return found
}

// boxDrag is a box that the user draws around what to select.
type boxDrag struct {
	from, to api.Vec2 // in the surface
	mark     markOf   // what is under the press
	line     bool     // there is a line
	moved    bool     // it is more than a click
}

// selectWith handles the pointer where a drag draws a box to select with.
func (p *gripped) selectWith(phase surfacePhase, in api.Vec2) {
	d := &p.drawing
	switch b := d.box; {
	case phase == pointerDown:
		mark := p.spotAt(in)
		_, _, line := p.lineAt(in)
		d.box = &boxDrag{from: in, to: in, mark: mark, line: line && !mark.name.IsSet()}
	case b == nil:
		p.hover(in)
	default:
		b.to, b.moved, p.stale = in, b.moved || distance(in, b.from) >= clickSlack, true
		if phase != pointerUp {
			return
		}
		d.box = nil
		switch {
		case b.moved:
			p.selectIn(boundsOf([]api.Vec2{b.from, b.to}))
		case !b.line:
			p.m.selectMark(b.mark, d.adds)
		}
	}
}

// selectIn selects all handles and spots in an area of the surface.
func (p *gripped) selectIn(area scene.Rect) {
	p.mu.Lock()
	inside := map[*toolbox][]api.MarkName{}
	for _, v := range p.tools() {
		for _, mark := range v.marks {
			if !v.canSelect(mark) {
				continue
			}
			if at, ok := p.inSurface(v.toolSpace, placeOfMark(mark)); ok && at.X >= area.Min.X && at.X <= area.Max.X && at.Y >= area.Min.Y && at.Y <= area.Max.Y {
				inside[v.box] = append(inside[v.box], mark.Name)
			}
		}
	}
	p.mu.Unlock()
	p.m.chooseMarks(func(box *toolbox) (now []api.MarkName) {
		if p.drawing.adds {
			now = slices.Clone(box.selected)
		}
		for _, name := range inside[box] {
			if !slices.Contains(now, name) { // a mode and a panel can both show it
				now = append(now, name)
			}
		}
		return now
	})
}

func (p *gripped) dropBox() bool {
	was := p.drawing.box != nil
	p.drawing.box, p.stale = nil, p.stale || was
	return was
}

// paintBox draws the box. Call it with mu held.
func (p *gripped) paintBox(r *fluidui.Renderer, panel fluidui.Rect) {
	b := p.drawing.box
	if b == nil || !b.moved {
		return
	}
	area := boundsOf([]api.Vec2{b.from, b.to})
	box := fluidui.Rect{X: panel.X + area.Min.X, Y: panel.Y + area.Min.Y, W: area.Max.X - area.Min.X, H: area.Max.Y - area.Min.Y}
	r.WithOpacity(0.15, func() { r.Fill(box, 0, r.Theme.Ring) })
	r.Border(box, 0, 1, r.Theme.Ring)
}

// placeOfMark returns where a handle or a spot is.
func placeOfMark(mark api.ToolMark) api.Vec3 {
	if at := mark.Points[0]; mark.Plane != nil {
		return mark.Plane.At(at.X, at.Y)
	}
	return mark.Points[0]
}

// findPlaces asks where the points are, and tells the tool about the stroke that they are in.
func (p *gripped) findPlaces() {
	d := &p.drawing
	if d.asked {
		return
	}
	if len(d.points) == 0 {
		if s := d.stroke; s != nil && s.done {
			d.stroke = nil
			p.tellStroke(s)
		}
		return
	}
	points, stroke := d.points, d.stroke
	d.points, d.asked = nil, true
	p.surface(points, false, func(places []api.Vec3) {
		d.asked, d.at, p.stale = false, nil, true
		if len(places) > 0 {
			d.at = &places[len(places)-1]
		}
		if stroke != nil && stroke == d.stroke {
			stroke.places = append(stroke.places, p.roundedPlaces(places)...)
			if stroke.moved && !stroke.done {
				p.tellStroke(stroke)
			}
		}
		p.findPlaces()
	})
}

// roundedPlaces is rounded for the tool that the pointer draws for.
func (p *gripped) roundedPlaces(places []api.Vec3) []api.Vec3 {
	p.mu.Lock()
	v, ok := p.drawn()
	p.mu.Unlock()
	if !ok {
		return places
	}
	return p.rounded(v.toolSpace, places)
}

// rounded leaves out of places what nobody can see: less than a point of the surface, as for a
// handle. Files then have short numbers. In 3D it goes on a bit in the direction that the user looks
// in, so that a place on the side of a hill is on that hill, and not on what is beside it.
func (p *gripped) rounded(in toolSpace, places []api.Vec3) []api.Vec3 {
	p.mu.Lock()
	defer p.mu.Unlock()
	rounded := slices.Clone(places)
	for i, at := range rounded {
		here, ok := p.inSurface(in, at)
		most := 0.0 // how many points one unit is, in the direction where that is most
		for _, unit := range []api.Vec3{{X: 1}, {Y: 1}, {Z: 1}} {
			if there, seen := p.inSurface(in, at.Add(unit)); seen {
				most = max(most, distance(here, there))
			}
		}
		if !ok || most == 0 {
			continue
		}
		step := stepFor(1 / most)
		way := in.farther(at)
		rounded[i] = api.Vec3{X: roundTo(pastStep(at.X, way.X, step), step), Y: roundTo(at.Y, step), Z: roundTo(pastStep(at.Z, way.Z, step), step)}
	}
	return rounded
}

// farther returns where the user looks past a place, along the ground. It is zero in 2D, and for
// somebody who looks up.
func (s toolSpace) farther(at api.Vec3) api.Vec3 {
	if s.world == nil {
		return api.Vec3{}
	}
	on, ok := s.world.See(at)
	if !ok {
		return api.Vec3{}
	}
	_, below, ok := s.world.On(scene.Ground(at.Y-1), on)
	if !ok {
		return api.Vec3{}
	}
	return api.Vec3{X: below.X - at.X, Z: below.Z - at.Z}
}

// pastStep returns the next step from a number in a direction, which is not the one that it is on, but
// for its last digits.
func pastStep(v, way, step float64) float64 {
	const digits = 1e-3
	switch {
	case way > 1e-6:
		return math.Ceil(v/step+digits) * step
	case way < -1e-6:
		return math.Floor(v/step-digits) * step
	}
	return v
}

// tellStroke shows what a tool makes of the stroke so far, or lets it have all of it.
func (p *gripped) tellStroke(s *toolStroke) {
	switch {
	case len(s.places) > 0:
		act := api.ToolAct{Kind: api.ToolStroke, Places: slices.Clone(s.places), From: s.begin, To: s.to, GoesOn: !s.done}
		p.m.actTool(s.box, act, !s.done)
	case s.done:
		p.m.putBackTool(s.box) // it was nowhere
	}
}

// dropStroke ends a stroke without storing it. It returns false if there is none.
func (p *gripped) dropStroke() bool {
	s := p.drawing.stroke
	p.drawing.stroke, p.drawing.points = nil, nil
	if s == nil {
		return false
	}
	p.stale = true
	if s.moved {
		p.m.putBackTool(s.box)
	}
	return true
}

// dropGesture ends what the user does with the marks of a tool, because the tool or what it is
// for is not the same any more. It returns false if they do nothing.
func (p *gripped) dropGesture() bool {
	return p.dropStroke() || p.dropBox() || p.held != nil && p.held.putBack != nil && p.putBack()
}

// dropGestures is dropGesture for all surfaces of a window.
func (m *workbench) dropGestures() (dropped bool) {
	for _, p := range m.surfaces {
		dropped = p.dropGesture() || dropped
	}
	return dropped
}

// closeDrawing closes a tool that the user has opened to draw with. It returns false if there
// is none.
func (p *gripped) closeDrawing() bool {
	p.mu.Lock()
	v, ok := p.drawn()
	p.mu.Unlock()
	if !ok || v.box.stays {
		return false
	}
	p.m.closeTool()
	return true
}

// leaveTool hides the circle around the pointer.
func (p *gripped) leaveTool() {
	if p.drawing.at != nil && p.drawing.stroke == nil {
		p.drawing.at, p.drawing.points, p.stale = nil, nil, true
	}
}

// surfaceOf lets the game find the places at points of the scene.
func (p *scenePanel) surfaceOf(at []api.Vec2, _ bool, found func([]api.Vec3)) {
	ui := p.m.ui.Load()
	p.m.session().Touch(p.m.selected.Get(), at, func(places []api.Vec3) { ui.Post(func() { found(places) }) })
}

// surfaceOf finds the places at points of the preview. Only the game knows what is there in the 3D
// world.
func (p *previewPanel) surfaceOf(at []api.Vec2, through bool, found func([]api.Vec3)) {
	p.mu.Lock()
	v, ok := p.space()
	p.mu.Unlock()
	if ok && v.world != nil {
		ui := p.m.ui.Load()
		p.m.session().TouchPreview(at, through, func(places []api.Vec3) { ui.Post(func() { found(places) }) })
		return
	}
	var places []api.Vec3
	if back, some := v.flat.Inverse(); ok && some {
		for _, on := range at {
			flat := back.Apply(on)
			places = append(places, api.Vec3{X: flat.X, Y: flat.Y})
		}
	}
	found(places)
}

// marksChanged says if the tools show something else than when they were painted last.
func (p *gripped) marksChanged() bool {
	p.m.mu.Lock()
	defer p.m.mu.Unlock()
	return p.paintedLook != p.m.tools.looks
}

func (p *gripped) paintedMarks() {
	p.m.mu.Lock()
	defer p.m.mu.Unlock()
	p.paintedLook = p.m.tools.looks
}

// tellHandles lets the tools know where the handles of the preview are.
func (m *workbench) tellHandles(about protocol.PreviewPicture) {
	m.mu.Lock()
	in3D := about.First.World != nil
	same := m.tools.preview3D == in3D && slices.Equal(m.tools.handles, about.Handles)
	m.tools.handles, m.tools.preview3D = about.Handles, in3D
	uses := !same && slices.ContainsFunc(m.tools.open, func(box *toolbox) bool { return box.asked.at.Table.IsSet() || box.of.at.Table.IsSet() })
	m.mu.Unlock()
	if uses {
		m.refresh()
	}
}

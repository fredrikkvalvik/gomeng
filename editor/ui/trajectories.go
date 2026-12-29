package ui

import (
	"fmt"
	"math"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	wayStep  = 0.01 // how far apart the places are that its line goes through, as a part of it
	wayBeats = 20   // how many equal times there are between the dots on it
	wayDot   = 1.75 // half the size of a dot
)

// wayPoint is a point of a trajectory in the preview.
type wayPoint struct {
	field string
	at    int // its place in the Shape, or -1
}

var noWayPoint = wayPoint{at: -1}

// trajectoryOf reads a field of an entry. What does not fit is marked in the table.
func trajectoryOf(t session.Table, key, field string) (way api.Trajectory) {
	if at := entryIndex(t, key); at >= 0 {
		_ = value.Into(orStart(valueIn(t.Entries[at].Fields, field), valueIn(t.Fresh, field)), &way)
	}
	return way
}

// setTrajectory changes a field, or takes its value away if it is what it starts with.
func (m *model) setTrajectory(at session.Place, field string, way api.Trajectory) error {
	v := valueOf(way)
	var start api.Trajectory
	_ = value.Into(valueIn(m.tableNamed(at.Table).Fresh, field), &start)
	if format(v) == format(valueOf(start)) {
		v = api.Value{}
	}
	return m.setEntryField(at, field, v)
}

// setTrajectoryField changes a part of a trajectory. The value has no kind if that goes back
// to its beginning.
func (m *model) setTrajectoryField(at session.Place, field, part string, v api.Value) error {
	now := valueOf(trajectoryOf(m.tableNamed(at.Table), at.Key, field))
	now.Fields = withField(now.Fields, part, v)
	var way api.Trajectory
	if err := value.Into(now, &way); err != nil {
		return err
	}
	way.Pace = pinned(way.Pace)
	return m.setTrajectory(at, field, way)
}

// pinned makes a pace arrive: it begins with 0 and ends with 1.
func pinned(pace api.Curve) api.Curve {
	if len(pace) < 2 {
		return nil
	}
	pace = slices.Clone(pace)
	pace[0].Value, pace[len(pace)-1].Value = 0, 1
	return pace
}

// addTrajectory adds a row for the shape of a trajectory, and one for each other part.
func (f *form) addTrajectory(place string, t session.Table, known api.FieldShape, owner session.Place, v, start api.Value) {
	if f.folded {
		return
	}
	place += "/" + known.Name
	f.rows = append(f.rows, row{kind: trajectoryRow, key: place + "/shape", label: known.Name, owner: owner, readOnly: f.readOnly})
	now := orStart(v, start)
	for _, part := range t.Types.Structs[known.Shape.Struct].Fields {
		if part.Name == "Shape" {
			continue // it is drawn in the preview
		}
		f.add(rowSpec{
			key: place + "/" + part.Name, name: part.Name, kind: kindOfShape(part.Shape), inside: true, optional: true,
			value: valueIn(now.Fields, part.Name), start: api.Value{Kind: part.Shape.Kind}, limits: limitsOf("", part),
			change: func(v api.Value) error { return f.m.setTrajectoryField(owner, known.Name, part.Name, v) },
		})
	}
}

// trajectoryShapes are the ready-made ones.
var trajectoryShapes = []struct {
	name  string
	shape []api.TrajectoryPoint
}{
	{"Straight", nil},
	{"Arc", []api.TrajectoryPoint{{Along: 0.5, Arc: 0.3}}},
	{"Bounce", []api.TrajectoryPoint{{Along: 0.3, Arc: 0.3}, {Along: 0.6, Corner: true}, {Along: 0.8, Arc: 0.12}}},
	{"Swerve", []api.TrajectoryPoint{{Along: 0.25, Arc: 0.15}, {Along: 0.75, Arc: -0.15}}},
}

// trajectoryElement is the first row of a trajectory, with what can be done to its shape. The
// points themselves are in the preview.
func trajectoryElement(m *model, r row) fluidui.Element {
	parts := []fluidui.Element{fluidui.Text(r.label).Muted().Truncate().Grow(1)}
	if r.readOnly {
		return lineOf(r, parts...)
	}
	var options []fluidui.SelectOption
	for _, s := range trajectoryShapes {
		options = append(options, fluidui.SelectOption{Value: s.name, Label: s.name})
	}
	reshape := func(name string) {
		for _, s := range trajectoryShapes {
			if s.name == name {
				m.shownEntry.point.Set(noWayPoint)
				way := trajectoryOf(m.tableNamed(r.owner.Table), r.owner.Key, r.label)
				way.Shape = slices.Clone(s.shape)
				_ = m.setTrajectory(r.owner, r.label, way) // it shows the error
			}
		}
	}
	hasOne := fluidui.Computed(m.shownEntry.point, func(p wayPoint) bool { return p.at >= 0 && p.field == r.label })
	return lineOf(r, append(parts,
		fluidui.NewDropdownMenu("", fluidui.DropdownMenuProps{Variant: fluidui.Ghost, Options: options, OnAction: reshape}).
			ID(r.key+"/shapes").Icon("shapes").AccessibleName("Shapes for "+r.label).WithTooltip("Ready-made shapes").Size(40, rowHeight),
		iconButton(r.key+"/corner", "spline", "Smooth or corner", m.shownEntry.switchCorner).AccessibleName("Smooth or corner in "+r.label).BindEnabled(hasOne),
		iconButton(r.key+"/delete", "trash", "Delete the point", func() { m.shownEntry.deletePoint() }).AccessibleName("Delete the point of "+r.label).BindEnabled(hasOne),
	)...)
}

// shownWay is a trajectory as it is in a preview, between two places.
type shownWay struct {
	field     string
	way       api.Trajectory
	from, to  api.Vec3
	in3D      bool
	newest    *protocol.Picture
	placement *protocol.Placement // of the middle of the preview
}

// ways returns the trajectories of the entry, as they are in the data or, with tried, as the
// user drags them now. Call it with mu held.
func (p *previewPanel) ways(tried bool) (all []shownWay) {
	if p.newest == nil || p.taken != p.wanted || len(p.about.Between) != 2 {
		return nil
	}
	w := shownWay{newest: p.newest, placement: p.newest.Selected, in3D: p.newest.World != nil}
	if !w.in3D && w.placement == nil {
		return nil
	}
	for _, h := range p.about.Handles {
		if h.Name == p.about.Between[0] {
			w.from = h.Place
		}
		if h.Name == p.about.Between[1] {
			w.to = h.Place
		}
	}
	t := p.m.opened.Get()
	for _, known := range t.Fields {
		if !known.Shape.Trajectory {
			continue
		}
		w.field, w.way = known.Name, trajectoryOf(t, p.wanted.Key, known.Name)
		try, ok := p.try.(data.SetField)
		if tried && ok && try.Table == p.wanted.Table && try.Key == p.wanted.Key && try.Field == known.Name {
			w.way = api.Trajectory{}
			_ = value.Into(try.Value, &w.way) // the editor made it
		}
		all = append(all, w)
	}
	return all
}

// at returns the place after a part of the time, on the game's screen.
func (w shownWay) at(part float64) (api.Vec2, bool) {
	if w.in3D {
		return w.newest.World.See(w.way.At3D(part, w.from, w.to))
	}
	return w.placement.Beside(w.way.At(part, api.Vec2{X: w.from.X, Y: w.from.Y}, api.Vec2{X: w.to.X, Y: w.to.Y})), true
}

// across returns where an Arc of 1 goes.
func (w shownWay) across() api.Vec3 {
	if w.in3D {
		return w.way.Across3D(w.from, w.to)
	}
	arc := w.way.Across(api.Vec2{X: w.from.X, Y: w.from.Y}, api.Vec2{X: w.to.X, Y: w.to.Y})
	return api.Vec3{X: arc.X, Y: arc.Y}
}

// plane returns a placement in which X is Along and Y is Arc, so that a point of the shape is
// dragged like any other place.
func (w shownWay) plane() *protocol.Placement {
	along, arc := w.to.Sub(w.from), w.across()
	if w.in3D {
		m := scene.Matrix3D{{along.X, arc.X, 0, w.from.X}, {along.Y, arc.Y, 0, w.from.Y}, {along.Z, arc.Z, 0, w.from.Z}, {0, 0, 0, 1}}
		return &protocol.Placement{Outline: &scene.Outline{Seen: true, Beside: w.newest.World.Mul(m).Flat()}}
	}
	at, middle := *w.placement, w.placement.Transform.Position
	at.Transform.Position = api.Vec2{}
	at.Parent = at.Parent.Mul(scene.Matrix{A: along.X, B: along.Y, C: arc.X, D: arc.Y, X: middle.X + w.from.X, Y: middle.Y + w.from.Y})
	return &at
}

// wayGizmos returns one for each point. Call it with mu held.
func (p *previewPanel) wayGizmos() (all []gizmo) {
	owner := p.wanted
	for _, w := range p.ways(false) {
		plane := w.plane()
		for i, point := range w.way.Shape {
			g := gizmo{
				id: fmt.Sprintf("way/%s/%d", w.field, i), field: w.field, kind: gizmoPlace, at: plane,
				value: valueOf(api.Vec2{X: point.Along, Y: point.Arc}), chosen: p.point.Get() == wayPoint{w.field, i}, corner: point.Corner,
			}
			if p.m.opened.Get().ReadOnly == "" {
				g.change = func(v api.Value) {
					way, to := w.way.Clone(), vectorOf(v)
					way.Shape[i].Along, way.Shape[i].Arc = to.X, to.Y
					_ = p.m.setTrajectory(owner, w.field, way) // it shows the error
				}
				g.preview = func(v api.Value) { p.m.tryOut(func() { g.change(v) }) }
			}
			all = append(all, g)
		}
	}
	return all
}

// paintWays draws the trajectories, with a dot at equal times: they are far apart where it is
// fast. Call it with mu held.
func (p *previewPanel) paintWays(r *fluidui.Renderer, panel fluidui.Rect) {
	for _, w := range p.ways(true) {
		var line [][2]float64
		place := func(part float64) ([2]float64, bool) {
			at, ok := w.at(part)
			x, y := p.shown.fromScreen(at)
			return [2]float64{panel.X + x, panel.Y + y}, ok
		}
		straight := w
		straight.way.Pace = nil // so that the line is as fine where it is fast
		for part := 0.; part < 1+wayStep/2; part += wayStep {
			if at, ok := straight.at(part); ok {
				x, y := p.shown.fromScreen(at)
				line = append(line, [2]float64{panel.X + x, panel.Y + y})
			}
		}
		for _, part := range within(panel, line) {
			r.Stroke(part, 1.5, r.Theme.Chart[1])
		}
		for i := range wayBeats + 1 {
			if at, ok := place(float64(i) / wayBeats); ok && !math.IsNaN(at[0]+at[1]) {
				r.Fill(fluidui.Rect{X: at[0] - wayDot, Y: at[1] - wayDot, W: 2 * wayDot, H: 2 * wayDot}, wayDot, r.Theme.Foreground)
			}
		}
	}
}

// addPoint puts a point on the trajectory that is at a place in the surface, and selects it.
// It returns false if there is none.
func (p *previewPanel) addPoint(in api.Vec2) bool {
	p.mu.Lock()
	best, along := lineSlack+1., 0.
	var found *shownWay
	for _, w := range p.ways(false) {
		w.way = w.way.Clone()
		pace := w.way.Pace
		w.way.Pace = nil // then the time is how far along the way it is
		for part := 0.; part <= 1; part += wayStep / 2 {
			at, ok := w.at(part)
			x, y := p.shown.fromScreen(at)
			if away := distance(in, api.Vec2{X: x, Y: y}); ok && away < best {
				best, along, found = away, part, &w
			}
		}
		w.way.Pace = pace
	}
	owner := p.wanted
	p.mu.Unlock()
	if found == nil || p.m.opened.Get().ReadOnly != "" {
		return false
	}
	at := p.shown.toScreen(in.X, in.Y)
	on, ok := found.plane().Offset(at)
	if !ok {
		return false
	}
	i := found.way.PieceAt(along, found.from, found.to, found.across())
	const step = 0.01
	found.way.Shape = slices.Insert(found.way.Shape, i, api.TrajectoryPoint{Along: roundTo(on.X, step), Arc: roundTo(on.Y, step)})
	if p.m.setTrajectory(owner, found.field, found.way) == nil {
		p.point.Set(wayPoint{found.field, i})
	}
	return true
}

// changePoint changes the shape at the selected point. It returns false if there is none.
func (p *previewPanel) changePoint(change func(shape []api.TrajectoryPoint, at int) []api.TrajectoryPoint) bool {
	at, point := p.m.preview.Get(), p.point.Get()
	t := p.m.opened.Get()
	way := trajectoryOf(t, at.Key, point.field)
	if t.ReadOnly != "" || point.at < 0 || point.at >= len(way.Shape) {
		return false
	}
	way.Shape = change(slices.Clone(way.Shape), point.at)
	_ = p.m.setTrajectory(at, point.field, way) // it shows the error
	return true
}

func (p *previewPanel) switchCorner() {
	p.changePoint(func(shape []api.TrajectoryPoint, at int) []api.TrajectoryPoint {
		shape[at].Corner = !shape[at].Corner
		return shape
	})
}

func (p *previewPanel) deletePoint() bool {
	defer p.point.Set(noWayPoint)
	return p.changePoint(func(shape []api.TrajectoryPoint, at int) []api.TrajectoryPoint { return slices.Delete(shape, at, at+1) })
}

// choosePoint selects the point that was grabbed, or none.
func (p *previewPanel) choosePoint() {
	chosen := noWayPoint
	if p.held != nil {
		p.mu.Lock()
		for _, w := range p.ways(false) {
			for i := range w.way.Shape {
				if p.held.id == fmt.Sprintf("way/%s/%d", w.field, i) {
					chosen = wayPoint{w.field, i}
				}
			}
		}
		p.mu.Unlock()
	}
	p.point.Set(chosen)
}

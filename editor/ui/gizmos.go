package ui

import (
	"cmp"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// The gizmos of the transform. The others come from the shapes of the fields.
const (
	gizmoScale  api.Gizmo = "scale"
	gizmoRotate api.Gizmo = "rotate"
	gizmoPlace  api.Gizmo = "place" // like api.GizmoPoint, but not measured from an entity
	gizmoOver   api.Gizmo = "over"  // a place in the 3D world, on what is under the pointer
	gizmoMove   api.Gizmo = "move"  // only for what is flat in the 3D world: elsewhere one drags the entity
	// Those of a Transform3D.
	gizmoMove3D    api.Gizmo = "move 3D"
	gizmoTurn3D    api.Gizmo = "turn 3D"
	gizmoStretch3D api.Gizmo = "stretch 3D" // a Scale, or the Size of a Shape

	gizmoAlong api.Gizmo = "along" // how far something is along a line, in 2D and in 3D
)

const (
	// lineSlack is how far from a line the pointer can be to grab it, in points.
	lineSlack = 5
	// gripSize is the distance from the middle of a square grip to its sides.
	gripSize = 3.5
	// gripGap is how far such grips are outside of what the entity covers.
	gripGap = 6
	// turnGap is the same for the grip that turns the entity.
	turnGap = 24
	// smallest is how wide and high something must look to get those grips, and
	// roomy how long a side must be to have one in its middle.
	smallest, roomy = 16, 40
	// faintly is the opacity of gizmos that only show where they are.
	faintly = 0.35
)

// gizmo is a value that is shown next to what it belongs to, and can be dragged there.
type gizmo struct {
	id     elementID // different for every gizmo that can be shown at the same time
	mark   markOf    // the handle of a tool that it is for, if it is for one
	name   string    // for the user
	kind   api.Gizmo
	value  api.Value
	unset  bool                // the value is what the field starts with
	step   float64             // where a place stops; 0 for wherever the pointer is
	at     *protocol.Placement // what it is relative to, or nil for what is selected
	chosen bool                // it is selected, for keys and buttons
	corner bool                // it is drawn as a square, for a corner
	turns  bool                // a place is for its direction from the middle, and stops as a rotation does
	space  *toolSpace          // of a gizmoOver: where it is
	way    api.Vec3            // of a gizmoAlong: where its line goes, with a length of 1
	own    bool                // a point counts inside the entity, as a size does, not like the positions of its siblings
	middle api.Vec2            // of a size, inside the entity
	faint  bool                // it only shows where it is, because another component is handled
	// echoes says that the value itself changes while the user drags, because the game
	// answers preview with it.
	echoes bool
	// preview shows another value while the user drags, or is nil if only the end counts.
	preview func(api.Value)
	// putBack ends what preview has shown, or is nil if preview with the first value does that.
	putBack func()
	// change gives it another value, as one step for undo. It is nil if it cannot change.
	change func(api.Value)
}

// ofEntity says if the gizmo is about the entity itself, not about a setting.
func (g gizmo) ofEntity() bool {
	return slices.Contains([]api.Gizmo{gizmoScale, gizmoRotate, api.GizmoSize, api.GizmoPixels, gizmoMove, gizmoMove3D, gizmoTurn3D, gizmoStretch3D}, g.kind)
}

// grip is a part of a gizmo to drag.
type grip struct {
	gizmo
	line  []api.Vec2 // in the panel; a single point for a square or round grip
	still bool       // it is only there to see
	// side is what the grip changes. In a box or a size, it has a 1 or -1 for each direction.
	// For a scale, it is the place of the grip, in pixels relative to the entity. A direction
	// that stays has a zero.
	side api.Vec2
	// part is the same for grips in 3D. An arrow has the direction that it goes in. On the box that
	// stretches an entity, it is the place of the grip in the own space of that, with zeros.
	part   api.Vec3
	radius float64 // of the dial, if it turns something in 2D
}

// is says if two grips are the same part, maybe with another value.
func (g grip) is(other *grip) bool {
	return other != nil && g.id == other.id && g.side == other.side && g.part == other.part
}

// gripDrag is what the user does with a grip.
type gripDrag struct {
	grip
	at       *protocol.Placement // from when it began, so that what it changes cannot move it
	from     api.Vec2            // on the game's screen
	now      api.Value
	moved    bool   // it is a drag, not a click
	followed bool   // the entity moves by itself, so its newest place counts
	click    func() // what else a click on it does, or nil
	// These are for a gizmoOver, which waits for answers of the game.
	next  *api.Vec2 // where the pointer is on the game's screen, if that is not asked yet
	asked bool      // an answer is on its way
	done  bool      // the button is up
}

// entityGizmos returns what can be changed in the scene: that of the component that is handled. The
// others show theirs faintly. While the game plays, the transform and what is of the engine have
// none, because scripts decide that. In the 3D world, only what is measured there has some.
func (p *scenePanel) entityGizmos(at *protocol.Placement) (all []gizmo) {
	m := p.m
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state == nil || m.readOnly || at == nil || at.Entity != m.state.ID || !m.running.Get() {
		return nil
	}
	playing := m.playing.Get()
	entity := at.Entity
	gizmoOf := func(component int, field api.FieldName, kind api.Gizmo, v api.Value) gizmo {
		edit := func(v api.Value) scene.Edit {
			return scene.SetField{Entity: entity, Component: component, Field: field, Value: v}
		}
		return gizmo{
			id: headerKey(entity, component) + "/" + elementID(field), name: inWords(field), kind: kind, value: inFloats(v), echoes: true,
			preview: func(v api.Value) { m.session().Preview(edit(v)) },
			change:  func(v api.Value) { _ = m.edit(edit(v)) }, // edit shows the error
		}
	}
	transform3D := transform3DOf(m.state)
	in3D := transform3D >= 0
	if at.Outline != nil && (!at.Outline.Seen || in3D && (playing || at.Outline.Frame == nil)) {
		return nil
	}
	handled := p.handled.in(m.state).component
	fixed := at.Placed || len(at.Areas) == 0
	for i, c := range m.state.Components {
		shapes := m.components.Fields(c.Type)
		if c.Script.IsSet() {
			shapes = m.scriptFields(c.Script)
		}
		for _, f := range shapes {
			g := gizmoOf(i, f.Name, f.Gizmo, data.ValueIn(c.Fields, f.Name))
			switch {
			case g.kind == api.NoGizmo || g.value.Kind == 0:
			case g.kind == api.GizmoPixels || len(g.value.List) == 3:
				// What the entity covers shows it already, so it is not there faintly.
				if i != handled || playing {
					continue
				}
				if g.kind == api.GizmoSize {
					g.kind = gizmoStretch3D
				}
				all = append(all, g)
			case !in3D: // or it would be on the picture of the entity, not in the world
				g.measure(f.Name, shapes, func(field api.FieldName) api.Value { return data.ValueIn(c.Fields, field) })
				if g.faint = i != handled; g.faint {
					g.change = nil
				}
				all = append(all, g)
			}
		}
		const camera api.ComponentName = "Camera"
		fixed = fixed || c.Type == api.TilemapComponent || c.Type == camera
	}
	if playing || handled != scene.TransformIndex {
		return all
	}
	if in3D {
		for _, of := range []struct {
			kind  api.Gizmo
			field api.FieldName
		}{{gizmoMove3D, api.PositionField}, {gizmoTurn3D, api.RotationField}, {gizmoStretch3D, api.ScaleField}} {
			g := gizmoOf(transform3D, of.field, of.kind, data.ValueIn(m.state.Components[transform3D].Fields, of.field))
			g.step = p.snapping.of(at)
			all = append(all, g)
		}
		return all
	}
	if at.Outline != nil && !at.Placed {
		g := gizmoOf(scene.TransformIndex, api.PositionField, gizmoMove, valueOf(m.state.Transform.Position))
		g.step = p.snapping.of(at)
		all = append(all, g)
	}
	if !fixed {
		fields := transformFields(m.state.Transform)
		all = append(all,
			gizmoOf(scene.TransformIndex, api.ScaleField, gizmoScale, data.ValueIn(fields, api.ScaleField)),
			gizmoOf(scene.TransformIndex, api.RotationField, gizmoRotate, data.ValueIn(fields, api.RotationField)))
	}
	return all
}

// measure finds out how the gizmo of a field goes with the others of its struct: a size can be
// around a point, which then counts inside the entity too.
func (g *gizmo) measure(field api.FieldName, fields []api.FieldShape, now func(field api.FieldName) api.Value) {
	for _, f := range fields {
		switch {
		case !f.Around.IsSet():
		case f.Name == field:
			g.middle = vectorOf(inFloats(now(f.Around)))
		case f.Around == field:
			g.own = true
		}
	}
}

// entryGizmos returns those of an entry of data. Its fields and those of its blocks can
// have one, as far as the form can change them.
func (m *workbench) entryGizmos(t session.Table, key api.EntryKey) (all []gizmo) {
	at := data.EntryIndex(t.Entries, key)
	if at < 0 {
		return nil
	}
	owner := session.Place{Table: t.Name, Key: key}
	of, _ := m.entryTarget(owner)
	add := func(place elementID, of target, siblings []api.FieldShape, path api.FieldPath) {
		known, _ := of.all.At(of.types, path)
		g := gizmo{id: place + "/" + elementID(known.Name), name: inWords(known.Name), kind: known.Gizmo, value: inFloats(known.Now()), unset: known.Value.Kind == 0}
		if g.kind == api.NoGizmo || g.value.Kind == 0 {
			return
		}
		g.measure(known.Name, siblings, func(field api.FieldName) api.Value {
			sibling, _ := of.all.At(of.types, path.Parent().Into(field))
			return sibling.Now()
		})
		if whyReadOnly(t, key) == "" {
			g.change = func(v api.Value) { _ = m.changeAt(of, path, func(data.Spot) api.Value { return v }) } // it shows the error
			g.preview = func(v api.Value) { m.tryOut(func() { g.change(v) }) }
		}
		all = append(all, g)
	}
	place := placeOfEntry(owner)
	for _, known := range t.Fields {
		in := blockField{owner: owner, path: api.PathTo(known.Name), list: known.Shape.Kind == api.KindList}
		shape, ok := blockShape(known.Shape)
		if !ok {
			add(place, of, t.Fields, in.path)
			continue
		}
		field, _ := of.all.At(of.types, in.path)
		for i, b := range blocksOf(field.Now()) {
			kind, ok := data.BlockKind(*t.Types, shape, b)
			if !ok {
				continue
			}
			inside := t.Types.Structs[kind.Struct].Fields
			for _, inner := range inside {
				add(placeOfBlock(place+"/"+elementID(known.Name), i, b), whileKind(of, in.at(i), kind.Name), inside, in.at(i).Into(inner.Name))
			}
		}
	}
	return all
}

// reach is how far the gizmo of a setting goes from its entity.
func (g gizmo) reach() scene.Rect {
	far := vectorOf(g.value)
	switch g.kind {
	case api.GizmoRadius:
		far = api.Vec2{X: g.value.Float, Y: g.value.Float}
	case api.GizmoPoint:
		return scene.Rect{Min: api.Vec2{X: min(0, far.X), Y: min(0, far.Y)}, Max: api.Vec2{X: max(0, far.X), Y: max(0, far.Y)}}
	case api.GizmoSize:
		return g.sized(far)
	default:
	}
	far = api.Vec2{X: math.Abs(far.X), Y: math.Abs(far.Y)}
	return scene.Rect{Min: api.Vec2{X: -far.X, Y: -far.Y}, Max: far}
}

// inFloats returns a value with its whole numbers as a KindFloat. In a file, 2 can stand
// for 2.0, and every gizmo is about such numbers.
func inFloats(v api.Value) api.Value {
	switch v.Kind {
	case api.KindInt:
		return valueOf(float64(v.Int))
	case api.KindList:
		v.List = slices.Clone(v.List)
		for i, item := range v.List {
			v.List[i] = inFloats(item)
		}
	default:
	}
	return v
}

// vectorOf reads a value that is a Vec2.
func vectorOf(v api.Value) api.Vec2 {
	if len(v.List) != 2 {
		return api.Vec2{}
	}
	return api.Vec2{X: v.List[0].Float, Y: v.List[1].Float}
}

func valueOf(v any) api.Value {
	out, err := value.Of(v)
	if err != nil {
		panic(err) // only for types that cannot be a value
	}
	return out
}

// grips returns the parts of a gizmo, as they look in the panel.
func (g gizmo) grips(at *protocol.Placement, shown placedPicture) []grip {
	in := func(p api.Vec2) api.Vec2 {
		x, y := shown.fromScreen(p)
		return api.Vec2{X: x, Y: y}
	}
	beside := func(x, y float64) api.Vec2 { return in(at.Beside(api.Vec2{X: x, Y: y})) }
	middle := beside(0, 0)
	switch g.kind {
	case gizmoMove:
		return []grip{{gizmo: g, line: []api.Vec2{middle}}}
	case gizmoMove3D, gizmoTurn3D, gizmoStretch3D, gizmoAlong:
		return g.grips3D(at.Outline.Frame, shown)
	case api.GizmoRadius:
		const points = 64
		var ring []api.Vec2
		widest := 0.
		for i := range points + 1 {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / points)
			ring = append(ring, beside(g.value.Float*cos, g.value.Float*sin))
			widest = max(widest, distance(middle, ring[i]))
		}
		if widest < gripGap {
			return nil // it would be in the way of dragging the entity
		}
		return []grip{{gizmo: g, line: ring}}
	case gizmoOver:
		on, ok := g.space.see(vector3Of(g.value))
		if !ok {
			return nil
		}
		return []grip{{gizmo: g, line: []api.Vec2{in(on)}}}
	case api.GizmoPoint, gizmoPlace:
		to := vectorOf(g.value)
		if g.own {
			return []grip{{gizmo: g, line: []api.Vec2{in(at.Own(to))}}}
		}
		return []grip{{gizmo: g, line: []api.Vec2{beside(to.X, to.Y)}}}
	case api.GizmoSize:
		covers := g.sized(vectorOf(g.value))
		var line []api.Vec2
		for _, corner := range []api.Vec2{covers.Min, {X: covers.Max.X, Y: covers.Min.Y}, covers.Max, {X: covers.Min.X, Y: covers.Max.Y}, covers.Min} {
			line = append(line, in(at.Own(corner)))
		}
		all := []grip{{gizmo: g, line: line, still: true}}
		if g.faint {
			return all
		}
		return append(all, g.around(covers, func(p api.Vec2) api.Vec2 { return in(at.Own(p)) })...)
	case api.GizmoBox:
		reach := vectorOf(g.value)
		corners := []api.Vec2{{X: -1, Y: -1}, {X: 1, Y: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}}
		var all []grip
		if distance(middle, beside(reach.X, reach.Y)) < gripGap {
			return nil
		}
		for i, from := range corners {
			to := corners[(i+1)%len(corners)]
			line := []api.Vec2{beside(from.X*reach.X, from.Y*reach.Y), beside(to.X*reach.X, to.Y*reach.Y)}
			all = append(all, grip{gizmo: g, line: line, side: api.Vec2{X: (from.X + to.X) / 2, Y: (from.Y + to.Y) / 2}})
			all = append(all, grip{gizmo: g, line: line[:1], side: from})
		}
		return all
	default:
	}
	all := g.around(g.covers(at), func(p api.Vec2) api.Vec2 { return in(at.Seen(p)) })
	if g.kind == gizmoRotate {
		for i := range all {
			all[i].radius = max(leastDial, distance(middle, all[i].line[0]))
		}
	}
	return all
}

// sized returns what a size is, around the middle that the gizmo has.
func (g gizmo) sized(size api.Vec2) scene.Rect {
	return scene.Rect{
		Min: api.Vec2{X: g.middle.X - size.X/2, Y: g.middle.Y - size.Y/2},
		Max: api.Vec2{X: g.middle.X + size.X/2, Y: g.middle.Y + size.Y/2},
	}
}

// covers returns what a GizmoPixels or the transform changes, in pixels relative to the entity.
func (g gizmo) covers(at *protocol.Placement) scene.Rect {
	var all scene.Rect
	for i, area := range at.Areas {
		if i == 0 {
			all = area
			continue
		}
		all.Min = api.Vec2{X: min(all.Min.X, area.Min.X), Y: min(all.Min.Y, area.Min.Y)}
		all.Max = api.Vec2{X: max(all.Max.X, area.Max.X), Y: max(all.Max.Y, area.Max.Y)}
	}
	if g.kind == api.GizmoPixels {
		size := vectorOf(g.value)
		return g.sized(api.Vec2{X: cmp.Or(size.X, all.Max.X-all.Min.X), Y: cmp.Or(size.Y, all.Max.Y-all.Min.Y)})
	}
	return all
}

// around returns the grips of a size, a scale or a rotation, a bit outside of a
// rectangle. look goes from what that counts in to the panel.
func (g gizmo) around(r scene.Rect, look func(api.Vec2) api.Vec2) (all []grip) {
	middle := api.Vec2{X: (r.Min.X + r.Max.X) / 2, Y: (r.Min.Y + r.Max.Y) / 2}
	along := func(from, to api.Vec2) (direction api.Vec2, length float64) {
		a, b := look(from), look(to)
		length = distance(a, b)
		return api.Vec2{X: (b.X - a.X) / length, Y: (b.Y - a.Y) / length}, length
	}
	right, width := along(r.Min, api.Vec2{X: r.Max.X, Y: r.Min.Y})
	down, height := along(r.Min, api.Vec2{X: r.Min.X, Y: r.Max.Y})
	if !(min(width, height) >= smallest) { // so that it is true for no number as well
		return nil
	}
	outside := func(p api.Vec2, x, y, gap float64) []api.Vec2 {
		on := look(p)
		return []api.Vec2{{X: on.X + gap*(x*right.X+y*down.X), Y: on.Y + gap*(x*right.Y+y*down.Y)}}
	}
	if g.kind == gizmoRotate {
		return []grip{{gizmo: g, line: outside(api.Vec2{X: middle.X, Y: r.Min.Y}, 0, -1, turnGap)}}
	}
	pick := func(sign, least, middle, most float64) float64 {
		return map[float64]float64{-1: least, 0: middle, 1: most}[sign]
	}
	for _, sign := range []api.Vec2{{X: -1, Y: -1}, {Y: -1}, {X: 1, Y: -1}, {X: 1}, {X: 1, Y: 1}, {Y: 1}, {X: -1, Y: 1}, {X: -1}} {
		if sign.X == 0 && width < roomy || sign.Y == 0 && height < roomy {
			continue
		}
		on := api.Vec2{X: pick(sign.X, r.Min.X, middle.X, r.Max.X), Y: pick(sign.Y, r.Min.Y, middle.Y, r.Max.Y)}
		part := grip{gizmo: g, line: outside(on, sign.X, sign.Y, gripGap), side: sign}
		if g.kind == gizmoScale {
			part.side = api.Vec2{X: on.X * math.Abs(sign.X), Y: on.Y * math.Abs(sign.Y)}
			if math.Hypot(part.side.X, part.side.Y) < 0.5 {
				continue // it is where the entity is, which no scale can move
			}
		}
		all = append(all, part)
	}
	return all
}

func distance(a, b api.Vec2) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

// away is how far a place in the panel is from a grip.
func (g grip) away(at api.Vec2) float64 {
	if len(g.line) == 1 {
		return distance(at, g.line[0]) - gripSize // so that it wins from a line below it
	}
	least := math.Inf(1)
	for i := 1; i < len(g.line); i++ {
		least = min(least, toLine(at, g.line[i-1], g.line[i]))
	}
	return least
}

// toLine is the distance from a place to the line between a and b.
func toLine(at, a, b api.Vec2) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	part := 0.
	if square := dx*dx + dy*dy; square > 0 {
		part = min(max(((at.X-a.X)*dx+(at.Y-a.Y)*dy)/square, 0), 1)
	}
	return distance(at, api.Vec2{X: a.X + part*dx, Y: a.Y + part*dy})
}

// dragged returns the value after the pointer went from one place on the game's screen
// to another. scale is that of the picture. It is false if there is no such value.
func (g grip) dragged(at *protocol.Placement, from, to api.Vec2, scale float64) (api.Value, bool) {
	switch g.kind {
	case gizmoMove3D, gizmoTurn3D, gizmoStretch3D, gizmoAlong:
		return g.dragged3D(at.Outline.Frame, from, to, scale)
	case api.GizmoRadius, api.GizmoBox, api.GizmoPoint, gizmoPlace, gizmoMove, api.GizmoSize:
		place, pixels := at.Offset, at.Pixels
		if g.own || g.kind == api.GizmoSize {
			place, pixels = at.ToOwn, at.OwnPixels
		}
		was, _ := place(from)
		is, ok := place(to)
		if !ok {
			return api.Value{}, false
		}
		step := stepFor(1 / (scale * pixels()))
		if g.kind == api.GizmoRadius {
			return valueOf(max(0, roundTo(g.value.Float+math.Hypot(is.X, is.Y)-math.Hypot(was.X, was.Y), step))), true
		}
		moved, now := api.Vec2{X: is.X - was.X, Y: is.Y - was.Y}, vectorOf(g.value)
		if g.kind == gizmoMove && g.step > 0 {
			return valueOf(api.Vec2{X: onStep(now.X+moved.X, now.X, g.step), Y: onStep(now.Y+moved.Y, now.Y, g.step)}), true
		}
		if g.kind == api.GizmoPoint || g.kind == gizmoPlace || g.kind == gizmoMove {
			return valueOf(api.Vec2{X: roundTo(now.X+moved.X, step), Y: roundTo(now.Y+moved.Y, step)}), true
		}
		if g.kind == api.GizmoSize {
			return valueOf(g.resized(now, moved, step)), true
		}
		if g.side.X != 0 {
			now.X = max(0, roundTo(now.X+g.side.X*moved.X, step))
		}
		if g.side.Y != 0 {
			now.Y = max(0, roundTo(now.Y+g.side.Y*moved.Y, step))
		}
		return valueOf(now), true
	case gizmoRotate:
		turned, ok := at.Turned(from, to)
		_, away, _ := g.dial(at, placedPicture{scale: scale}).heading(to)
		return valueOf(turnTo(turned, away, g.radius)), ok
	default:
	}
	was, _ := at.Within(from)
	is, ok := at.Within(to)
	if !ok {
		return api.Value{}, false
	}
	moved := api.Vec2{X: is.X - was.X, Y: is.Y - was.Y}
	if g.kind == api.GizmoPixels {
		size, covers := vectorOf(g.value), g.covers(at)
		now := g.resized(api.Vec2{X: covers.Max.X - covers.Min.X, Y: covers.Max.Y - covers.Min.Y}, moved, 1)
		if g.side.X != 0 { // or it still follows what the entity shows
			size.X = now.X
		}
		if g.side.Y != 0 {
			size.Y = now.Y
		}
		return valueOf(size), true
	}
	return valueOf(g.scaled(at, moved, scale)), true
}

// resized returns a size after a grip has moved. The middle stays, so both sides move.
func (g grip) resized(size, moved api.Vec2, step float64) api.Vec2 {
	if g.side.X != 0 {
		size.X = max(step, roundTo(size.X+2*g.side.X*moved.X, step))
	}
	if g.side.Y != 0 {
		size.Y = max(step, roundTo(size.Y+2*g.side.Y*moved.Y, step))
	}
	return size
}

// scaled returns the scale after a grip has moved, in pixels relative to the entity. A
// corner keeps the proportions, and no grip can mirror the entity.
func (g grip) scaled(at *protocol.Placement, moved api.Vec2, scale float64) api.Vec2 {
	side, now := g.side, at.Transform.Scale
	square := side.X*side.X + side.Y*side.Y
	times := max(0, 1+(moved.X*side.X+moved.Y*side.Y)/square)
	to := at.Scaled(side, api.Vec2{X: side.X * times, Y: side.Y * times})
	// Both directions use the step that fits the larger one.
	a, b := at.Seen(api.Vec2{}), at.Seen(side)
	step := stepFor(max(math.Abs(now.X), math.Abs(now.Y)) / (scale * distance(a, b)))
	keep := func(to, now float64) float64 {
		return math.Copysign(max(step, roundTo(math.Abs(to), step)), now)
	}
	if side.X != 0 && side.Y != 0 && math.Abs(now.X) != math.Abs(now.Y) {
		// Rounding each by itself would change the proportions a little every time.
		x := keep(to.X, now.X)
		return api.Vec2{X: x, Y: roundTo(now.Y*x/now.X, step/100)}
	}
	if side.X != 0 {
		now.X = keep(to.X, now.X)
	}
	if side.Y != 0 {
		now.Y = keep(to.Y, now.Y)
	}
	return now
}

// stepFor is the largest of 1, 0.1, 10 and so on that is not more than a value.
func stepFor(most float64) float64 { return math.Pow(10, math.Floor(math.Log10(most)+1e-9)) }

func roundTo(v, step float64) float64 {
	// The second time takes away what the first leaves, as in 0.30000000000000004.
	return math.Round(math.Round(v/step)*step*1e9) / 1e9
}

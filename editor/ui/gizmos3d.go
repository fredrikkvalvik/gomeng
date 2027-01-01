package ui

import (
	"cmp"
	"image/color"
	"math"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// The sizes of the grips in 3D, in points. They do not depend on how far away the entity is.
const (
	arrowFrom, arrowTo = 14, 76
	arrowHead          = 7
	ringSize           = 96
	// shortest is how much of an arrow must be seen, and flattest how much of the ground
	// or of another plane. With less, a small step of the pointer would be a large one there.
	shortest, flattest = 0.2, 0.1
	// farthestPull is how far something can be dragged at once, for the same reason.
	farthestPull = 5000
	// nudgeStep3D and wideNudge3D are how far an arrow key moves something, in metres.
	nudgeStep3D, wideNudge3D = 0.1, 1.0
)

// inkOf returns the colour of an axis, as in the inspector.
func inkOf(axis api.Vec3) color.Color {
	switch {
	case axis.X != 0:
		return color.NRGBA{R: 235, G: 87, B: 87, A: 255}
	case axis.Y != 0:
		return color.NRGBA{R: 64, G: 190, B: 94, A: 255}
	}
	return color.NRGBA{R: 80, G: 135, B: 245, A: 255}
}

// transform3DOf returns where the Transform3D is in the components, or -1.
func transform3DOf(state *protocol.EntityState) int {
	return slices.IndexFunc(state.Components, func(c protocol.ComponentState) bool { return c.Type == api.Transform3DComponent })
}

// grips3D returns the parts that move or turn something in the 3D world, or along a line.
func (g gizmo) grips3D(f *scene.Frame, shown placedPicture) (all []grip) {
	in := func(p api.Vec2) api.Vec2 {
		x, y := shown.fromScreen(p)
		return api.Vec2{X: x, Y: y}
	}
	pixels := f.Pixels()
	if !(pixels > 0) { // so that it is true for no number as well
		return nil
	}
	on, _ := f.Parent.See(f.Transform.Position)
	middle := in(on)
	if g.kind == gizmoStretch3D {
		return g.box3D(f, middle, func(place api.Vec3) (api.Vec2, bool) {
			p, ok := f.Own.See(place)
			return in(p), ok
		})
	}
	if g.kind == gizmoTurn3D {
		if f.Level() < flattest {
			return nil
		}
		const points = 64
		var ring []api.Vec2
		for i := range points + 1 {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / points)
			way := api.Vec3{X: cos, Z: sin}.Mul(ringSize / (pixels * shown.scale))
			p, ok := f.Parent.See(f.Transform.Position.Add(way))
			if !ok {
				return nil
			}
			ring = append(ring, in(p))
		}
		return []grip{{gizmo: g, line: ring}}
	}
	axes := scene.Axes()
	ways := axes[:]
	if g.kind == gizmoAlong {
		ways = []api.Vec3{g.way}
	}
	for _, part := range ways {
		speed, _ := f.Speed(part)
		long := math.Hypot(speed.X, speed.Y)
		if long/pixels < shortest {
			continue
		}
		way := api.Vec2{X: speed.X / long, Y: speed.Y / long}
		along := func(ahead, beside float64) api.Vec2 {
			return api.Vec2{X: middle.X + way.X*ahead - way.Y*beside, Y: middle.Y + way.Y*ahead + way.X*beside}
		}
		to := max(arrowTo*long/pixels, arrowFrom+arrowHead)
		tip := along(to, 0)
		all = append(all, grip{gizmo: g, part: part, line: []api.Vec2{
			along(arrowFrom, 0), tip, along(to-arrowHead, arrowHead/2), tip, along(to-arrowHead, -arrowHead/2),
		}})
	}
	if g.kind == gizmoMove3D && f.Level() >= flattest {
		all = append(all, grip{gizmo: g, line: []api.Vec2{middle}})
	}
	return all
}

// dragged3D is dragged for the parts in 3D.
func (g grip) dragged3D(f *scene.Frame, from, to api.Vec2, scale float64) (api.Value, bool) {
	now, pixels := vector3Of(g.value), f.Pixels()
	step := cmp.Or(g.step, stepFor(1/(pixels*scale)))
	switch {
	case g.kind == gizmoStretch3D:
		return g.stretched(f, from, to, scale)
	case g.kind == gizmoTurn3D:
		was, _, _ := f.Heading(from)
		is, away, ok := f.Heading(to)
		now.Y = turnTo(now.Y+math.Remainder(is-was, 360), away*pixels*scale, ringSize)
		return valueOf(now), ok
	case g.part != (api.Vec3{}):
		was, _ := f.Along(g.part, from)
		is, ok := f.Along(g.part, to)
		if !ok || math.Abs(is-was)*pixels*scale > farthestPull {
			return api.Value{}, false
		}
		if g.kind == gizmoAlong {
			return valueOf(roundTo(g.value.Float+is-was, step)), true
		}
		now = now.Add(g.part.Mul(is - was))
	default:
		was, _ := f.OnLevel(from)
		is, ok := f.OnLevel(to)
		by := is.Sub(was)
		if !ok || by.Length()*pixels*scale > farthestPull {
			return api.Value{}, false
		}
		by.Y = 0
		now = now.Add(by)
	}
	return valueOf(onSteps(now, vector3Of(g.value), step)), true
}

// box3D returns the grips at the corners and the sides of the box around an entity. see
// goes from its own space to the panel, and middle is where the entity is there.
func (g gizmo) box3D(f *scene.Frame, middle api.Vec2, see func(api.Vec3) (api.Vec2, bool)) (all []grip) {
	if f.Covers == nil {
		return nil
	}
	b := *f.Covers
	center, ok := see(b.Min.Add(b.Max).Mul(0.5))
	if !ok {
		return nil
	}
	for _, x := range []float64{-1, 0, 1} {
		for _, y := range []float64{-1, 0, 1} {
			for _, z := range []float64{-1, 0, 1} {
				sides := math.Abs(x) + math.Abs(y) + math.Abs(z)
				flat := b.Min.X == b.Max.X && x != 0 || b.Min.Y == b.Max.Y && y != 0 || b.Min.Z == b.Max.Z && z != 0
				if flat || sides != 1 && sides != sidesOf(b) {
					continue
				}
				on := placeIn(b, api.Vec3{X: x, Y: y, Z: z})
				part := grip{gizmo: g, part: api.Vec3{X: on.X * math.Abs(x), Y: on.Y * math.Abs(y), Z: on.Z * math.Abs(z)}}
				from, way := part.line3D(b)
				size := b.Max.Sub(b.Min).Length()
				speed, _ := f.Own.Speed(from, way)
				if part.part.Length() < 0.01*size || math.Hypot(speed.X, speed.Y) < shortest*sideOn(f, way) {
					continue // it is where the entity is, which no scale can move, or it leads to the user
				}
				at, ok := see(on)
				long := distance(center, at)
				if !ok || sides == 1 && long < roomy/2 || long < smallest/2 {
					continue
				}
				at = api.Vec2{X: at.X + gripGap*(at.X-center.X)/long, Y: at.Y + gripGap*(at.Y-center.Y)/long}
				if distance(at, middle) > 4*gripSize { // or it would be on the grip that moves the entity
					part.line = []api.Vec2{at}
					all = append(all, part)
				}
			}
		}
	}
	return all
}

// sideOn is how long a way in the own space of an entity would look from the side.
func sideOn(f *scene.Frame, way api.Vec3) float64 {
	t := f.Transform
	in := api.Vec3{X: way.X * t.Scale.X, Y: way.Y * t.Scale.Y, Z: way.Z * t.Scale.Z} // turning keeps a length
	return f.Pixels() * in.Length()
}

// sidesOf returns in how many directions a box has a size.
func sidesOf(b scene.Box) (sides float64) {
	size := b.Max.Sub(b.Min)
	for _, s := range []float64{size.X, size.Y, size.Z} {
		if s != 0 {
			sides++
		}
	}
	return sides
}

// placeIn returns the place in a box that is at its least with -1, in the middle with 0 and
// at its most with 1, for each direction.
func placeIn(b scene.Box, at api.Vec3) api.Vec3 {
	middle, half := b.Min.Add(b.Max).Mul(0.5), b.Max.Sub(b.Min).Mul(0.5)
	return api.Vec3{X: middle.X + at.X*half.X, Y: middle.Y + at.Y*half.Y, Z: middle.Z + at.Z*half.Z}
}

// line3D returns the line that a grip of a box is dragged along, in the own space of the
// entity: along one axis, or away from the entity for a corner. One step leads from no size
// at all to the grip.
func (g grip) line3D(b scene.Box) (from, way api.Vec3) {
	way = g.part
	middle := placeIn(b, api.Vec3{})
	switch {
	case way.Y == 0 && way.Z == 0:
		from = api.Vec3{Y: middle.Y, Z: middle.Z}
	case way.X == 0 && way.Z == 0:
		from = api.Vec3{X: middle.X, Z: middle.Z}
	case way.X == 0 && way.Y == 0:
		from = api.Vec3{X: middle.X, Y: middle.Y}
	}
	return from, way
}

// stretched returns the scale or the size after a grip of the box has moved. A corner keeps
// the proportions, and no grip can mirror the entity.
func (g grip) stretched(f *scene.Frame, from, to api.Vec2, scale float64) (api.Value, bool) {
	if f.Covers == nil {
		return api.Value{}, false
	}
	place, way := g.line3D(*f.Covers)
	was, _ := f.Own.Along(place, way, from)
	is, ok := f.Own.Along(place, way, to)
	times := max(0, 1+is-was)
	now := vector3Of(g.value)
	largest := 0.
	for _, one := range []struct{ part, now float64 }{{way.X, now.X}, {way.Y, now.Y}, {way.Z, now.Z}} {
		if one.part != 0 {
			largest = max(largest, math.Abs(one.now))
		}
	}
	speed, _ := f.Own.Speed(place.Add(way), way)
	long := math.Hypot(speed.X, speed.Y) * scale
	if !ok || largest == 0 || long == 0 || times*long > farthestPull {
		return api.Value{}, false
	}
	step := stepFor(largest / long)
	// Rounding each by itself would change the proportions a little every time.
	rounded := max(step, roundTo(largest*times, step))
	keep := func(part, now float64) float64 {
		if part == 0 {
			return now
		}
		return roundTo(now*rounded/largest, step/100)
	}
	return valueOf(api.Vec3{X: keep(way.X, now.X), Y: keep(way.Y, now.Y), Z: keep(way.Z, now.Z)}), true
}

// onSteps rounds the numbers of a place that have changed.
func onSteps(now, was api.Vec3, step float64) api.Vec3 {
	return api.Vec3{X: onStep(now.X, was.X, step), Y: onStep(now.Y, was.Y, step), Z: onStep(now.Z, was.Z, step)}
}

// vector3Of reads a value that is a Vec3.
func vector3Of(v api.Value) api.Vec3 {
	if len(v.List) != 3 {
		return api.Vec3{}
	}
	return api.Vec3{X: v.List[0].Float, Y: v.List[1].Float, Z: v.List[2].Float}
}

// nudge3D moves the selected entity over the ground with the arrow keys, along the axis
// that looks most like the key. It returns false if the key is for something else.
func (p *scenePanel) nudge3D(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	to, ok := map[fluidui.Key]api.Vec2{
		fluidui.KeyLeft: {X: -1}, fluidui.KeyRight: {X: 1}, fluidui.KeyUp: {Y: -1}, fluidui.KeyDown: {Y: 1},
	}[key]
	if !ok || modifiers.Meta || modifiers.Control || modifiers.Alt || p.held != nil || !p.canMove() {
		return false
	}
	p.mu.Lock()
	var at *protocol.Placement
	if p.newest != nil {
		at = p.newest.Selected
	}
	p.mu.Unlock()
	p.m.mu.Lock()
	state := p.m.state // newer than the last picture
	p.m.mu.Unlock()
	if state == nil || at == nil || at.Entity != state.ID || at.Outline == nil {
		return false
	}
	i := transform3DOf(state)
	if i < 0 {
		p.nudge(keyStep(to, modifiers)) // it is flat, and stays on its plane
		return true
	}
	if at.Outline.Frame == nil {
		return false
	}
	f := at.Outline.Frame
	x, _ := f.Speed(api.Vec3{X: 1})
	z, _ := f.Speed(api.Vec3{Z: 1})
	// One axis goes more to the side than the other, which is then for up and down.
	sideways, ahead, side, up := api.Vec3{X: 1}, api.Vec3{Z: 1}, x.X, z.Y
	if math.Abs(z.X) > math.Abs(x.X) {
		sideways, ahead, side, up = ahead, sideways, z.X, x.Y
	}
	snap := p.snapping.in(true)
	step := cmp.Or(snap, nudgeStep3D)
	if modifiers.Shift {
		step = cmp.Or(10*snap, wideNudge3D)
	}
	way := sideways.Mul(math.Copysign(step, side) * to.X).Add(ahead.Mul(math.Copysign(step, up) * to.Y))
	was := vector3Of(inFloats(data.ValueIn(state.Components[i].Fields, api.PositionField)))
	now := onSteps(was.Add(way), was, cmp.Or(snap, 1e-6))
	p.m.session().Nudge(func() {
		_ = p.m.edit(scene.SetField{Entity: state.ID, Component: i, Field: api.PositionField, Value: valueOf(now)}) // edit shows the error
	})
	return true
}

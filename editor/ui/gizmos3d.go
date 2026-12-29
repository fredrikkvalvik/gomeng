package ui

import (
	"image/color"
	"math"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// The sizes of the grips in 3D, in points. They do not depend on how far away the entity is.
const (
	arrowFrom, arrowTo = 14, 76
	arrowHead          = 7
	ringSize           = 96
	// shortest is how much of an arrow must be seen, and flattest how much of the ground.
	// With less, a small step of the pointer would be a large one there.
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
	return slices.IndexFunc(state.Components, func(c protocol.ComponentState) bool { return c.Type == "Transform3D" })
}

// grips3D returns the parts that move or turn an entity in the 3D world.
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
	for _, axis := range scene.Axes() {
		speed, _ := f.Speed(axis)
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
		all = append(all, grip{gizmo: g, axis: axis, line: []api.Vec2{
			along(arrowFrom, 0), tip, along(to-arrowHead, arrowHead/2), tip, along(to-arrowHead, -arrowHead/2),
		}})
	}
	if f.Level() >= flattest {
		all = append(all, grip{gizmo: g, line: []api.Vec2{middle}})
	}
	return all
}

// dragged3D is dragged for the parts in 3D.
func (g grip) dragged3D(f *scene.Frame, from, to api.Vec2, scale float64) (api.Value, bool) {
	now, pixels := vector3Of(g.value), f.Pixels()
	step := stepFor(1 / (pixels * scale))
	switch {
	case g.kind == gizmoTurn3D:
		was, _, _ := f.Heading(from)
		is, _, ok := f.Heading(to)
		turned := now.Y + math.Remainder(is-was, 360)
		if near := roundTo(turned, turnStep); math.Abs(near-turned) <= turnPull {
			turned = near
		}
		now.Y = roundTo(turned, 1)
		return valueOf(now), ok
	case g.axis != (api.Vec3{}):
		was, _ := f.Along(g.axis, from)
		is, ok := f.Along(g.axis, to)
		if !ok || math.Abs(is-was)*pixels*scale > farthestPull {
			return api.Value{}, false
		}
		now = now.Add(g.axis.Mul(is - was))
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

// onSteps rounds the numbers of a place that have changed.
func onSteps(now, was api.Vec3, step float64) api.Vec3 {
	keep := func(now, was float64) float64 {
		if math.Abs(now-was) < 1e-9 {
			return was
		}
		return roundTo(now, step)
	}
	return api.Vec3{X: keep(now.X, was.X), Y: keep(now.Y, was.Y), Z: keep(now.Z, was.Z)}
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
	if state == nil || at == nil || at.Entity != state.ID || at.Outline == nil || at.Outline.Frame == nil {
		return false
	}
	i := transform3DOf(state)
	if i < 0 {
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
	step := nudgeStep3D
	if modifiers.Shift {
		step = wideNudge3D
	}
	way := sideways.Mul(math.Copysign(step, side) * to.X).Add(ahead.Mul(math.Copysign(step, up) * to.Y))
	was := vector3Of(inFloats(valueIn(state.Components[i].Fields, "Position")))
	now := onSteps(was.Add(way), was, 1e-6)
	_ = p.m.edit(scene.SetField{Entity: state.ID, Component: i, Field: "Position", Value: valueOf(now)}) // edit shows the error
	return true
}

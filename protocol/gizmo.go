package protocol

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// The methods here are for changing an entity by dragging something near it. They go
// by what the entity looks like, so parents that are turned, stretched or mirrored,
// cameras and projections need no thought.

// Beside returns the place on the game's screen that is offset away from the entity,
// counted like the positions of its siblings.
func (p *Placement) Beside(offset api.Vec2) api.Vec2 {
	at := p.Transform.Position
	at = api.Vec2{X: at.X + offset.X, Y: at.Y + offset.Y}
	if p.Outline != nil {
		at, _ = p.Outline.Beside.Apply(at)
		return at
	}
	return p.Parent.Apply(at)
}

// Offset is the way back from Beside. It is false if the parent is flat.
func (p *Placement) Offset(at api.Vec2) (api.Vec2, bool) {
	var on api.Vec2
	if p.Outline != nil {
		var ok bool
		if on, ok = p.Outline.Beside.Undo(at); !ok {
			return api.Vec2{}, false
		}
	} else {
		inverse, ok := p.Parent.Inverse()
		if !ok {
			return api.Vec2{}, false
		}
		on = inverse.Apply(at)
	}
	return api.Vec2{X: on.X - p.Transform.Position.X, Y: on.Y - p.Transform.Position.Y}, true
}

// Pixels is how long a step of the position looks on the game's screen, in the direction
// where it is longest.
func (p *Placement) Pixels() float64 {
	if p.Outline == nil {
		return max(math.Hypot(p.Parent.A, p.Parent.B), math.Hypot(p.Parent.C, p.Parent.D))
	}
	const step = 1e-4 // with perspective, a long one would look different from here to there
	from, right, down := p.Beside(api.Vec2{}), p.Beside(api.Vec2{X: step}), p.Beside(api.Vec2{Y: step})
	return max(math.Hypot(right.X-from.X, right.Y-from.Y), math.Hypot(down.X-from.X, down.Y-from.Y)) / step
}

// Seen returns where something is on the game's screen, from pixels relative to the entity,
// before its own scale and rotation. It is the way back from Within.
func (p *Placement) Seen(at api.Vec2) api.Vec2 {
	if p.Outline != nil {
		at, _ = p.Outline.Plane.Apply(at)
		return at
	}
	return p.Look.Apply(at)
}

// Within returns a place on the game's screen in pixels relative to the entity, before
// its own scale and rotation. It is false if the entity is flat.
func (p *Placement) Within(at api.Vec2) (api.Vec2, bool) {
	if p.Outline != nil {
		return p.Outline.Plane.Undo(at)
	}
	inverse, ok := p.Look.Inverse()
	return inverse.Apply(at), ok
}

// Inside returns the matrix from the positions of the entity's children to the game's screen,
// in 2D.
func (p *Placement) Inside() scene.Matrix {
	return p.Parent.Mul(p.Transform.Matrix()).Mul(p.Grid)
}

// Turned is the rotation of the entity after the pointer goes from one place on the
// screen to another. It is false if the entity is flat.
func (p *Placement) Turned(from, to api.Vec2) (float64, bool) {
	now := p.Transform
	angle := func(at api.Vec2) float64 {
		in, _ := p.Within(at)
		return math.Atan2(in.Y*now.Scale.Y, in.X*now.Scale.X) * 180 / math.Pi
	}
	_, ok := p.Within(from)
	return now.Rotation + math.Remainder(angle(to)-angle(from), 360), ok
}

// Scaled is the scale of the entity after a point of it, in pixels relative to the
// entity, goes to another. Where the point has a zero, that scale stays.
func (p *Placement) Scaled(from, to api.Vec2) api.Vec2 {
	scale := p.Transform.Scale
	if from.X != 0 {
		scale.X *= to.X / from.X
	}
	if from.Y != 0 {
		scale.Y *= to.Y / from.Y
	}
	return scale
}

// FromMap returns where a place on the entity's map is on the game's screen, in pixels as
// the map counts them. It is false if that cannot be seen.
func (p *Placement) FromMap(at api.Vec2) (api.Vec2, bool) {
	if p.Outline != nil {
		return p.Outline.Plane.Apply(p.Grid.Apply(at))
	}
	return p.Look.Mul(p.Grid).Apply(at), true
}

// ToMap is the way back from FromMap. It is false if there is no such place.
func (p *Placement) ToMap(at api.Vec2) (api.Vec2, bool) {
	if p.Outline == nil {
		inverse, ok := p.Look.Mul(p.Grid).Inverse()
		return inverse.Apply(at), ok
	}
	inverse, ok := p.Grid.Inverse()
	on, seen := p.Outline.Plane.Undo(at)
	return inverse.Apply(on), ok && seen
}

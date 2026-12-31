package ui

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// While the user turns something, it depends on how far the pointer is from its middle
// where it stops: the closer, the larger the steps. That needs no switch.

// leastDial is the least radius of a dial, in points. In a smaller one, the zones would be
// hard to hit.
const leastDial = 60

// zoneAt returns which of the api.TurnZones the pointer is in, or how many there are if it is
// outside of them.
func zoneAt(away, radius float64) int {
	for i, zone := range api.TurnZones {
		if away <= zone.Until*radius {
			return i
		}
	}
	return len(api.TurnZones)
}

// turnTo returns the rotation that is meant with one, while the pointer is that far away.
func turnTo(degrees, away, radius float64) float64 {
	if zone := zoneAt(away, radius); zone < len(api.TurnZones) {
		return roundTo(degrees, api.TurnZones[zone].Step)
	}
	return roundTo(degrees, min(1, stepFor(180/math.Pi/away))) // what a point makes there
}

// dial is where the user turns something: around a middle, in the panel.
type dial struct {
	radius float64
	// heading returns the direction in degrees, and how far away in points, of a place on
	// the game's screen. on is the way back, but to the panel. They are false for a place
	// that is not seen.
	heading func(at api.Vec2) (degrees, away float64, ok bool)
	on      func(degrees, away float64) (api.Vec2, bool)
	// zero returns the direction of an angle of 0, if the user has begun to drag in another one.
	zero func(began float64) float64
}

// dial returns where a grip that turns something is dragged around.
func (g grip) dial(at *protocol.Placement, shown placedPicture) dial {
	in := func(p api.Vec2) api.Vec2 {
		x, y := shown.fromScreen(p)
		return api.Vec2{X: x, Y: y}
	}
	if g.kind == gizmoTurn3D {
		f := at.Outline.Frame
		long := f.Pixels() * shown.scale
		return dial{
			radius: ringSize,
			heading: func(at api.Vec2) (float64, float64, bool) {
				degrees, away, ok := f.Heading(at)
				return degrees, away * long, ok
			},
			on: func(degrees, away float64) (api.Vec2, bool) {
				sin, cos := math.Sincos(degrees * math.Pi / 180)
				p, ok := f.Parent.See(f.Transform.Position.Add(api.Vec3{X: cos, Z: -sin}.Mul(away / long)))
				return in(p), ok
			},
			zero: func(began float64) float64 { return began - vector3Of(g.value).Y },
		}
	}
	if g.turns {
		long := at.Pixels() * shown.scale
		return dial{
			radius: vectorOf(g.value).Length() * long,
			heading: func(p api.Vec2) (float64, float64, bool) {
				to, ok := at.Offset(p)
				return to.Angle(), to.Length() * long, ok
			},
			on: func(degrees, away float64) (api.Vec2, bool) {
				return in(at.Beside(api.Vec2{X: away / long}.Rotated(degrees))), true
			},
			zero: func(float64) float64 { return 0 },
		}
	}
	middle := at.Beside(api.Vec2{})
	return dial{
		radius: g.radius,
		heading: func(at api.Vec2) (float64, float64, bool) {
			return math.Atan2(at.Y-middle.Y, at.X-middle.X) * 180 / math.Pi, distance(at, middle) * shown.scale, true
		},
		on: func(degrees, away float64) (api.Vec2, bool) {
			sin, cos := math.Sincos(degrees * math.Pi / 180)
			on := in(middle)
			return api.Vec2{X: on.X + cos*away, Y: on.Y + sin*away}, true
		},
		zero: func(began float64) float64 { return began - g.value.Float },
	}
}

// turnedTo returns the angle that a tool makes of the place that a handle is dragged to, if the
// handle turns.
func (g grip) turnedTo(place api.Value) api.Value {
	to, step := vectorOf(place), 1.
	if format(place) != format(g.value) { // or else it can be between two steps
		step = api.TurnStep(to.Length() / vectorOf(g.value).Length())
	}
	return valueOf(roundTo(to.Angle(), step))
}

// paintDial shows the zones of a dial, and where it stops in the one that the pointer is in.
// from is where the user began to drag, on the game's screen.
func (p *gripped) paintDial(r *fluidui.Renderer, panel fluidui.Rect, g *grip, from api.Vec2) {
	d := g.dial(p.placeOf(g.gizmo), p.shown)
	at := func(degrees, away float64) ([2]float64, bool) {
		on, ok := d.on(degrees, away)
		return [2]float64{panel.X + on.X, panel.Y + on.Y}, ok
	}
	began, _, ok := d.heading(from)
	_, away, some := d.heading(p.shown.toScreen(p.hoveredAt.X, p.hoveredAt.Y))
	if !ok || !some {
		return
	}
	now := zoneAt(away, d.radius)
	faint := func(ink color.NRGBA) color.Color { ink.A /= 3; return ink }
	for i, zone := range api.TurnZones {
		ink := faint(r.Theme.Ring)
		if i == now {
			ink = r.Theme.Ring
		}
		const points = 64
		var circle [][2]float64
		for i := range points + 1 {
			if on, ok := at(360*float64(i)/points, zone.Until*d.radius); ok {
				circle = append(circle, on)
			}
		}
		if len(circle) > 1 {
			r.Stroke(circle, 1, ink)
		}
		if i != now {
			continue
		}
		zero := d.zero(began)
		for turn := 0.; turn < 360; turn += zone.Step {
			inner, ok := at(zero+turn, zone.Until*d.radius-6)
			outer, some := at(zero+turn, zone.Until*d.radius)
			if ok && some {
				r.Stroke([][2]float64{inner, outer}, 1.5, ink)
			}
		}
	}
}

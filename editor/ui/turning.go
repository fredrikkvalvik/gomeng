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

// turnZones are the steps in degrees, from the inside. Each goes up to a part of the radius
// of the dial. Outside of them, it turns freely.
var turnZones = []struct{ until, step float64 }{{0.35, 90}, {0.8, 15}, {1.2, 5}}

// leastDial is the least radius of a dial, in points. In a smaller one, the zones would be
// hard to hit.
const leastDial = 60

// zoneAt returns which of turnZones the pointer is in, or how many there are if it is
// outside of them.
func zoneAt(away, radius float64) int {
	for i, zone := range turnZones {
		if away <= zone.until*radius {
			return i
		}
	}
	return len(turnZones)
}

// turnTo returns the rotation that is meant with one, while the pointer is that far away.
func turnTo(degrees, away, radius float64) float64 {
	if zone := zoneAt(away, radius); zone < len(turnZones) {
		return roundTo(degrees, turnZones[zone].step)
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
	degrees func(v api.Value) float64 // reads the value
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
			degrees: func(v api.Value) float64 { return vector3Of(v).Y },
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
		degrees: func(v api.Value) float64 { return v.Float },
	}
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
	for i, zone := range turnZones {
		ink := faint(r.Theme.Ring)
		if i == now {
			ink = r.Theme.Ring
		}
		const points = 64
		var circle [][2]float64
		for i := range points + 1 {
			if on, ok := at(360*float64(i)/points, zone.until*d.radius); ok {
				circle = append(circle, on)
			}
		}
		if len(circle) > 1 {
			r.Stroke(circle, 1, ink)
		}
		if i != now {
			continue
		}
		zero := began - d.degrees(g.value) // where the pointer is for a rotation of 0
		for turn := 0.; turn < 360; turn += zone.step {
			inner, ok := at(zero+turn, zone.until*d.radius-6)
			outer, some := at(zero+turn, zone.until*d.radius)
			if ok && some {
				r.Stroke([][2]float64{inner, outer}, 1.5, ink)
			}
		}
	}
}

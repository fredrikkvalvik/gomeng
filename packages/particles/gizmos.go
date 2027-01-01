package particles

import (
	"math"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// The handles that there is one of.
const (
	tipHandle      script.MarkName = "Tip" // of the cone
	upHandle       script.MarkName = "Up"  // the next two turn the cone in 3D
	sidewaysHandle script.MarkName = "Sideways"
	cornerHandle   script.MarkName = "Corner" // of the Area in 3D

	sideHandle script.MarkName = "Side" // of the Size, like the next one
	topHandle  script.MarkName = "Top"
	endHandle  script.MarkName = "End" // of how large a particle is at the end

	pullHandle script.MarkName = "Pull" // of the Gravity
)

// coneSide returns the handle of a side of the cone.
func coneSide(i int) script.MarkName { return script.NewMarkName("Side " + strconv.Itoa(i+1)) }

// flat is the plane of a 2D preview, for square handles.
var flat = script.Plane{X: script.Vec3{X: 1}, Y: script.Vec3{Y: 1}}

// shapeStart draws where the particles of a 2D part begin and where they fly to, with handles: a box
// for the Area, and a cone as wide as the Spread. The cone is as long as the way of a particle in its
// Lifetime, without Gravity, so its tip has the Direction and the Speed.
func shapeStart(t *script.Tool, p *Part) {
	reachPerSpeed := p.reachPerSpeed()
	// The order of the handles does not matter: only one is dragged at a time, and what is shown
	// afterwards is from a new run of the tool.
	tip := wayOf(p).Mul(p.Speed * reachPerSpeed)
	if g := t.Handle(tipHandle, tip); g.Moved {
		p.aim(g.At, reachPerSpeed)
	}
	if p.Speed > 0 { // or else all of these are in one place
		// They are not at the end of the sides, so that a cone without a Spread can be opened too.
		const along = 0.8
		plane := p.planes(false)[0]
		for i, side := range []float64{-1, 1} {
			if angle, moved := t.Turn(coneSide(i), plane, side*p.Spread, tip.Length()*along); moved {
				p.Spread = math.Abs(angle)
			}
		}
	}
	for i, corner := range []script.Vec2{{X: -1, Y: -1}, {X: 1, Y: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}} {
		g := t.HandleOn(script.NewMarkName("Corner "+strconv.Itoa(i+1)), flat, script.Vec2{X: corner.X * p.Area.X / 2, Y: corner.Y * p.Area.Y / 2}, true)
		if g.Moved {
			p.Area.X, p.Area.Y = short(2*math.Abs(g.At.X)), short(2*math.Abs(g.At.Y))
		}
	}
	drawStart(t, p, tip)
}

func drawStart(t *script.Tool, p *Part, tip script.Vec2) {
	half := script.Vec2{X: p.Area.X / 2, Y: p.Area.Y / 2}
	t.Line("Box", []script.Vec2{half.Mul(-1), {X: half.X, Y: -half.Y}, half, {X: -half.X, Y: half.Y}, half.Mul(-1)})
	if tip.Length() == 0 {
		return
	}
	t.Line("Cone", p.outline(tip))
	const dots = 12
	var middle []script.Vec2
	for i := range dots {
		middle = append(middle, tip.Mul(float64(i)/dots))
	}
	t.Dots(middle)
}

// outline returns the line around a flat cone that is as wide as the Spread.
func (p *Part) outline(tip script.Vec2) (cone []script.Vec2) {
	const steps = 48
	if p.Spread < 180 { // all around has no sides
		cone = append(cone, script.Vec2{})
	}
	for i := range steps + 1 {
		cone = append(cone, tip.Rotated(p.Spread*(2*float64(i)/steps-1)))
	}
	if p.Spread < 180 {
		cone = append(cone, script.Vec2{})
	}
	return cone
}

// reachPerSpeed returns how far a particle gets in its Lifetime with a Speed of 1, without
// Gravity.
func (p *Part) reachPerSpeed() float64 {
	if goes := (preparedPart{Part: p}).step(p.Lifetime, false).goes; goes > 0 {
		return goes
	}
	return 1 // so that there is something to drag
}

// planes returns planes through the middle of the cone, whose X is the Direction. In 3D there are
// two that cross each other, so that one of them always faces the user.
func (p *Part) planes(in3D bool) []script.Plane {
	if in3D {
		way := wayOf3D(p)
		one, other := across(way)
		return []script.Plane{{X: way, Y: one}, {X: way, Y: other}}
	}
	way := wayOf(p)
	beside := way.Rotated(90)
	return []script.Plane{{X: script.Vec3{X: way.X, Y: way.Y}, Y: script.Vec3{X: beside.X, Y: beside.Y}}}
}

// wayOf returns the direction of a 2D part, with a length of 1.
func wayOf(p *Part) script.Vec2 {
	way := script.Vec2{X: p.Direction.X, Y: p.Direction.Y}
	if way.Length() == 0 {
		return script.Vec2{X: 1}
	}
	return way.Unit()
}

// aim gives a part the Direction and the Speed that lead to a place. The Direction is a whole number
// of degrees, and stays the same while only the Speed changes. reachPerSpeed is how far a particle
// gets with a Speed of 1.
func (p *Part) aim(at script.Vec2, reachPerSpeed float64) {
	p.Speed = short(at.Length() / reachPerSpeed)
	if at.Length() == 0 || math.Abs(between(wayOf(p), at)) < 0.5 {
		return
	}
	way := script.Vec2{X: 1}.Rotated(math.Round(at.Angle()))
	p.Direction.X, p.Direction.Y = exact(way.X), exact(way.Y)
}

// exact returns a number of a Direction as it is stored.
func exact(v float64) float64 {
	return math.Round(v*1000)/1000 + 0 // which makes a 0 of the -0 that Round has for some
}

// between returns how many degrees one has to turn from a direction to another, from -180 to 180.
func between(from, to script.Vec2) float64 { return to.Rotated(-from.Angle()).Angle() }

// short returns a number with at most three digits that are not zeros at its end, because nobody
// can drag more exactly.
func short(v float64) float64 {
	if v == 0 {
		return 0
	}
	step := math.Pow(10, math.Floor(math.Log10(math.Abs(v)))-2)
	if step < 1 {
		return math.Round(v*math.Round(1/step)) / math.Round(1/step) // or 0.1 gets many digits
	}
	return math.Round(v/step) * step
}

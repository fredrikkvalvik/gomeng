package particles

import (
	"math"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// shapeStart3D is shapeStart for a part in the 3D world. Its cone is the flat one twice, on two
// planes through the middle that cross each other, so that one of them always faces the user.
func shapeStart3D(t *script.Tool, p *Part) {
	reachPerSpeed, way := p.reachPerSpeed(), wayOf3D(p)
	far := p.Speed * reachPerSpeed
	if g := t.Handle3D("Tip", way.Mul(far)); g.Moved {
		p.aim3D(g.At, reachPerSpeed)
	}
	one, other := across(way)
	planes := []script.Plane{{X: way, Y: one}, {X: way, Y: other}}
	if p.Speed > 0 {
		for i, plane := range planes {
			// With a Spread of 0 or 180, the two of a plane are in one place, and do the same. Those
			// of the other plane are beside them.
			along := script.Vec2{X: far * (0.8 - 0.2*float64(i))}
			for j, side := range []float64{-1, 1} {
				g := t.HandleOn("Side "+strconv.Itoa(2*i+j+1), plane, along.Rotated(side*p.Spread), false)
				if g.Moved && g.At.Length() > 0 {
					p.Spread = script.StopTurn(math.Abs(g.At.Angle()), g.At.Length()/along.Length())
				}
			}
		}
	}
	p.stretch(t)
	drawStart3D(t, p, planes, far)
}

// stretch shows a handle for the Area. It is outside of a lower corner of the box by half a
// particle, which is as far as the picture of one goes that begins there. On the corner, it would
// be in one place with the tip of the cone if both the Area and the Speed are 0.
func (p *Part) stretch(t *script.Tool) {
	gap := max(p.Size.X, p.Size.Y) / 2
	at := script.Vec3{X: p.Area.X/2 + gap, Y: -p.Area.Y/2 - gap, Z: -p.Area.Z/2 - gap}
	g := t.Handle3D("Corner", at)
	if !g.Moved {
		return
	}
	pull := func(size *float64, was, now float64) {
		if now != was { // or a number that somebody has typed would be rounded
			*size = short(2 * max(0, now-gap))
		}
	}
	pull(&p.Area.X, at.X, g.At.X)
	pull(&p.Area.Y, -at.Y, -g.At.Y)
	pull(&p.Area.Z, -at.Z, -g.At.Z)
}

func drawStart3D(t *script.Tool, p *Part, planes []script.Plane, far float64) {
	half := p.Area.Mul(0.5)
	corners := []script.Vec2{{X: -half.X, Y: -half.Z}, {X: half.X, Y: -half.Z}, {X: half.X, Y: half.Z}, {X: -half.X, Y: half.Z}}
	var bottom, top []script.Vec3
	for i := range len(corners) + 1 {
		at := corners[i%len(corners)]
		bottom = append(bottom, script.Vec3{X: at.X, Y: -half.Y, Z: at.Y})
		top = append(top, script.Vec3{X: at.X, Y: half.Y, Z: at.Y})
	}
	t.Line3D("Bottom", bottom)
	t.Line3D("Top", top)
	for i := range corners {
		t.Line3D("Edge "+strconv.Itoa(i+1), []script.Vec3{bottom[i], top[i]})
	}
	if far == 0 {
		return
	}
	for i, plane := range planes {
		t.Line3D("Cone "+strconv.Itoa(i+1), on(plane, p.outline(script.Vec2{X: far})))
	}
	t.Line3D("Rim", p.rim(planes, far))
	const dots = 12
	var middle []script.Vec3
	for i := range dots {
		middle = append(middle, planes[0].At(far*float64(i)/dots, 0))
	}
	t.Dots3D(middle)
}

// rim returns the circle around the open end of the cone, or around the middle of a ball.
func (p *Part) rim(planes []script.Plane, far float64) []script.Vec3 {
	const steps = 48
	side := script.Vec2{X: far}.Rotated(p.Spread)
	if p.Spread >= 180 {
		side = script.Vec2{Y: far}
	}
	var circle []script.Vec2
	for i := range steps + 1 {
		circle = append(circle, script.Vec2{X: side.Y}.Rotated(360*float64(i)/steps))
	}
	return on(script.Plane{Middle: planes[0].At(side.X, 0), X: planes[0].Y, Y: planes[1].Y}, circle)
}

// on returns where places on a plane are.
func on(plane script.Plane, flat []script.Vec2) (all []script.Vec3) {
	for _, at := range flat {
		all = append(all, plane.At(at.X, at.Y))
	}
	return all
}

// wayOf3D returns the direction of a 3D part, with a length of 1.
func wayOf3D(p *Part) script.Vec3 {
	if p.Direction.Length() == 0 {
		return script.Vec3{Z: 1}
	}
	return p.Direction.Unit()
}

// across returns two directions that are square to one and to each other. All have a length of 1.
func across(way script.Vec3) (one, other script.Vec3) {
	one = way.Cross(script.Vec3{Y: 1})
	if one.Length() < 0.1 {
		one = way.Cross(script.Vec3{X: 1})
	}
	one = one.Unit()
	return one, way.Cross(one)
}

// aim3D is aim for a part in the 3D world. How far the Direction goes around and how far up are
// both a whole number of degrees.
func (p *Part) aim3D(at script.Vec3, reachPerSpeed float64) {
	p.Speed = short(at.Length() / reachPerSpeed)
	was := wayOf3D(p)
	turned := script.Vec2{X: was.Dot(at), Y: was.Cross(at).Length()}.Angle()
	if at.Length() == 0 || turned < 0.5 {
		return
	}
	level := script.Vec2{X: at.X, Y: at.Z}
	around := script.Vec2{X: 1}.Rotated(math.Round(level.Angle()))
	up := script.Vec2{X: 1}.Rotated(math.Round(script.Vec2{X: level.Length(), Y: at.Y}.Angle()))
	p.Direction = script.Vec3{X: exact(around.X * up.X), Y: exact(up.Y), Z: exact(around.Y * up.X)}
}

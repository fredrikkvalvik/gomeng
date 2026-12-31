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
	if to, moved := t.HandleAlong("Tip", script.Vec3{}, way, far); moved {
		p.Speed = short(max(0, to) / reachPerSpeed)
	}
	one, other := across(way)
	planes := []script.Plane{{X: way, Y: one}, {X: way, Y: other}}
	if far > 0 {
		p.turn(t, way, far)
		for i, plane := range planes {
			// With a Spread of 0 or 180, the two of a plane are in one place, and do the same. Those
			// of the other plane are beside them.
			along := 0.8 - 0.2*float64(i)
			for j, side := range []float64{-1, 1} {
				if angle, moved := t.Turn("Side "+strconv.Itoa(2*i+j+1), plane, side*p.Spread, far*along); moved {
					p.Spread = math.Abs(angle)
				}
			}
		}
	}
	p.stretch(t)
	drawStart3D(t, p, planes, far)
}

// turn shows two handles that turn the cone: one up and down, also over the top, and one sideways.
// They are past the end of the cone and beside its arrow, each on a short arc that it goes along.
// Their angles count from what is level, so that the steps stop there and at straight up. Only
// sideways from a slope, they count from where the cone is; level is then a quarter of a circle away.
func (p *Part) turn(t *script.Tool, way script.Vec3, far float64) {
	const past, beside, halfArc = 1.2, 30, 12
	right, _ := across(way)
	up := script.Plane{X: script.Vec3{Y: 1}.Cross(right), Y: script.Vec3{Y: 1}}
	sideways := script.Plane{X: way, Y: right}
	if way.Y == 0 {
		sideways = script.Plane{X: script.Vec3{X: 1}, Y: script.Vec3{Z: 1}}
	}
	for _, by := range []struct {
		name  string
		plane script.Plane
	}{{"Up", up}, {"Sideways", sideways}} {
		// The plane of the handle is turned, so that its angle is that of the cone.
		x := script.Vec2{X: 1}.Rotated(beside)
		y := x.Rotated(90)
		plane := script.Plane{X: by.plane.At(x.X, x.Y), Y: by.plane.At(y.X, y.Y)}
		ahead, aside, _ := by.plane.Steps(way)
		angle := script.Vec2{X: ahead, Y: aside}.Angle()
		if turned, moved := t.Turn(by.name, plane, angle, far*past); moved {
			to := script.Vec2{X: 1}.Rotated(turned)
			at := by.plane.At(to.X, to.Y)
			p.Direction = script.Vec3{X: exact(at.X), Y: exact(at.Y), Z: exact(at.Z)}
		}
		const steps = 8
		var arc []script.Vec2
		for i := range steps + 1 {
			arc = append(arc, script.Vec2{X: far * past}.Rotated(angle+halfArc*(2*float64(i)/steps-1)))
		}
		t.Line3D(by.name+" Arc", on(plane, arc))
	}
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

// across returns two directions that are square to one and to each other. All have a length of 1,
// and the first is level.
func across(way script.Vec3) (one, other script.Vec3) {
	one = way.Cross(script.Vec3{Y: 1})
	if one.Length() == 0 { // straight up or down
		one = way.Cross(script.Vec3{X: 1})
	}
	one = one.Unit()
	return one, way.Cross(one)
}

package particles

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// The gizmos of the section Movement are the same in 2D and in 3D: a flat place has a Z of 0.

// shapeMovement draws the paths that particles take in their Lifetime, with a handle at the end of
// the one in the middle, for the Gravity. That goes only up and down, and a line leads to it from
// where the path would end without Gravity.
func shapeMovement(t *script.Tool, p *Part, in3D bool) {
	// How far a Gravity of 1 pulls a particle.
	pull := preparedPart{Part: &Part{Slowdown: p.Slowdown, Gravity: 1}}.step(p.Lifetime, in3D).fall
	if pull.Length() == 0 {
		return // there is no Lifetime
	}
	straight, way, gravity := p.end(in3D).Sub(pull.Mul(p.Gravity)), pull, p.Gravity
	if p.end(in3D).Dot(pull) < 0 {
		way, gravity = pull.Mul(-1), -p.Gravity // or the arrow would cover the end of the path
	}
	if far, moved := t.HandleAlong(pullHandle, straight, way, gravity*pull.Length()); moved {
		// It stops at 0 close to the straight end, which nobody could find otherwise.
		if near := 0.05 * max(straight.Length(), pull.Mul(p.Gravity).Length()); math.Abs(far) < near {
			far = 0
		}
		p.Gravity = short(far / pull.Dot(way.Unit()))
	}
	t.Line3D("Straight to End", []script.Vec3{straight, p.end(in3D)})

	// The dots of a path are at equal times, so they are far apart where particles are fast.
	const dots = 16
	middle, sides := p.ways(in3D)
	t.Dots3D(p.path(middle, dots, in3D))
	for _, way := range sides {
		t.Dots3D(p.path(way, dots/2, in3D))
	}
}

// ways returns the directions in the middle and at the sides of the Spread. All around has no
// sides, so there they are as far from the middle as from each other.
func (p *Part) ways(in3D bool) (middle script.Vec3, sides []script.Vec3) {
	planes, spread := p.planes(in3D), p.Spread
	if spread >= 180 {
		spread = 120
	}
	if spread > 0 {
		for _, plane := range planes {
			for _, side := range []float64{-1, 1} {
				way := script.Vec2{X: 1}.Rotated(side * spread)
				sides = append(sides, plane.At(way.X, way.Y))
			}
		}
	}
	return planes[0].X, sides
}

// path returns where a particle is at some times of its Lifetime, the last of which is its end.
func (p *Part) path(way script.Vec3, times int, in3D bool) (all []script.Vec3) {
	for i := range times {
		all = append(all, p.after(p.Lifetime*float64(i+1)/float64(times), way, in3D))
	}
	return all
}

// end returns where the path in the middle ends.
func (p *Part) end(in3D bool) script.Vec3 { return p.after(p.Lifetime, p.planes(in3D)[0].X, in3D) }

// after returns where a particle is that began in the middle some seconds ago. way has a length of 1.
func (p *Part) after(seconds float64, way script.Vec3, in3D bool) script.Vec3 {
	s := preparedPart{Part: p}.step(seconds, in3D)
	return way.Mul(p.Speed * s.goes).Add(s.fall)
}

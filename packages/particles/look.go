package particles

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// shapeLook draws a frame with the Size of a particle where the particles begin, and one as large as
// they are at the end where the path in the middle ends. Both face the user, as particles do. Arrows
// change them: one to a side and one up for the first, and one to the opposite corner for the second.
// So both can be used when they are in one place.
func shapeLook(t *script.Tool, p *Part, in3D bool) {
	start := script.FacingPlane(script.Vec3{})
	if to, moved := t.HandleAlongOn(sideHandle, start, script.Vec2{X: 1}, p.Size.X/2); moved {
		p.Size.X = short(2 * max(0, to))
	}
	if to, moved := t.HandleAlongOn(topHandle, start, script.Vec2{Y: 1}, p.Size.Y/2); moved {
		p.Size.Y = short(2 * max(0, to))
	}
	end := script.FacingPlane(p.end(in3D))
	corner := p.Size.Mul(-0.5)
	if far := corner.Length(); far > 0 { // or nothing can be seen of the particles
		if to, moved := t.HandleAlongOn(endHandle, end, corner, p.sizeAt(1)*far); moved {
			p.endWith(short(max(0, to) / far))
		}
	}
	t.LineOn("Frame", start, frame(p.Size))
	t.LineOn("End Frame", end, frame(p.Size.Mul(p.sizeAt(1))))
}

// frame returns the line around something of a size.
func frame(size script.Vec2) []script.Vec2 {
	x, y := size.X/2, size.Y/2
	return []script.Vec2{{X: -x, Y: -y}, {X: x, Y: -y}, {X: x, Y: y}, {X: -x, Y: y}, {X: -x, Y: -y}}
}

// endWith changes how large a particle is at the end of its life, compared with its Size.
func (p *Part) endWith(size float64) {
	curve := slices.Clone(p.SizeOverLife)
	if len(curve) == 0 {
		curve = script.Curve{{Value: 1}, {At: 1, Value: 1}}
	}
	curve[len(curve)-1].Value = size
	p.SizeOverLife = curve
}

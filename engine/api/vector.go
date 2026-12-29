package api

import "math"

// Vec2 is a 2D point or direction. Positions are in units of the world, or in
// pixels of the game's screen on what is Fixed.
type Vec2 struct{ X, Y float64 }

// Add returns the place that is o away from v.
func (v Vec2) Add(o Vec2) Vec2 { return Vec2{v.X + o.X, v.Y + o.Y} }

// Sub returns the way from o to v.
func (v Vec2) Sub(o Vec2) Vec2 { return Vec2{v.X - o.X, v.Y - o.Y} }

// Mul returns v with its length multiplied.
func (v Vec2) Mul(by float64) Vec2 { return Vec2{v.X * by, v.Y * by} }

// Dot returns how far v goes in the direction of o, times the length of o.
func (v Vec2) Dot(o Vec2) float64 { return v.X*o.X + v.Y*o.Y }

// Length returns how long v is.
func (v Vec2) Length() float64 { return math.Hypot(v.X, v.Y) }

// Unit returns v with the length 1. A v without a length stays as it is.
func (v Vec2) Unit() Vec2 {
	if length := v.Length(); length > 0 {
		return v.Mul(1 / length)
	}
	return v
}

// Limit returns v, but not longer than most.
func (v Vec2) Limit(most float64) Vec2 {
	if length := v.Length(); length > most {
		return v.Mul(most / length)
	}
	return v
}

// Distance returns how far two places are from each other.
func (v Vec2) Distance(to Vec2) float64 { return to.Sub(v).Length() }

// Mix returns the place that is a part t of the way to another.
func (v Vec2) Mix(to Vec2, t float64) Vec2 { return v.Add(to.Sub(v).Mul(t)) }

// Toward returns the place that is a step closer to another. It never goes past, and
// is exactly the other place once it is there.
func (v Vec2) Toward(to Vec2, step float64) Vec2 {
	left := v.Distance(to)
	if left <= step || left == 0 {
		return to
	}
	return v.Mix(to, step/left)
}

// Angle returns the direction of v in degrees, clockwise from the right, as a Rotation
// is. A v without a length has the angle 0.
func (v Vec2) Angle() float64 { return degrees(math.Atan2(v.Y, v.X)) }

// Rotated returns v turned clockwise.
func (v Vec2) Rotated(degrees float64) Vec2 {
	sin, cos := math.Sincos(radians(degrees))
	return Vec2{v.X*cos - v.Y*sin, v.X*sin + v.Y*cos}
}

// Vec3 is a place or a direction in three dimensions. X goes to the right, Y up, and Z
// towards the viewer. One unit is a metre.
type Vec3 struct{ X, Y, Z float64 }

// Add returns the place that is o away from v.
func (v Vec3) Add(o Vec3) Vec3 { return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }

// Sub returns the way from o to v.
func (v Vec3) Sub(o Vec3) Vec3 { return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }

// Mul returns v with its length multiplied.
func (v Vec3) Mul(by float64) Vec3 { return Vec3{v.X * by, v.Y * by, v.Z * by} }

// Dot returns how far v goes in the direction of o, times the length of o.
func (v Vec3) Dot(o Vec3) float64 { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

// Cross returns the direction that is at a right angle to both.
func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{v.Y*o.Z - v.Z*o.Y, v.Z*o.X - v.X*o.Z, v.X*o.Y - v.Y*o.X}
}

// Length returns how long v is.
func (v Vec3) Length() float64 { return math.Sqrt(v.Dot(v)) }

// Unit returns v with the length 1. A v without a length stays as it is.
func (v Vec3) Unit() Vec3 {
	if length := v.Length(); length > 0 {
		return v.Mul(1 / length)
	}
	return v
}

// Limit returns v, but not longer than most.
func (v Vec3) Limit(most float64) Vec3 {
	if length := v.Length(); length > most {
		return v.Mul(most / length)
	}
	return v
}

// Distance returns how far two places are from each other.
func (v Vec3) Distance(to Vec3) float64 { return to.Sub(v).Length() }

// Mix returns the place that is a part t of the way to another.
func (v Vec3) Mix(to Vec3, t float64) Vec3 { return v.Add(to.Sub(v).Mul(t)) }

// Toward returns the place that is a step closer to another. It never goes past, and
// is exactly the other place once it is there.
func (v Vec3) Toward(to Vec3, step float64) Vec3 {
	left := v.Distance(to)
	if left <= step || left == 0 {
		return to
	}
	return v.Mix(to, step/left)
}

func degrees(radians float64) float64 { return radians * 180 / math.Pi }

func radians(degrees float64) float64 { return degrees * math.Pi / 180 }

package api

import "math"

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

// Transform3D puts the entity in the 3D world. Its position, rotation and scale in 2D do
// not count then. It can only move with another entity that is in the 3D world too.
type Transform3D struct {
	Position Vec3 // relative to the parent, if the entity has one
	// Rotation is in degrees around each axis. A larger Y turns to the left, a larger X
	// tilts up what looks along -Z, and a larger Z leans to the left. Y counts after X,
	// and X after Z.
	Rotation Vec3
	Scale    Vec3
}

// LookAt turns a camera or a light towards a place, counted like its Position.
func (t *Transform3D) LookAt(place Vec3) {
	way := place.Sub(t.Position)
	if way.Length() == 0 {
		return
	}
	flat := math.Hypot(way.X, way.Z)
	t.Rotation = Vec3{X: degrees(math.Atan2(way.Y, flat))}
	if flat > 0 {
		t.Rotation.Y = degrees(math.Atan2(-way.X, -way.Z))
	}
}

// TurnTo turns the front of a model towards a place, counted like its Position. It stays
// upright. The front of a model looks along Z, but a camera and a light look along -Z.
func (t *Transform3D) TurnTo(place Vec3) {
	if way := place.Sub(t.Position); way.X != 0 || way.Z != 0 {
		t.Rotation = Vec3{Y: degrees(math.Atan2(way.X, way.Z))}
	}
}

func degrees(radians float64) float64 { return radians * 180 / math.Pi }

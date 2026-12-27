package scene

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Transform places an entity relative to its parent, or in the scene if it has
// none. It is the only place a position is stored.
type Transform struct {
	Position api.Vec2
	Rotation float64 // degrees, clockwise
	Scale    api.Vec2
}

// NewTransform returns a transform that changes nothing.
func NewTransform() Transform { return Transform{Scale: api.Vec2{X: 1, Y: 1}} }

// Matrix returns the transform as a matrix: scale, then rotate, then move.
func (t Transform) Matrix() Matrix {
	sin, cos := math.Sincos(t.Rotation * math.Pi / 180)
	return Matrix{
		A: cos * t.Scale.X, C: -sin * t.Scale.Y, X: t.Position.X,
		B: sin * t.Scale.X, D: cos * t.Scale.Y, Y: t.Position.Y,
	}
}

// Matrix is a 2D affine transform. It maps a point (x, y) to
// (A*x + C*y + X, B*x + D*y + Y).
type Matrix struct{ A, B, C, D, X, Y float64 }

// Mul returns the matrix that applies n first, then m.
func (m Matrix) Mul(n Matrix) Matrix {
	origin := m.Apply(api.Vec2{X: n.X, Y: n.Y})
	return Matrix{
		A: m.A*n.A + m.C*n.B, C: m.A*n.C + m.C*n.D, X: origin.X,
		B: m.B*n.A + m.D*n.B, D: m.B*n.C + m.D*n.D, Y: origin.Y,
	}
}

// Apply returns the point p after the transform.
func (m Matrix) Apply(p api.Vec2) api.Vec2 {
	return api.Vec2{X: m.A*p.X + m.C*p.Y + m.X, Y: m.B*p.X + m.D*p.Y + m.Y}
}

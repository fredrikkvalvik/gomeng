package scene

import (
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Transform is what every entity has. It places the entity relative to its
// parent, or in the scene if it has none, and is the only place a position is
// stored.
type Transform struct {
	Position api.Vec2
	Rotation float64 // degrees, clockwise
	Scale    api.Vec2
	Layer    int // what is in a higher one is drawn on top; added to the parent's
	// Hidden means that the entity and what moves with it is not drawn and cannot
	// be pointed at. Its scripts run.
	Hidden bool
	// Tint is multiplied with everything the entity and what moves with it shows.
	// It is written like the color of a Text; empty changes nothing.
	Tint string
	// Groups are names for what the entity is, such as enemy, so that scripts can
	// find all of a kind. Never change the slice in place: copies share it.
	Groups []string
}

// InGroup says if the entity itself is in a group.
func (t Transform) InGroup(group string) bool { return slices.Contains(t.Groups, group) }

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

// placed returns t changed so that an entity with this parent ends up at world.
// A parent that is both rotated and stretched can skew what moves with it. A
// Transform cannot store that, so the result is then only close.
func (t Transform) placed(world Matrix, parent *Entity) Transform {
	local, at := world, api.Vec2{X: world.X, Y: world.Y}
	if parent != nil {
		inverse, ok := parent.World().Inverse()
		if !ok {
			return t // the parent has no size, so nothing can be placed in it
		}
		grid, ok := parent.Grid().Inverse()
		if !ok {
			return t
		}
		local = inverse.Mul(world)
		at = grid.Apply(api.Vec2{X: local.X, Y: local.Y})
	}
	t.Position = api.Vec2{X: tidy(at.X), Y: tidy(at.Y)}
	scale := math.Hypot(local.A, local.B)
	if scale == 0 {
		return t
	}
	if t.Scale.X < 0 {
		scale = -scale // mirrored along the same axis as before
	}
	t.Rotation = tidy(math.Atan2(local.B/scale, local.A/scale) * 180 / math.Pi)
	t.Scale = api.Vec2{X: tidy(scale), Y: tidy(local.determinant() / scale)}
	return t
}

// Moved returns where an entity at position, relative to a parent, is after it
// moves by delta in the scene. It fails if the parent has no size.
func Moved(position, delta api.Vec2, parent Matrix) (moved api.Vec2, ok bool) {
	inverse, ok := parent.Inverse()
	if !ok {
		return position, false
	}
	inverse.X, inverse.Y = 0, 0 // a distance has no origin
	local := inverse.Apply(delta)
	return api.Vec2{X: tidy(position.X + local.X), Y: tidy(position.Y + local.Y)}, true
}

// tidy removes rounding errors, which would end up in scene files.
func tidy(f float64) float64 {
	return math.Round(f*1e9)/1e9 + 0 // plus 0 turns -0 into 0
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

func (m Matrix) determinant() float64 { return m.A*m.D - m.B*m.C }

// Inverse returns the matrix that undoes m. There is none if m flattens
// everything.
func (m Matrix) Inverse() (inverse Matrix, ok bool) {
	d := m.determinant()
	if d == 0 {
		return Matrix{}, false
	}
	inverse = Matrix{A: m.D / d, B: -m.B / d, C: -m.C / d, D: m.A / d}
	origin := inverse.Apply(api.Vec2{X: -m.X, Y: -m.Y})
	inverse.X, inverse.Y = origin.X, origin.Y
	return inverse, true
}

// Apply returns the point p after the transform.
func (m Matrix) Apply(p api.Vec2) api.Vec2 {
	return api.Vec2{X: m.A*p.X + m.C*p.Y + m.X, Y: m.B*p.X + m.D*p.Y + m.Y}
}

// Around returns the smallest area that has all of another in it after the transform.
func (m Matrix) Around(r Rect) Rect {
	first := m.Apply(r.Min)
	around := Rect{Min: first, Max: first}
	for _, corner := range []api.Vec2{r.Max, {X: r.Min.X, Y: r.Max.Y}, {X: r.Max.X, Y: r.Min.Y}} {
		p := m.Apply(corner)
		around.Min = api.Vec2{X: min(around.Min.X, p.X), Y: min(around.Min.Y, p.Y)}
		around.Max = api.Vec2{X: max(around.Max.X, p.X), Y: max(around.Max.Y, p.Y)}
	}
	return around
}

// Rect is an area between two corners.
type Rect struct{ Min, Max api.Vec2 }

// Contains says if p is in the area.
func (r Rect) Contains(p api.Vec2) bool {
	return p.X >= r.Min.X && p.X < r.Max.X && p.Y >= r.Min.Y && p.Y < r.Max.Y
}

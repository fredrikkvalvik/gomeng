// Package collision finds out what touches what, who is near, and how far
// something can move before it hits a wall. It knows nothing of speed, gravity or
// damage: those are up to the game.
//
// A game that needs something else can copy this package and change it. It uses
// only what every script can use.
package collision

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Shape is a Box or a Circle. It has no place of its own, so that many things can
// share one.
type Shape interface {
	// Bounds is the smallest box around the shape.
	Bounds() Box
}

// Box is how far something reaches from its position. Y grows downwards, so Min
// is the top left corner.
type Box struct{ Min, Max script.Vec2 }

// Size returns a box with its position in the middle.
func Size(width, height float64) Box {
	return Box{Min: script.Vec2{X: -width / 2, Y: -height / 2}, Max: script.Vec2{X: width / 2, Y: height / 2}}
}

func (b Box) Bounds() Box { return b }

// At returns the box moved to a place.
func (b Box) At(at script.Vec2) Box {
	return Box{Min: script.Vec2{X: b.Min.X + at.X, Y: b.Min.Y + at.Y}, Max: script.Vec2{X: b.Max.X + at.X, Y: b.Max.Y + at.Y}}
}

// Circle has its position in the middle.
type Circle struct{ Radius float64 }

func (c Circle) Bounds() Box { return Size(2*c.Radius, 2*c.Radius) }

// distance is Vec2.Distance. Called for hundreds of things, it takes a third of the time in
// a dev build.
func distance(a, b script.Vec2) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

// Overlap says if a shape at one place and a shape at another cover some of the
// same ground. If they only touch at an edge, they do not.
func Overlap(a Shape, at script.Vec2, b Shape, there script.Vec2) bool {
	round, isRound := a.(Circle)
	other, isOther := b.(Circle)
	switch {
	case isRound && isOther:
		return distance(at, there) < round.Radius+other.Radius
	case isRound:
		return round.reaches(at, b.Bounds().At(there))
	case isOther:
		return other.reaches(there, a.Bounds().At(at))
	}
	p, q := a.Bounds().At(at), b.Bounds().At(there)
	return p.Min.X < q.Max.X && p.Max.X > q.Min.X && p.Min.Y < q.Max.Y && p.Max.Y > q.Min.Y
}

// reaches says if a circle at a place overlaps a box: the closest point of the box
// is then in it.
func (c Circle) reaches(at script.Vec2, b Box) bool {
	closest := script.Vec2{X: min(max(at.X, b.Min.X), b.Max.X), Y: min(max(at.Y, b.Min.Y), b.Max.Y)}
	return distance(at, closest) < c.Radius
}

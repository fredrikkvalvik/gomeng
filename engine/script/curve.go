package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// A curve says how far an animation is, from 0 to 1, when a part of its time has
// passed, also from 0 to 1. Animate takes any function that does this, such as the At of a
// Curve.

// Curve is how a value changes over time, drawn in the editor. An empty one goes
// straight from 0 to 1.
type Curve = api.Curve

// CurvePoint is a place that a Curve goes through.
type CurvePoint = api.CurvePoint

// Linear goes at the same speed all the way.
func Linear(t float64) float64 { return t }

// EaseIn starts slowly.
func EaseIn(t float64) float64 { return t * t * t }

// EaseOut ends slowly.
func EaseOut(t float64) float64 { return 1 - EaseIn(1-t) }

// EaseInOut starts and ends slowly.
func EaseInOut(t float64) float64 {
	if t < 0.5 {
		return EaseIn(2*t) / 2
	}
	return 1 - EaseIn(2-2*t)/2
}

// Overshoot goes a little too far and comes back.
func Overshoot(t float64) float64 {
	const far = 1.7 // about a tenth of the way
	left := 1 - t
	return 1 - left*left*(left*(far+1)-far)
}

// Color is a color with how much of it there is to see, each from 0 to 1.
type Color = api.Color

// HexColor is a color as it is in files, such as #ffcc00, or #ffcc0080 for half of it to see.
// The editor has a color picker for a field with this type. An empty one is not set. Its Color
// is the one to compute with, and Hex of a Color turns that back. IsSet says if there is one.
type HexColor = api.HexColor

// ParseColor reads a color as it is in files, such as #ffcc00, or #ffcc0080 for half of it to
// see.
func ParseColor(text string) (Color, error) { return api.ParseColor(text) }

// White changes nothing as a Tint.
func White() Color { return Color{R: 1, G: 1, B: 1, A: 1} }

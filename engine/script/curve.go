package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// A curve says how far an animation is, from 0 to 1, when a part of its time has
// passed, also from 0 to 1. Animate takes any function that does this.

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

// White changes nothing as a Tint.
func White() Color { return Color{R: 1, G: 1, B: 1, A: 1} }

// Mix returns the number that is a part t of the way.
func Mix(from, to, t float64) float64 { return from + (to-from)*t }

// MixVec2 returns the point that is a part t of the way.
func MixVec2(from, to Vec2, t float64) Vec2 {
	return Vec2{X: Mix(from.X, to.X, t), Y: Mix(from.Y, to.Y, t)}
}

// MixVec3 returns the place that is a part t of the way from one to another in 3D.
func MixVec3(from, to Vec3, t float64) Vec3 { return from.Add(to.Sub(from).Mul(t)) }

// MixColor returns the color that is a part t of the way.
func MixColor(from, to Color, t float64) Color {
	return Color{R: Mix(from.R, to.R, t), G: Mix(from.G, to.G, t), B: Mix(from.B, to.B, t), A: Mix(from.A, to.A, t)}
}

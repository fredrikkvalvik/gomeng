package script

import (
	"cmp"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Mix returns the number that is a part t of the way.
func Mix(from, to, t float64) float64 { return from + (to-from)*t }

// Part is Mix the other way around: it returns how far v is on the way from low to high.
// That is 0 at low and 1 at high, and less or more outside of them. If both are the same,
// it is 0.
func Part(low, high, v float64) float64 {
	if low == high {
		return 0
	}
	return (v - low) / (high - low)
}

// Clamp returns v, but not less than low and not more than high. If low is above high, it
// returns the middle of them.
func Clamp[T ~int | ~float64](v, low, high T) T {
	if low > high {
		return (low + high) / 2
	}
	return min(max(v, low), high)
}

// Wrap returns v, going on from low when it gets to high, and the other way around. So
// Wrap(3, 0, 3) is 0, and Wrap(-1, 0, 3) is 2.
func Wrap[T ~int | ~float64](v, low, high T) T {
	size := high - low
	if size <= 0 {
		return low
	}
	v -= T(math.Floor(float64(v-low)/float64(size))) * size
	if v >= high { // a tiny step below low is rounded to high
		return low
	}
	return v
}

// Toward returns the number that is a step closer to another. It never goes past, and is
// exactly the other number once it is there.
func Toward(from, to, step float64) float64 {
	if math.Abs(to-from) <= step {
		return to
	}
	return from + math.Copysign(step, to-from)
}

// ShortestTurn returns how far to turn from one angle to another the short way, from -180
// to 180 degrees.
func ShortestTurn(from, to float64) float64 { return math.Remainder(to-from, 360) }

// RotateToward returns the angle that is a step closer to another, the short way. It never
// goes past, and is exactly the other angle once it is there.
func RotateToward(from, to, step float64) float64 {
	turn := ShortestTurn(from, to)
	if math.Abs(turn) <= step {
		return to
	}
	return from + math.Copysign(step, turn)
}

// StopTurn returns the angle where something stops that a handle of a Tool turns. As when one
// turns an entity in the editor, the steps are larger closer to the middle: 90 degrees, then 15,
// then 5, and 1 further out. away is how far from the middle the handle was dragged to, compared
// with where it is.
func StopTurn(angle, away float64) float64 {
	step := cmp.Or(api.TurnStep(away), 1)
	return math.Round(angle/step) * step
}

// Closer returns the part of the way to go in this update, for something that slows down
// as it comes closer. A higher haste is there sooner. The way is the same at any number of
// updates per second.
//
//	at = at.Mix(target, script.Closer(5, dt))
func Closer(haste, dt float64) float64 { return 1 - math.Exp(-haste*dt) }

// FromAngle returns the direction, with a length of 1, of an angle in degrees, clockwise
// from the right. It is for 2D: in 3D, use Transform3D.Front.
func FromAngle(degrees float64) Vec2 { return api.Vec2{X: 1}.Rotated(degrees) }

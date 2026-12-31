// Package input says what the user holds down now, and where the mouse is:
//
//	way := input.Direction(ctx, script.ActionLeft, script.ActionRight, script.ActionUp, script.ActionDown)
//	ctx.SetPosition(ctx.Position().Add(way.Mul(p.Speed * dt)))
//
// The moment in which a key goes down is a message, script.KeyPressed.
//
// The game lists its actions, such as jumping, in data/actions.toml, with the keys for each.
//
// An open Window keeps what the user does: for an entity that is not in it, nothing is held. A
// key that was pressed in a Window counts for the others only when it is pressed again.
package input

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Held says if the user holds a key of an action. A click on a Button is no action.
func Held(on script.Subject, action script.ActionRef) bool {
	return script.Loaded[script.Input](on).Held(on.Ref(), action)
}

// Axis turns two actions into a number: -1 for the first, 1 for the second, and 0 for neither
// or both.
func Axis(on script.Subject, less, more script.ActionRef) (way float64) {
	if Held(on, less) {
		way--
	}
	if Held(on, more) {
		way++
	}
	return way
}

// Direction turns four actions into a direction, which is never longer than 1.
func Direction(on script.Subject, left, right, up, down script.ActionRef) script.Vec2 {
	way := script.Vec2{X: Axis(on, left, right), Y: Axis(on, up, down)}
	if way.X != 0 && way.Y != 0 {
		return way.Mul(math.Sqrt2 / 2)
	}
	return way
}

// KeyHeld says if a key is down now. If there is no such key, the script stops. For what the
// player does in the game, use an action.
func KeyHeld(on script.Subject, key script.Key) bool {
	return script.Loaded[script.Input](on).KeyHeld(on.Ref(), key)
}

// Pointer says where the mouse is, as the entity sees it.
func Pointer(on script.Subject) script.Pointer {
	return script.Loaded[script.Input](on).Pointer(on.Ref())
}

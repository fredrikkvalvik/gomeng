package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// Key is the name of a key, by where it is on a keyboard. Those of letters and
// digits are "A" to "Z" and "Digit0" to "Digit9", and "F1" to "F12" work too. The
// buttons of the mouse are keys as well.
type Key = api.Key

// KeyPressed means that the user has pressed a key or a button of the mouse. Every script that handles it
// gets it, also in a pause. If a Window is open, only those in it do, and a Menu
// keeps the keys that it uses. Ask it with Is which action of the game it belongs to. For
// a key that is held, see Context.Held and Context.KeyHeld.
type KeyPressed = api.KeyPressed

// Keys without a letter or a digit. Shift, Control and Alt are those on either
// side.
const (
	KeyLeft      Key = "ArrowLeft"
	KeyRight     Key = "ArrowRight"
	KeyUp        Key = "ArrowUp"
	KeyDown      Key = "ArrowDown"
	KeySpace     Key = "Space"
	KeyEnter     Key = "Enter"
	KeyEscape    Key = "Escape"
	KeyTab       Key = "Tab"
	KeyBackspace Key = "Backspace"
	KeyShift     Key = "Shift"
	KeyControl   Key = "Control"
	KeyAlt       Key = "Alt"
)

// The buttons of the mouse. For clicks on an entity, an Area is easier.
const (
	MouseLeft   Key = "MouseLeft"
	MouseRight  Key = "MouseRight"
	MouseMiddle Key = "MouseMiddle"
)

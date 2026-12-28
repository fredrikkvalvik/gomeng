package window

import (
	"image"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Input is what the user does with the keys and the mouse in one update.
type Input struct {
	Pressed  []api.Key        // went down since the last update; the buttons of the mouse too
	Held     map[api.Key]bool // are down
	Scrolled api.Vec2         // how far the wheel was turned; Y grows downwards
	Pointer  image.Point      // where the mouse is, in pixels of the window
}

// Now is the input for this update. It is empty without a window.
func Now() Input { return input }

var input Input

// keys are the names of the keys that raylib knows. A key is named by its place on an
// American keyboard.
var keys = map[int32]api.Key{
	rl.KeyLeft: "ArrowLeft", rl.KeyRight: "ArrowRight", rl.KeyUp: "ArrowUp", rl.KeyDown: "ArrowDown",
	rl.KeyEnter: "Enter", rl.KeySpace: "Space", rl.KeyEscape: "Escape", rl.KeyTab: "Tab", rl.KeyBackspace: "Backspace",
	rl.KeyInsert: "Insert", rl.KeyDelete: "Delete", rl.KeyHome: "Home", rl.KeyEnd: "End", rl.KeyPageUp: "PageUp", rl.KeyPageDown: "PageDown",
	rl.KeyCapsLock: "CapsLock", rl.KeyScrollLock: "ScrollLock", rl.KeyNumLock: "NumLock", rl.KeyPrintScreen: "PrintScreen", rl.KeyPause: "Pause", rl.KeyKbMenu: "ContextMenu",
	rl.KeyLeftShift: "ShiftLeft", rl.KeyRightShift: "ShiftRight", rl.KeyLeftControl: "ControlLeft", rl.KeyRightControl: "ControlRight",
	rl.KeyLeftAlt: "AltLeft", rl.KeyRightAlt: "AltRight", rl.KeyLeftSuper: "MetaLeft", rl.KeyRightSuper: "MetaRight",
	rl.KeyGrave: "Backquote", rl.KeyMinus: "Minus", rl.KeyEqual: "Equal", rl.KeyLeftBracket: "BracketLeft", rl.KeyRightBracket: "BracketRight", rl.KeyBackSlash: "Backslash",
	rl.KeySemicolon: "Semicolon", rl.KeyApostrophe: "Quote", rl.KeyComma: "Comma", rl.KeyPeriod: "Period", rl.KeySlash: "Slash",
	rl.KeyKpDecimal: "NumpadDecimal", rl.KeyKpDivide: "NumpadDivide", rl.KeyKpMultiply: "NumpadMultiply", rl.KeyKpSubtract: "NumpadSubtract",
	rl.KeyKpAdd: "NumpadAdd", rl.KeyKpEnter: "NumpadEnter", rl.KeyKpEqual: "NumpadEqual",
	rl.KeyF1: "F1", rl.KeyF2: "F2", rl.KeyF3: "F3", rl.KeyF4: "F4", rl.KeyF5: "F5", rl.KeyF6: "F6",
	rl.KeyF7: "F7", rl.KeyF8: "F8", rl.KeyF9: "F9", rl.KeyF10: "F10", rl.KeyF11: "F11", rl.KeyF12: "F12",
}

// either are the names for one of two keys.
var either = map[api.Key]api.Key{
	"ShiftLeft": "Shift", "ShiftRight": "Shift", "ControlLeft": "Control", "ControlRight": "Control",
	"AltLeft": "Alt", "AltRight": "Alt", "MetaLeft": "Meta", "MetaRight": "Meta",
}

// buttons are those of the mouse. They count as keys.
var buttons = map[rl.MouseButton]api.Key{
	rl.MouseLeftButton: "MouseLeft", rl.MouseRightButton: "MouseRight", rl.MouseMiddleButton: "MouseMiddle",
}

// names are all names of keys.
var names = map[api.Key]bool{}

func init() {
	for i := range int32(26) {
		keys[rl.KeyA+i] = api.Key(rune('A' + i))
	}
	for i := range int32(10) {
		digit := api.Key(rune('0' + i))
		keys[rl.KeyZero+i], keys[rl.KeyKp0+i] = "Digit"+digit, "Numpad"+digit
	}
	for _, name := range keys {
		names[name] = true
	}
	for _, name := range either {
		names[name] = true
	}
	for _, name := range buttons {
		names[name] = true
	}
}

// IsKey says if there is a key with that name.
func IsKey(name api.Key) bool { return names[name] }

// poll reads what the user has done since the last time.
func poll() {
	rl.PollInputEvents()
	before := input.Held
	input = Input{Held: map[api.Key]bool{}}
	down := func(name api.Key) {
		for _, name := range []api.Key{name, either[name]} {
			if name == "" || input.Held[name] {
				continue
			}
			input.Held[name] = true
			if !before[name] {
				input.Pressed = append(input.Pressed, name)
			}
		}
	}
	// These are in the order they were pressed, also when they are up again already.
	for code := rl.GetKeyPressed(); code != rl.KeyNull; code = rl.GetKeyPressed() {
		if name, ok := keys[code]; ok {
			down(name)
		}
	}
	for code, name := range keys {
		if rl.IsKeyDown(code) {
			down(name)
		}
	}
	at, width, height := rl.GetMousePosition(), rl.GetScreenWidth(), rl.GetScreenHeight()
	inside := at.X >= 0 && at.Y >= 0 && at.X < float32(width) && at.Y < float32(height)
	clicked := clicks()
	for button, name := range buttons {
		if rl.IsMouseButtonDown(button) || inside && clicked[button] {
			down(name)
		}
	}
	turned := rl.GetMouseWheelMoveV()
	input.Scrolled = api.Vec2{X: -float64(turned.X), Y: -float64(turned.Y)}
	size := Size()
	input.Pointer = image.Pt(
		int(math.Floor(float64(at.X)*float64(size.X)/float64(max(width, 1)))),
		int(math.Floor(float64(at.Y)*float64(size.Y)/float64(max(height, 1)))),
	)
}

// forgetPresses is for when there is another update before the next poll.
func forgetPresses() { input.Pressed, input.Scrolled = nil, api.Vec2{} }

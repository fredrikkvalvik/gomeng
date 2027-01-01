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
	rl.KeyLeft: api.KeyLeft, rl.KeyRight: api.KeyRight, rl.KeyUp: api.KeyUp, rl.KeyDown: api.KeyDown,
	rl.KeyEnter: api.KeyEnter, rl.KeySpace: api.KeySpace, rl.KeyEscape: api.KeyEscape, rl.KeyTab: api.KeyTab, rl.KeyBackspace: api.KeyBackspace,
	rl.KeyA: api.KeyA, rl.KeyB: api.KeyB, rl.KeyC: api.KeyC, rl.KeyD: api.KeyD, rl.KeyE: api.KeyE, rl.KeyF: api.KeyF, rl.KeyG: api.KeyG,
	rl.KeyH: api.KeyH, rl.KeyI: api.KeyI, rl.KeyJ: api.KeyJ, rl.KeyK: api.KeyK, rl.KeyL: api.KeyL, rl.KeyM: api.KeyM, rl.KeyN: api.KeyN,
	rl.KeyO: api.KeyO, rl.KeyP: api.KeyP, rl.KeyQ: api.KeyQ, rl.KeyR: api.KeyR, rl.KeyS: api.KeyS, rl.KeyT: api.KeyT, rl.KeyU: api.KeyU,
	rl.KeyV: api.KeyV, rl.KeyW: api.KeyW, rl.KeyX: api.KeyX, rl.KeyY: api.KeyY, rl.KeyZ: api.KeyZ,
	rl.KeyZero: api.KeyDigit0, rl.KeyOne: api.KeyDigit1, rl.KeyTwo: api.KeyDigit2, rl.KeyThree: api.KeyDigit3, rl.KeyFour: api.KeyDigit4,
	rl.KeyFive: api.KeyDigit5, rl.KeySix: api.KeyDigit6, rl.KeySeven: api.KeyDigit7, rl.KeyEight: api.KeyDigit8, rl.KeyNine: api.KeyDigit9,
	rl.KeyInsert: api.KeyInsert, rl.KeyDelete: api.KeyDelete, rl.KeyHome: api.KeyHome, rl.KeyEnd: api.KeyEnd, rl.KeyPageUp: api.KeyPageUp, rl.KeyPageDown: api.KeyPageDown,
	rl.KeyCapsLock: api.KeyCapsLock, rl.KeyScrollLock: api.KeyScrollLock, rl.KeyNumLock: api.KeyNumLock,
	rl.KeyPrintScreen: api.KeyPrintScreen, rl.KeyPause: api.KeyPause, rl.KeyKbMenu: api.KeyContextMenu,
	rl.KeyLeftShift: api.KeyShiftLeft, rl.KeyRightShift: api.KeyShiftRight, rl.KeyLeftControl: api.KeyControlLeft, rl.KeyRightControl: api.KeyControlRight,
	rl.KeyLeftAlt: api.KeyAltLeft, rl.KeyRightAlt: api.KeyAltRight, rl.KeyLeftSuper: api.KeyMetaLeft, rl.KeyRightSuper: api.KeyMetaRight,
	rl.KeyGrave: api.KeyBackquote, rl.KeyMinus: api.KeyMinus, rl.KeyEqual: api.KeyEqual,
	rl.KeyLeftBracket: api.KeyBracketLeft, rl.KeyRightBracket: api.KeyBracketRight, rl.KeyBackSlash: api.KeyBackslash,
	rl.KeySemicolon: api.KeySemicolon, rl.KeyApostrophe: api.KeyQuote, rl.KeyComma: api.KeyComma, rl.KeyPeriod: api.KeyPeriod, rl.KeySlash: api.KeySlash,
	rl.KeyKp0: api.KeyNumpad0, rl.KeyKp1: api.KeyNumpad1, rl.KeyKp2: api.KeyNumpad2, rl.KeyKp3: api.KeyNumpad3, rl.KeyKp4: api.KeyNumpad4,
	rl.KeyKp5: api.KeyNumpad5, rl.KeyKp6: api.KeyNumpad6, rl.KeyKp7: api.KeyNumpad7, rl.KeyKp8: api.KeyNumpad8, rl.KeyKp9: api.KeyNumpad9,
	rl.KeyKpDecimal: api.KeyNumpadDecimal, rl.KeyKpDivide: api.KeyNumpadDivide, rl.KeyKpMultiply: api.KeyNumpadMultiply, rl.KeyKpSubtract: api.KeyNumpadSubtract,
	rl.KeyKpAdd: api.KeyNumpadAdd, rl.KeyKpEnter: api.KeyNumpadEnter, rl.KeyKpEqual: api.KeyNumpadEqual,
	rl.KeyF1: api.KeyF1, rl.KeyF2: api.KeyF2, rl.KeyF3: api.KeyF3, rl.KeyF4: api.KeyF4, rl.KeyF5: api.KeyF5, rl.KeyF6: api.KeyF6,
	rl.KeyF7: api.KeyF7, rl.KeyF8: api.KeyF8, rl.KeyF9: api.KeyF9, rl.KeyF10: api.KeyF10, rl.KeyF11: api.KeyF11, rl.KeyF12: api.KeyF12,
}

// either are the names for one of two keys.
var either = map[api.Key]api.Key{
	api.KeyShiftLeft: api.KeyShift, api.KeyShiftRight: api.KeyShift, api.KeyControlLeft: api.KeyControl, api.KeyControlRight: api.KeyControl,
	api.KeyAltLeft: api.KeyAlt, api.KeyAltRight: api.KeyAlt, api.KeyMetaLeft: api.KeyMeta, api.KeyMetaRight: api.KeyMeta,
}

// buttons are those of the mouse. They count as keys.
var buttons = map[rl.MouseButton]api.Key{
	rl.MouseLeftButton: api.MouseLeft, rl.MouseRightButton: api.MouseRight, rl.MouseMiddleButton: api.MouseMiddle,
}

// poll reads what the user has done since the last time.
func poll() {
	rl.PollInputEvents()
	before := input.Held
	input = Input{Held: map[api.Key]bool{}}
	down := func(name api.Key) {
		for _, name := range []api.Key{name, either[name]} {
			if !name.IsKey() || input.Held[name] {
				continue // most keys are there only once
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

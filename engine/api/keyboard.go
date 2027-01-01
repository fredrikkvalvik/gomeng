package api

import (
	"slices"
	"strings"
)

// Key is the name of a key, by where it is on a keyboard, or of a button of the
// mouse. Package script has the names below too.
type Key string

// The keys that are used most. Shift, Control, Alt and Meta are those on either side.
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
	KeyMeta      Key = "Meta"
)

// The letters.
const (
	KeyA Key = "A"
	KeyB Key = "B"
	KeyC Key = "C"
	KeyD Key = "D"
	KeyE Key = "E"
	KeyF Key = "F"
	KeyG Key = "G"
	KeyH Key = "H"
	KeyI Key = "I"
	KeyJ Key = "J"
	KeyK Key = "K"
	KeyL Key = "L"
	KeyM Key = "M"
	KeyN Key = "N"
	KeyO Key = "O"
	KeyP Key = "P"
	KeyQ Key = "Q"
	KeyR Key = "R"
	KeyS Key = "S"
	KeyT Key = "T"
	KeyU Key = "U"
	KeyV Key = "V"
	KeyW Key = "W"
	KeyX Key = "X"
	KeyY Key = "Y"
	KeyZ Key = "Z"
)

// The digits above the letters.
const (
	KeyDigit0 Key = "Digit0"
	KeyDigit1 Key = "Digit1"
	KeyDigit2 Key = "Digit2"
	KeyDigit3 Key = "Digit3"
	KeyDigit4 Key = "Digit4"
	KeyDigit5 Key = "Digit5"
	KeyDigit6 Key = "Digit6"
	KeyDigit7 Key = "Digit7"
	KeyDigit8 Key = "Digit8"
	KeyDigit9 Key = "Digit9"
)

// The buttons of the mouse.
const (
	MouseLeft   Key = "MouseLeft"
	MouseRight  Key = "MouseRight"
	MouseMiddle Key = "MouseMiddle"
)

// The keys around the letters, as they are on an American keyboard.
const (
	KeyBackquote    Key = "Backquote"
	KeyMinus        Key = "Minus"
	KeyEqual        Key = "Equal"
	KeyBracketLeft  Key = "BracketLeft"
	KeyBracketRight Key = "BracketRight"
	KeyBackslash    Key = "Backslash"
	KeySemicolon    Key = "Semicolon"
	KeyQuote        Key = "Quote"
	KeyComma        Key = "Comma"
	KeyPeriod       Key = "Period"
	KeySlash        Key = "Slash"
)

// The keys above the arrows.
const (
	KeyInsert   Key = "Insert"
	KeyDelete   Key = "Delete"
	KeyHome     Key = "Home"
	KeyEnd      Key = "End"
	KeyPageUp   Key = "PageUp"
	KeyPageDown Key = "PageDown"
)

// The function keys.
const (
	KeyF1  Key = "F1"
	KeyF2  Key = "F2"
	KeyF3  Key = "F3"
	KeyF4  Key = "F4"
	KeyF5  Key = "F5"
	KeyF6  Key = "F6"
	KeyF7  Key = "F7"
	KeyF8  Key = "F8"
	KeyF9  Key = "F9"
	KeyF10 Key = "F10"
	KeyF11 Key = "F11"
	KeyF12 Key = "F12"
)

// The keys at the right of a large keyboard.
const (
	KeyNumpad0        Key = "Numpad0"
	KeyNumpad1        Key = "Numpad1"
	KeyNumpad2        Key = "Numpad2"
	KeyNumpad3        Key = "Numpad3"
	KeyNumpad4        Key = "Numpad4"
	KeyNumpad5        Key = "Numpad5"
	KeyNumpad6        Key = "Numpad6"
	KeyNumpad7        Key = "Numpad7"
	KeyNumpad8        Key = "Numpad8"
	KeyNumpad9        Key = "Numpad9"
	KeyNumpadDecimal  Key = "NumpadDecimal"
	KeyNumpadDivide   Key = "NumpadDivide"
	KeyNumpadMultiply Key = "NumpadMultiply"
	KeyNumpadSubtract Key = "NumpadSubtract"
	KeyNumpadAdd      Key = "NumpadAdd"
	KeyNumpadEnter    Key = "NumpadEnter"
	KeyNumpadEqual    Key = "NumpadEqual"
)

// The keys that are there twice, one by one.
const (
	KeyShiftLeft    Key = "ShiftLeft"
	KeyShiftRight   Key = "ShiftRight"
	KeyControlLeft  Key = "ControlLeft"
	KeyControlRight Key = "ControlRight"
	KeyAltLeft      Key = "AltLeft"
	KeyAltRight     Key = "AltRight"
	KeyMetaLeft     Key = "MetaLeft"
	KeyMetaRight    Key = "MetaRight"
)

// The keys that are seldom used.
const (
	KeyCapsLock    Key = "CapsLock"
	KeyScrollLock  Key = "ScrollLock"
	KeyNumLock     Key = "NumLock"
	KeyPrintScreen Key = "PrintScreen"
	KeyPause       Key = "Pause"
	KeyContextMenu Key = "ContextMenu"
)

// keys are all keys, in the order in which the editor offers them.
var keys = []Key{
	KeyLeft, KeyRight, KeyUp, KeyDown, KeySpace, KeyEnter, KeyEscape, KeyTab, KeyBackspace, KeyShift, KeyControl, KeyAlt, KeyMeta,
	KeyA, KeyB, KeyC, KeyD, KeyE, KeyF, KeyG, KeyH, KeyI, KeyJ, KeyK, KeyL, KeyM,
	KeyN, KeyO, KeyP, KeyQ, KeyR, KeyS, KeyT, KeyU, KeyV, KeyW, KeyX, KeyY, KeyZ,
	KeyDigit0, KeyDigit1, KeyDigit2, KeyDigit3, KeyDigit4, KeyDigit5, KeyDigit6, KeyDigit7, KeyDigit8, KeyDigit9,
	MouseLeft, MouseRight, MouseMiddle,
	KeyBackquote, KeyMinus, KeyEqual, KeyBracketLeft, KeyBracketRight, KeyBackslash, KeySemicolon, KeyQuote, KeyComma, KeyPeriod, KeySlash,
	KeyInsert, KeyDelete, KeyHome, KeyEnd, KeyPageUp, KeyPageDown,
	KeyF1, KeyF2, KeyF3, KeyF4, KeyF5, KeyF6, KeyF7, KeyF8, KeyF9, KeyF10, KeyF11, KeyF12,
	KeyNumpad0, KeyNumpad1, KeyNumpad2, KeyNumpad3, KeyNumpad4, KeyNumpad5, KeyNumpad6, KeyNumpad7, KeyNumpad8, KeyNumpad9,
	KeyNumpadDecimal, KeyNumpadDivide, KeyNumpadMultiply, KeyNumpadSubtract, KeyNumpadAdd, KeyNumpadEnter, KeyNumpadEqual,
	KeyShiftLeft, KeyShiftRight, KeyControlLeft, KeyControlRight, KeyAltLeft, KeyAltRight, KeyMetaLeft, KeyMetaRight,
	KeyCapsLock, KeyScrollLock, KeyNumLock, KeyPrintScreen, KeyPause, KeyContextMenu,
}

// Choices are the names of all keys.
func (k Key) Choices() (names []string) {
	for _, key := range keys {
		names = append(names, string(key))
	}
	return names
}

// IsKey says if there is a key with this name.
func (k Key) IsKey() bool { return slices.Contains(keys, k) }

// IsMouse says if it is a button of the mouse.
func (k Key) IsMouse() bool { return strings.HasPrefix(string(k), "Mouse") }

// KeyPressed means that the user has pressed a key or a button of the mouse. Every script that handles it
// gets it, also in a pause. If a Window is open, only those in it do, and a Menu
// keeps the keys that it uses. Holding the key does not repeat it.
type KeyPressed struct {
	Key Key

	actions *Actions // those of the game, or nil if the press is no action
}

// Is says if the key belongs to an action of the game, such as jumping. It never does if a
// script has made the message itself, or if the press was a click on a Button.
func (p KeyPressed) Is(action ActionRef) bool {
	return p.actions != nil && p.actions.Has(action, p.Key)
}

package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// Key is the name of a key, by where it is on a keyboard. The buttons of the mouse are
// keys as well.
type Key = api.Key

// KeyPressed means that the user has pressed a key or a button of the mouse. Every script that handles it
// gets it, also in a pause. If a Window is open, only those in it do, and a Menu
// keeps the keys that it uses. Ask it with Is which action of the game it belongs to. For
// a key that is held, see Context.Held and Context.KeyHeld.
type KeyPressed = api.KeyPressed

// All keys. Shift, Control, Alt and Meta are those on either side. The digits are those above
// the letters, and the Numpad is at the right of a large keyboard.
const (
	KeyLeft      = api.KeyLeft
	KeyRight     = api.KeyRight
	KeyUp        = api.KeyUp
	KeyDown      = api.KeyDown
	KeySpace     = api.KeySpace
	KeyEnter     = api.KeyEnter
	KeyEscape    = api.KeyEscape
	KeyTab       = api.KeyTab
	KeyBackspace = api.KeyBackspace
	KeyShift     = api.KeyShift
	KeyControl   = api.KeyControl
	KeyAlt       = api.KeyAlt
	KeyMeta      = api.KeyMeta

	KeyA = api.KeyA
	KeyB = api.KeyB
	KeyC = api.KeyC
	KeyD = api.KeyD
	KeyE = api.KeyE
	KeyF = api.KeyF
	KeyG = api.KeyG
	KeyH = api.KeyH
	KeyI = api.KeyI
	KeyJ = api.KeyJ
	KeyK = api.KeyK
	KeyL = api.KeyL
	KeyM = api.KeyM
	KeyN = api.KeyN
	KeyO = api.KeyO
	KeyP = api.KeyP
	KeyQ = api.KeyQ
	KeyR = api.KeyR
	KeyS = api.KeyS
	KeyT = api.KeyT
	KeyU = api.KeyU
	KeyV = api.KeyV
	KeyW = api.KeyW
	KeyX = api.KeyX
	KeyY = api.KeyY
	KeyZ = api.KeyZ

	KeyDigit0 = api.KeyDigit0
	KeyDigit1 = api.KeyDigit1
	KeyDigit2 = api.KeyDigit2
	KeyDigit3 = api.KeyDigit3
	KeyDigit4 = api.KeyDigit4
	KeyDigit5 = api.KeyDigit5
	KeyDigit6 = api.KeyDigit6
	KeyDigit7 = api.KeyDigit7
	KeyDigit8 = api.KeyDigit8
	KeyDigit9 = api.KeyDigit9

	KeyBackquote    = api.KeyBackquote
	KeyMinus        = api.KeyMinus
	KeyEqual        = api.KeyEqual
	KeyBracketLeft  = api.KeyBracketLeft
	KeyBracketRight = api.KeyBracketRight
	KeyBackslash    = api.KeyBackslash
	KeySemicolon    = api.KeySemicolon
	KeyQuote        = api.KeyQuote
	KeyComma        = api.KeyComma
	KeyPeriod       = api.KeyPeriod
	KeySlash        = api.KeySlash

	KeyInsert   = api.KeyInsert
	KeyDelete   = api.KeyDelete
	KeyHome     = api.KeyHome
	KeyEnd      = api.KeyEnd
	KeyPageUp   = api.KeyPageUp
	KeyPageDown = api.KeyPageDown

	KeyF1  = api.KeyF1
	KeyF2  = api.KeyF2
	KeyF3  = api.KeyF3
	KeyF4  = api.KeyF4
	KeyF5  = api.KeyF5
	KeyF6  = api.KeyF6
	KeyF7  = api.KeyF7
	KeyF8  = api.KeyF8
	KeyF9  = api.KeyF9
	KeyF10 = api.KeyF10
	KeyF11 = api.KeyF11
	KeyF12 = api.KeyF12

	KeyNumpad0        = api.KeyNumpad0
	KeyNumpad1        = api.KeyNumpad1
	KeyNumpad2        = api.KeyNumpad2
	KeyNumpad3        = api.KeyNumpad3
	KeyNumpad4        = api.KeyNumpad4
	KeyNumpad5        = api.KeyNumpad5
	KeyNumpad6        = api.KeyNumpad6
	KeyNumpad7        = api.KeyNumpad7
	KeyNumpad8        = api.KeyNumpad8
	KeyNumpad9        = api.KeyNumpad9
	KeyNumpadDecimal  = api.KeyNumpadDecimal
	KeyNumpadDivide   = api.KeyNumpadDivide
	KeyNumpadMultiply = api.KeyNumpadMultiply
	KeyNumpadSubtract = api.KeyNumpadSubtract
	KeyNumpadAdd      = api.KeyNumpadAdd
	KeyNumpadEnter    = api.KeyNumpadEnter
	KeyNumpadEqual    = api.KeyNumpadEqual

	KeyShiftLeft    = api.KeyShiftLeft
	KeyShiftRight   = api.KeyShiftRight
	KeyControlLeft  = api.KeyControlLeft
	KeyControlRight = api.KeyControlRight
	KeyAltLeft      = api.KeyAltLeft
	KeyAltRight     = api.KeyAltRight
	KeyMetaLeft     = api.KeyMetaLeft
	KeyMetaRight    = api.KeyMetaRight

	KeyCapsLock    = api.KeyCapsLock
	KeyScrollLock  = api.KeyScrollLock
	KeyNumLock     = api.KeyNumLock
	KeyPrintScreen = api.KeyPrintScreen
	KeyPause       = api.KeyPause
	KeyContextMenu = api.KeyContextMenu
)

// The buttons of the mouse. For clicks on an entity, an Area is easier.
const (
	MouseLeft   = api.MouseLeft
	MouseRight  = api.MouseRight
	MouseMiddle = api.MouseMiddle
)

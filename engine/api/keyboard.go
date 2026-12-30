package api

import (
	"slices"
	"strconv"
	"strings"
)

// Key is the name of a key, by where it is on a keyboard, or of a button of the
// mouse. Package script has names for the most common ones.
type Key string

// keys are the names of all keys, in the order in which the editor offers them.
var keys = allKeys()

func allKeys() (all []string) {
	all = append(all, "ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "Space", "Enter", "Escape", "Tab", "Backspace", "Shift", "Control", "Alt", "Meta")
	for letter := 'A'; letter <= 'Z'; letter++ {
		all = append(all, string(letter))
	}
	numbered := func(name string, first, last int) {
		for i := first; i <= last; i++ {
			all = append(all, name+strconv.Itoa(i))
		}
	}
	numbered("Digit", 0, 9)
	all = append(all, "MouseLeft", "MouseRight", "MouseMiddle")
	all = append(all, "Backquote", "Minus", "Equal", "BracketLeft", "BracketRight", "Backslash", "Semicolon", "Quote", "Comma", "Period", "Slash")
	all = append(all, "Insert", "Delete", "Home", "End", "PageUp", "PageDown")
	numbered("F", 1, 12)
	numbered("Numpad", 0, 9)
	all = append(all, "NumpadDecimal", "NumpadDivide", "NumpadMultiply", "NumpadSubtract", "NumpadAdd", "NumpadEnter", "NumpadEqual")
	all = append(all, "ShiftLeft", "ShiftRight", "ControlLeft", "ControlRight", "AltLeft", "AltRight", "MetaLeft", "MetaRight")
	return append(all, "CapsLock", "ScrollLock", "NumLock", "PrintScreen", "Pause", "ContextMenu")
}

// Choices are the names of all keys.
func (k Key) Choices() []string { return slices.Clone(keys) }

// IsKey says if there is a key with this name.
func (k Key) IsKey() bool { return slices.Contains(keys, string(k)) }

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

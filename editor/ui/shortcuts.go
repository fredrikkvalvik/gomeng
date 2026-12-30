package ui

import (
	"cmp"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// This file is the only one that knows which key the main key is, and what keys are called.

// macOS is what Go calls it. Its main key is Command, and that of all other systems is Ctrl.
const macOS = "darwin"

// shortcut is a key, alone or together with others.
type shortcut struct {
	key              fluidui.Key
	main, shift, alt bool
}

func mainKey(key fluidui.Key) shortcut { return shortcut{key: key, main: true} }

// plainKey is for what has the focus only: a list, or the scene. Text fields need such keys.
func plainKey(key fluidui.Key) shortcut { return shortcut{key: key} }

func (k shortcut) withShift() shortcut { k.shift = true; return k }

func (k shortcut) withAlt() shortcut { k.alt = true; return k }

// overText returns the shortcut to use while a text has the focus, which needs plain keys.
func (k shortcut) overText() shortcut {
	if k.key != "" && !k.main {
		k.main, k.shift = true, true
	}
	return k
}

// ofTextFields are the shortcuts that text fields have on macOS, Windows or Linux.
var ofTextFields = []shortcut{
	mainKey("a"), mainKey("c"), mainKey("v"), mainKey("x"), mainKey("y"), mainKey("z"), mainKey("z").withShift(),
	mainKey(fluidui.KeyBackspace), mainKey(fluidui.KeyInsert), mainKey(fluidui.KeyEnter),
	mainKey(fluidui.KeyLeft), mainKey(fluidui.KeyRight), mainKey(fluidui.KeyUp), mainKey(fluidui.KeyDown), mainKey(fluidui.KeyHome), mainKey(fluidui.KeyEnd),
	mainKey(fluidui.KeyLeft).withShift(), mainKey(fluidui.KeyRight).withShift(), mainKey(fluidui.KeyUp).withShift(), mainKey(fluidui.KeyDown).withShift(),
	mainKey(fluidui.KeyHome).withShift(), mainKey(fluidui.KeyEnd).withShift(),
}

// ofSystems are those that systems have for windows and pictures of the screen.
var ofSystems = []shortcut{
	mainKey("h"), mainKey("m"), mainKey("q"), mainKey("w"),
	mainKey("q").withShift(), mainKey("3").withShift(), mainKey("4").withShift(), mainKey("5").withShift(),
}

// shortcutOf returns the shortcut that is pressed. It is false if a key is held that no
// shortcut has.
func (s *shared) shortcutOf(key fluidui.Key, modifiers fluidui.Modifiers) (shortcut, bool) {
	main, other := modifiers.Control, modifiers.Meta
	if s.system == macOS {
		main, other = other, main
	}
	if key == fluidui.KeyDelete {
		key = fluidui.KeyBackspace // keyboards have one of them or both
	}
	return shortcut{key: key, main: main, shift: modifiers.Shift, alt: modifiers.Alt}, !other
}

// nameOf returns a shortcut as menus of the system show it, or nothing if there is none.
func (s *shared) nameOf(k shortcut) string {
	if k.key == "" {
		return ""
	}
	held := func(is bool, name string) string {
		if is {
			return name
		}
		return ""
	}
	letter := strings.ToUpper(string(k.key))
	if s.system == macOS {
		names := map[fluidui.Key]string{fluidui.KeyBackspace: "⌫", fluidui.KeyLeft: "←", fluidui.KeyRight: "→", fluidui.KeyEnter: "↩", fluidui.KeyTab: "⇥", fluidui.KeyEscape: "Esc"}
		return held(k.alt, "⌥") + held(k.shift, "⇧") + held(k.main, "⌘") + cmp.Or(names[k.key], letter)
	}
	names := map[fluidui.Key]string{fluidui.KeyBackspace: "Backspace", fluidui.KeyLeft: "Left", fluidui.KeyRight: "Right", fluidui.KeyEnter: "Enter", fluidui.KeyTab: "Tab", fluidui.KeyEscape: "Esc"}
	return held(k.main, "Ctrl+") + held(k.alt, "Alt+") + held(k.shift, "Shift+") + cmp.Or(names[k.key], letter)
}

// accelerator is what Wails calls a shortcut in the menu bar. One without the main key has none:
// the menu bar would take the key from text fields.
func (k shortcut) accelerator() string {
	if !k.main {
		return ""
	}
	keys := "CmdOrCtrl+"
	if k.shift {
		keys += "Shift+"
	}
	if k.alt {
		keys += "OptionOrAlt+"
	}
	return keys + string(k.key)
}

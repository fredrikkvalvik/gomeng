package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var systems = []string{macOS, "windows", "linux"}

// eachShortcut calls a test with all commands that have a shortcut.
func eachShortcut(test func(window string, of kind, c command)) {
	for window, all := range registries() {
		for of, registered := range all {
			for _, c := range registered {
				if c.keys.key != "" {
					test(window, of, c)
				}
			}
		}
	}
}

func TestNoTwoCommandsHaveTheSameShortcut(t *testing.T) {
	type place struct {
		window string
		kind   kind
		keys   shortcut
	}
	seen := map[place]commandID{}
	eachShortcut(func(window string, of kind, c command) {
		at := place{window, of, c.keys}
		assert.Empty(t, seen[at], "%s has the shortcut of %s", c.id, seen[at])
		seen[at] = c.id
	})
	assert.Greater(t, len(seen), 20)
}

func TestShortcutsLeaveTextFieldsAlone(t *testing.T) {
	const text = "one two three"
	eachShortcut(func(_ string, of kind, c command) {
		if c.id == "undo" || c.id == "redo" || c.keys.alt {
			return // the first two are for the text too, see travel; no system has Alt with the main key for texts
		}
		if !c.keys.main {
			assert.NotEqual(t, wholeWindow, of, "%s would take a key from texts", c.id)
			return
		}
		assert.NotContains(t, ofTextFields, c.keys, c.id)
		for _, system := range systems {
			ui := fluidui.NewUI()
			require.NoError(t, ui.AddTree(fluidui.Input().ID("text").Value(text)))
			require.NoError(t, ui.Layout(fluidui.Rect{W: 200, H: 40}))
			require.NoError(t, ui.Focus("text"))
			require.NoError(t, ui.SetSelection("text", 4, 7))
			held := fluidui.Modifiers{Meta: system == macOS, Control: system != macOS, Shift: c.keys.shift, Alt: c.keys.alt}
			_ = ui.KeyDownWithModifiers(c.keys.key, held)
			input, _ := ui.Lookup("text")
			from, to, _ := ui.Selection("text")
			assert.Equal(t, text, input.Text, "%s on %s", c.id, system)
			assert.Equal(t, [2]int{4, 7}, [2]int{from, to}, "%s on %s", c.id, system)
		}
	})
}

func TestTheNamesOfShortcuts(t *testing.T) {
	for _, test := range []struct {
		keys        shortcut
		mac, others string
	}{
		{shortcut{}, "", ""},
		{mainKey("d"), "⌘D", "Ctrl+D"},
		{mainKey("z").withShift(), "⇧⌘Z", "Ctrl+Shift+Z"},
		{mainKey(fluidui.KeyLeft).withAlt(), "⌥⌘←", "Ctrl+Alt+Left"},
		{plainKey(fluidui.KeyBackspace), "⌫", "Backspace"},
	} {
		for _, system := range systems {
			want := test.others
			if system == macOS {
				want = test.mac
			}
			assert.Equal(t, want, (&shared{system: system}).nameOf(test.keys), system)
		}
	}
}

func TestOnlyTheMainKeyCounts(t *testing.T) {
	for _, system := range systems {
		s := &shared{system: system}
		main, other := fluidui.Modifiers{Control: true}, fluidui.Modifiers{Meta: true}
		if system == macOS {
			main, other = other, main
		}
		keys, ok := s.shortcutOf("d", main)
		assert.True(t, ok)
		assert.Equal(t, mainKey("d"), keys)
		_, ok = s.shortcutOf("d", other)
		assert.False(t, ok)
		keys, _ = s.shortcutOf(fluidui.KeyDelete, fluidui.Modifiers{})
		assert.Equal(t, plainKey(fluidui.KeyBackspace), keys)
	}
}

package script

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShortcutsOfCommands(t *testing.T) {
	w := &Workbench[struct{}]{}
	add := func(name, key string, shift bool) func() {
		return func() { w.Command(name, Shortcut{Key: key, Shift: shift}, nil) }
	}
	for _, key := range []string{"", "d", "7"} {
		assert.NotPanics(t, add("With "+key, key, false))
	}
	assert.NotPanics(t, add("Shift", "d", true))
	assert.NotPanics(t, add("Another without", "", false))
	assert.Panics(t, add("Again", "D", false), "it is taken")
	assert.Panics(t, add("Shift", "e", false), "the name is")
	for _, key := range []string{"F5", "é", "+", " "} {
		assert.Panics(t, add("Odd "+key, key, false), key)
	}
}

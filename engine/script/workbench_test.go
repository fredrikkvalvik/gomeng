package script

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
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

// What is selected moves along with a handle, as far in the world as that did.
func TestMovedAlongOnAPlaneThatFacesTheUser(t *testing.T) {
	// The user looks along X, so right is towards Z.
	act := api.ToolAct{By: Vec3{X: 5, Y: 2, Z: 3}, Right: Vec3{Z: 1}, Up: Vec3{Y: 1}}
	plane := FacingPlane(Vec3{X: 7})
	at := movedBy(api.ToolMark{Points: []Vec3{{X: 1, Y: 1}}, Plane: &plane}, act)
	assert.Equal(t, Vec3{X: 4, Y: 3}, at)
	at = movedBy(api.ToolMark{Points: []Vec3{{X: 1}}, Plane: &plane, Along: true}, act)
	assert.Equal(t, Vec3{X: 4}, at)
}

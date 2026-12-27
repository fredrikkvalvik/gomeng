package scene

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// A script gets a copy of a component. What a slice or a map points to would be
// shared, so a change to it would count at once and without a check.
func TestComponentsForScriptsCanBeCopied(t *testing.T) {
	for name, start := range componentTypes {
		if name == "Script" || name == "Tilemap" {
			continue // Get does not know them
		}
		assert.Equal(t, reflect.TypeFor[Sprite]().PkgPath(), start.Type().PkgPath(), "%s must be in package api", name)
		for i := range start.NumField() {
			f := start.Type().Field(i)
			assert.NotContains(t, []reflect.Kind{reflect.Slice, reflect.Map, reflect.Pointer, reflect.Interface}, f.Type.Kind(), "%s.%s", name, f.Name)
		}
	}
}

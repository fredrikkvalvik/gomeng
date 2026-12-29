package scene

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

func TestShapes(t *testing.T) {
	shapeOf := func(fields []api.FieldShape, name string) api.Shape {
		at := slices.IndexFunc(fields, func(f api.FieldShape) bool { return f.Name == name })
		require.GreaterOrEqual(t, at, 0, name)
		return fields[at].Shape
	}
	assert.Equal(t, api.Shape{Kind: api.KindString, RefersTo: api.SheetTable}, shapeOf(ComponentShapes("Sprite"), "Sheet"))
	assert.Equal(t, api.Shape{Kind: api.KindList, Item: &api.Shape{Kind: api.KindString}}, shapeOf(TransformShapes(), "Groups"))
	assert.Nil(t, ComponentShapes("Script"))
	assert.Nil(t, ComponentShapes("Glow"))
}

func TestComponentsHaveNoStructsInside(t *testing.T) {
	// ComponentShapes does not return what such a shape would refer to.
	for _, name := range ComponentNames() {
		shapes := value.NewShapes(engineData)
		shapes.FieldsOf(componentTypes[name].Type())
		if name != "Script" {
			assert.Empty(t, shapes.Structs, name)
		}
	}
}

func TestSizesHaveAGizmo(t *testing.T) {
	gizmos := map[string]string{}
	for name := range componentTypes {
		for _, f := range ComponentShapes(name) {
			if f.Gizmo != "" {
				gizmos[name+"."+f.Name] = f.Gizmo
			}
		}
	}
	assert.Equal(t, map[string]string{"Panel.Size": "size", "Shape.Size": "size", "Button.Size": "size", "Area.Size": "size", "View3D.Size": "size"}, gizmos)
}

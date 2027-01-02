package scene

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// The names come from Go, so a struct that gets another name would break the files of every game.
func TestTheNamesInFilesStay(t *testing.T) {
	assert.Equal(t, []api.ComponentName{
		"Anchor", "Area", "Button", "Camera", "Camera3D", "DepthSort", "Facing", "Fixed", "Light", "Menu", "MeshShape", "Model", "Panel", "Projection",
		"Realtime", "Script", "Shading", "Shape", "Sprite", "Stack", "Surroundings", "Text", "Theme", "Tilemap", "Transform3D", "View3D", "Window",
	}, EngineTypes().Names())
}

// The compiler cannot see that these constants are the names that Go has.
func TestFieldNamesAreThoseInGo(t *testing.T) {
	for _, of := range []any{&Transform{}, &Transform3D{}} {
		fields, err := value.Fields(of)
		require.NoError(t, err)
		for _, name := range []api.FieldName{api.PositionField, api.RotationField, api.ScaleField} {
			assert.GreaterOrEqual(t, indexOf(fields, name), 0, "%T has no %s", of, name)
		}
	}
}

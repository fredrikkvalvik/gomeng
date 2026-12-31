package scene

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// The compiler cannot see that these constants are the names that Go has.
func TestNamesAreThoseInGo(t *testing.T) {
	script, err := EngineTypes().New(string(ScriptComponent))
	require.NoError(t, err)
	assert.IsType(t, &Script{}, script.Data)
	place, err := EngineTypes().New(string(Transform3DComponent))
	require.NoError(t, err)
	assert.IsType(t, &Transform3D{}, place.Data)

	for _, of := range []any{&Transform{}, &Transform3D{}} {
		fields, err := value.Fields(of)
		require.NoError(t, err)
		for _, name := range []FieldName{PositionField, RotationField, ScaleField} {
			assert.GreaterOrEqual(t, indexOf(fields, name), 0, "%T has no %s", of, name)
		}
	}
}

func TestEntityID(t *testing.T) {
	id, err := NewEntityID("hero")
	require.NoError(t, err)
	assert.True(t, id.IsSet())
	_, err = NewEntityID("")
	assert.Error(t, err)
	assert.Panics(t, func() { MustEntityID("") })
}

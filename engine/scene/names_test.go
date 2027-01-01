package scene

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// The compiler cannot see that these constants are the names that Go has.
func TestNamesAreThoseInGo(t *testing.T) {
	for _, name := range EngineTypes().Names() {
		if name != api.ShapeComponent { // in Go, that is a Shape3D
			assert.True(t, strings.HasSuffix(EngineTypes().In(name), "."+string(name)), "%s is a %s", name, EngineTypes().In(name))
		}
	}

	for _, of := range []any{&Transform{}, &Transform3D{}} {
		fields, err := value.Fields(of)
		require.NoError(t, err)
		for _, name := range []api.FieldName{api.PositionField, api.RotationField, api.ScaleField} {
			assert.GreaterOrEqual(t, indexOf(fields, name), 0, "%T has no %s", of, name)
		}
	}
}

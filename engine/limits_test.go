package engine

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// The limits are for the editor, and check has them too. This compares the two.
func TestTheGameHasTheLimitsOfComponents(t *testing.T) {
	g := newSmall(t, "")
	for _, name := range scene.ComponentNames() {
		for _, f := range scene.ComponentShapes(name) {
			numbers := f.Shape.Numbers()
			if numbers == 0 && f.Shape.Kind != api.KindFloat && f.Shape.Kind != api.KindInt {
				continue
			}
			fits := func(number float64) bool {
				c, err := scene.NewComponent(name)
				require.NoError(t, err)
				require.NoError(t, g.check(c), "a new %s", name)
				if camera, ok := c.Data.(*scene.Camera3D); ok && f.Name == "Height" {
					camera.Angle = 0 // it only counts then
				}
				v := api.Value{Kind: api.KindFloat, Float: number}
				switch {
				case numbers > 0:
					v = api.Value{Kind: api.KindList}
					for range numbers {
						v.List = append(v.List, api.Value{Kind: api.KindFloat, Float: number})
					}
				case f.Shape.Kind == api.KindInt:
					v = api.Value{Kind: api.KindInt, Int: int64(number)}
				}
				require.NoError(t, value.SetField(c.Data, f.Name, v))
				return g.check(c) == nil
			}
			if name == "Projection" {
				continue // its fields only fit together
			}
			limits, field := scene.LimitsOf(name, f.Name), name+"."+f.Name
			if math.IsInf(limits.Least, -1) {
				assert.True(t, fits(-1), "%s has no least", field)
			} else {
				assert.Equal(t, !limits.Above, fits(limits.Least), "%s at its least", field)
				assert.False(t, fits(limits.Least-1), "%s below its least", field)
				assert.True(t, fits(limits.Least+1), "%s above its least", field)
			}
			if math.IsInf(limits.Most, 1) {
				assert.True(t, fits(5000), "%s has no most", field)
			} else {
				assert.True(t, fits(limits.Most), "%s at its most", field)
				assert.False(t, fits(limits.Most+1), "%s above its most", field)
			}
			assert.Equal(t, limits.Whole, !fits(limits.Least+1.5) && numbers > 0 && fits(5), "%s in whole numbers", field)
		}
	}
}

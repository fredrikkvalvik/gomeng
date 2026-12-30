package engine

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func TestNewComponentsAreFine(t *testing.T) {
	g := newSmall(t, "")
	for _, name := range g.components.Names() {
		c, err := g.components.New(name)
		require.NoError(t, err)
		assert.NoError(t, g.check(c), name)
	}
}

func TestLargestView(t *testing.T) {
	fields := scene.EngineTypes().Fields("View3D")
	at := slices.IndexFunc(fields, func(f api.FieldShape) bool { return f.Name == "Pixels" })
	assert.EqualValues(t, largestView, fields[at].Limits.Most)
}

package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func TestEveryComponentOfTheEngineHasAnIcon(t *testing.T) {
	seen := map[mark]string{}
	for _, name := range scene.EngineTypes().Names() {
		if name == scriptType {
			continue // each script is shown instead
		}
		m := componentMark(name)
		assert.NotEqual(t, packageMark, m, name)
		assert.Empty(t, seen[m], "%s has the same", name)
		seen[m] = name
	}
	assert.Equal(t, packageMark, componentMark("physics2d.Body"))
}

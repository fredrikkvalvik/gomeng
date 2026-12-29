package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// The text is only painted, so nothing else can ask for it.
func TestWhyThereIsNoPreview(t *testing.T) {
	m := newModel()
	p := newPreviewPanel(m.workbench)
	assert.Equal(t, "The game is not running.", p.message())
	m.running.Set(true)
	assert.Equal(t, "Loading the preview…", p.message())
	p.problem = "no sheet"
	assert.Equal(t, "no sheet", p.message())
}

func TestWholeNumbersInAVector(t *testing.T) {
	list := api.Value{Kind: api.KindList, List: []api.Value{{Kind: api.KindInt, Int: 2}, {Kind: api.KindInt, Int: 1}}}
	assert.Equal(t, api.Vec2{X: 2, Y: 1}, vectorOf(inFloats(list)))
}

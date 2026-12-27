package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/examples/mover/scripts"
)

// newMover loads the mover example without opening its window.
func newMover(t *testing.T) (*game, *scene.Entity) {
	t.Helper()
	t.Chdir("../examples/mover")
	g, err := newGame(Config{Scripts: scripts.Host(), Scene: "scenes/main.toml"})
	require.NoError(t, err)
	return g, g.scene.Entities()[0]
}

func TestApplyReachesTheRunningScript(t *testing.T) {
	g, e := newMover(t)
	number := api.Value{Kind: api.KindFloat, Float: 7}
	for i, c := range e.Components {
		script, ok := c.Data.(*scene.Script)
		if !ok {
			continue
		}
		require.NoError(t, g.Apply(scene.Edit{Entity: e.ID(), Component: i, Field: "Speed", Value: number}))
		fields, err := g.ScriptFields(c)
		require.NoError(t, err)
		assert.Contains(t, fields, api.Field{Name: "Speed", Value: number})
		assert.Contains(t, script.Fields.Fields, api.Field{Name: "Speed", Value: number})

		assert.Error(t, g.Apply(scene.Edit{Entity: e.ID(), Component: i, Field: "Missing", Value: number}))
		assert.NotContains(t, script.Fields.Fields, api.Field{Name: "Missing", Value: number})
		return
	}
	t.Fatal("the mover example has no script")
}

func TestApplyRefusesAMissingImage(t *testing.T) {
	g, e := newMover(t)
	for i, c := range e.Components {
		if sprite, ok := c.Data.(*scene.Sprite); ok {
			before := sprite.Image
			edit := scene.Edit{Entity: e.ID(), Component: i, Field: "Image", Value: api.Value{Kind: api.KindString, String: "missing.png"}}
			assert.Error(t, g.Apply(edit))
			assert.Equal(t, before, sprite.Image)
			return
		}
	}
	t.Fatal("the mover example has no sprite")
}

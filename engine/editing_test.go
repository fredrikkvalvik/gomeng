package engine

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/examples/mover/scripts"
)

// mover is the mover example, which takes half a second to load in dev builds.
var mover = sync.OnceValues(func() (*game, error) {
	return newGame(Config{Scripts: scripts.Host(), Scene: "scenes/main.toml"})
})

// newMover returns the mover example with a fresh scene, without a window.
func newMover(t *testing.T) (*game, *scene.Entity) {
	t.Helper()
	t.Chdir("../examples/mover")
	g, err := mover()
	require.NoError(t, err)
	s, _, err := scene.Load("scenes/main.toml")
	require.NoError(t, err)
	require.NoError(t, g.setScene(s, nil))
	return g, s.Entities()[0]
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

func TestLoadContinuesFromSavedState(t *testing.T) {
	g, e := newMover(t)
	for range 10 {
		g.scripts.Update(0.1)
	}
	saved, err := g.Save()
	require.NoError(t, err)
	require.Len(t, saved.Scripts, 1)
	at := e.Transform.Position

	g.scripts.Update(0.1)
	next := e.Transform.Position
	require.NotEqual(t, at, next)

	require.NoError(t, g.Load(saved))
	loaded := g.scene.Entity(e.ID())
	require.NotSame(t, e, loaded)
	assert.Equal(t, at, loaded.Transform.Position)
	g.scripts.Update(0.1)
	assert.Equal(t, next, loaded.Transform.Position, "the script did not continue where it was")
	assert.Equal(t, next, e.Transform.Position, "the old scene's script still runs")
}

func TestLoadWithoutStateStartsOver(t *testing.T) {
	g, e := newMover(t)
	start := e.Transform.Position
	doc, err := g.scene.Document()
	require.NoError(t, err)
	g.scripts.Update(0.1)
	first := e.Transform.Position
	g.scripts.Update(0.1)

	require.NoError(t, g.Load(scene.State{Document: doc}))
	loaded := g.scene.Entity(e.ID())
	assert.Equal(t, start, loaded.Transform.Position)
	saved, err := g.Save()
	require.NoError(t, err)
	assert.Empty(t, saved.Scripts, "no script has started")
	g.scripts.Update(0.1)
	assert.Equal(t, first, loaded.Transform.Position)
}

func TestLoadThatFailsKeepsTheOldScene(t *testing.T) {
	g, e := newMover(t)
	doc, err := g.scene.Document()
	require.NoError(t, err)
	doc.Entities = append(doc.Entities, scene.EntityData{ID: "bad", Name: "Bad", Transform: scene.NewTransform(), Components: []scene.ComponentData{
		{Type: "Sprite", Fields: []api.Field{{Name: "Image", Value: api.Value{Kind: api.KindString, String: "missing.png"}}}},
	}})
	assert.Error(t, g.Load(scene.State{Document: doc}))
	assert.Same(t, e, g.scene.Entity(e.ID()))
	before := e.Transform.Position
	g.scripts.Update(0.1)
	assert.NotEqual(t, before, e.Transform.Position, "the old scripts must still run")
}

package engine

import (
	"fmt"
	"os"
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
	return newGame(api.GameSettings{}, scripts.Host())
})

// newMover returns the mover example with a fresh scene, without a window.
func newMover(t *testing.T) (*game, *scene.Entity) {
	t.Helper()
	t.Chdir("../examples/mover")
	g, err := mover()
	require.NoError(t, err)
	require.NoError(t, g.Load(fromFile(t, "scenes/main.toml")))
	return g, g.current.scene.Entities()[0]
}

// fromFile is what the editor sends when it opens a scene.
func fromFile(t testing.TB, path string) scene.GameState {
	t.Helper()
	s, _, err := scene.EngineTypes().Load(os.DirFS("."), path)
	require.NoError(t, err)
	doc, err := s.Document()
	require.NoError(t, err)
	return scene.GameState{Editing: path, Current: scene.State{File: path, Document: doc}}
}

func TestApplyReachesTheRunningScript(t *testing.T) {
	g, e := newMover(t)
	number := api.Value{Kind: api.KindFloat, Float: 7}
	for i, c := range e.Components {
		script, ok := c.Data.(*scene.Script)
		if !ok {
			continue
		}
		require.NoError(t, g.Apply(scene.SetField{Entity: scene.EntityID(e.ID()), Component: i, Field: "Speed", Value: number}))
		fields, err := g.ScriptFields(c)
		require.NoError(t, err)
		assert.Contains(t, fields, api.Field{Name: "Speed", Value: number})
		assert.Contains(t, script.Fields.Fields, api.Field{Name: "Speed", Value: number})

		assert.Error(t, g.Apply(scene.SetField{Entity: scene.EntityID(e.ID()), Component: i, Field: "Missing", Value: number}))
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
			edit := scene.SetField{Entity: scene.EntityID(e.ID()), Component: i, Field: "Image", Value: api.Value{Kind: api.KindString, String: "missing.png"}}
			assert.Error(t, g.Apply(edit))
			assert.Equal(t, before, sprite.Image)
			return
		}
	}
	t.Fatal("the mover example has no sprite")
}

// scriptOf returns the index of the entity's script and its running fields.
func scriptOf(t *testing.T, g *game, e *scene.Entity) (index int, fields func() []api.Field) {
	t.Helper()
	for i, c := range e.Components {
		if _, ok := c.Data.(*scene.Script); ok {
			return i, func() []api.Field {
				fields, err := g.ScriptFields(c)
				require.NoError(t, err)
				return fields
			}
		}
	}
	require.Fail(t, "the entity has no script")
	return 0, nil
}

func TestUndoOfAFirstEditBringsBackTheDefault(t *testing.T) {
	g, _ := newMover(t)
	add, id := g.current.scene.NewEntity("new", "")
	add.Entities[0].Components = []scene.ComponentData{{Type: "Script", Fields: []api.Field{{Name: "Name", Value: api.Value{Kind: api.KindString, String: "Mover"}}}}}
	require.NoError(t, g.Apply(add))
	i, fields := scriptOf(t, g, g.current.scene.Entity(string(id)))
	defaults := fields()
	edit := scene.SetField{Entity: id, Component: i, Field: "Speed", Value: api.Value{Kind: api.KindFloat, Float: 77}}
	require.NoError(t, g.Apply(edit))
	assert.NotEqual(t, defaults, fields())
	edit.Value = api.Value{}
	require.NoError(t, g.Apply(edit))
	assert.Equal(t, defaults, fields())
}

func TestStructureEditsReachTheScripts(t *testing.T) {
	g, e := newMover(t)
	duplicate, id, err := g.current.scene.Duplicate(scene.EntityID(e.ID()))
	require.NoError(t, err)
	require.NoError(t, g.Apply(duplicate))
	added := g.current.scene.Entity(string(id))
	start := added.Transform.Position
	g.step(0.1)
	assert.NotEqual(t, start, added.Transform.Position, "the new script does not run")
	require.Len(t, g.current.scripts, 2)

	i, _ := scriptOf(t, g, added)
	require.NoError(t, g.Apply(scene.RemoveComponent{Entity: id, Index: i}))
	assert.Len(t, g.current.scripts, 1)
	at := added.Transform.Position
	g.step(0.1)
	assert.Equal(t, at, added.Transform.Position, "the removed script still runs")

	at = e.Transform.Position
	require.NoError(t, g.Apply(scene.RemoveEntity{Entity: scene.EntityID(e.ID())}))
	g.step(0.1)
	assert.Equal(t, at, e.Transform.Position, "the removed entity's script still runs")
	assert.Empty(t, g.current.scripts)
}

func TestRefusedStructureEditsChangeNothing(t *testing.T) {
	g, e := newMover(t)
	text := func(name, s string) []api.Field {
		return []api.Field{{Name: name, Value: api.Value{Kind: api.KindString, String: s}}}
	}
	before, err := g.current.scene.Document()
	require.NoError(t, err)
	good := scene.ComponentData{Type: "Script", Fields: text("Name", "Mover")}
	for name, bad := range map[string]scene.ComponentData{
		"script": {Type: "Script", Fields: text("Name", "Missing")},
		"image":  {Type: "Sprite", Fields: text("Image", "missing.png")},
	} {
		add, _ := g.current.scene.NewEntity("new", "")
		add.Entities[0].Components = []scene.ComponentData{good, bad}
		assert.Error(t, g.Apply(add), name)
		assert.Error(t, g.Apply(scene.AddComponent{Entity: scene.EntityID(e.ID()), Component: bad}), name)
		after, err := g.current.scene.Document()
		require.NoError(t, err)
		assert.Equal(t, before, after, name)
		assert.Len(t, g.current.scripts, 1, name)
	}
	assert.NoError(t, g.Apply(scene.AddComponent{Entity: scene.EntityID(e.ID()), Component: scene.ComponentData{Type: "Sprite"}}), "its image can be chosen later")
}

func TestLoadContinuesFromSavedState(t *testing.T) {
	g, e := newMover(t)
	for range 10 {
		g.step(0.1)
	}
	saved, err := g.Save()
	require.NoError(t, err)
	require.Len(t, saved.Current.Scripts, 1)
	at := e.Transform.Position

	g.step(0.1)
	next := e.Transform.Position
	require.NotEqual(t, at, next)

	require.NoError(t, g.Load(saved))
	loaded := g.current.scene.Entity(e.ID())
	require.NotSame(t, e, loaded)
	assert.Equal(t, at, loaded.Transform.Position)
	g.step(0.1)
	assert.Equal(t, next, loaded.Transform.Position, "the script did not continue where it was")
	assert.Equal(t, next, e.Transform.Position, "the old scene's script still runs")
}

func TestLoadWithoutStateStartsOver(t *testing.T) {
	g, e := newMover(t)
	start := e.Transform.Position
	doc, err := g.current.scene.Document()
	require.NoError(t, err)
	g.step(0.1)
	first := e.Transform.Position
	g.step(0.1)

	require.NoError(t, g.Load(scene.GameState{Current: scene.State{Document: doc}}))
	loaded := g.current.scene.Entity(e.ID())
	assert.Equal(t, start, loaded.Transform.Position)
	saved, err := g.Save()
	require.NoError(t, err)
	assert.Empty(t, saved.Current.Scripts, "no script has started")
	g.step(0.1)
	assert.Equal(t, first, loaded.Transform.Position)
}

func TestLoadThatFailsKeepsTheOldScene(t *testing.T) {
	g, e := newMover(t)
	doc, err := g.current.scene.Document()
	require.NoError(t, err)
	doc.Entities = append(doc.Entities, scene.EntityData{ID: "bad", Name: "Bad", Transform: scene.NewTransform(), Components: []scene.ComponentData{
		{Type: "Script", Fields: []api.Field{{Name: "Name", Value: textValue("Missing")}}},
	}})
	assert.Error(t, g.Load(scene.GameState{Current: scene.State{Document: doc}}))
	assert.Same(t, e, g.current.scene.Entity(e.ID()))
	before := e.Transform.Position
	g.step(0.1)
	assert.NotEqual(t, before, e.Transform.Position, "the old scripts must still run")
}

func TestAStepIsMadeWholeOrNotAtAll(t *testing.T) {
	for _, strayed := range []bool{false, true} {
		t.Run(fmt.Sprintf("strayed %t", strayed), func(t *testing.T) {
			g := newSmall(t, "old")
			w := g.current
			w.strayed = strayed
			before := len(w.scene.Entities())
			tree, id := w.scene.NewEntity("Tree", "")
			first := w.scene.Entity("first1")
			do := func(field scene.FieldName) scene.Edit {
				return scene.SetField{Entity: "first1", Component: 0, Field: field, Value: textValue("new")}
			}
			layer := scene.SetField{Entity: id, Component: scene.TransformIndex, Field: "Layer", Value: api.Value{Kind: api.KindInt, Int: 7}}

			require.Error(t, g.Apply(scene.Together{Edits: []scene.Edit{tree, layer, do("Do"), do("Missing")}}))
			assert.Len(t, w.scene.Entities(), before)
			assert.Equal(t, "old", field(t, g, first, "Do").String, "the script has its old value again")

			require.NoError(t, g.Apply(scene.Together{Edits: []scene.Edit{tree, layer, do("Do")}}))
			assert.Equal(t, 7, w.scene.Entity(string(id)).Transform.Layer)
			assert.Equal(t, "new", field(t, g, first, "Do").String)
		})
	}
}

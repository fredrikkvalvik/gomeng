//go:build dev

package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/scripts"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// stagehand is an editor that has a scene open.
type stagehand struct {
	editorlink.Link
	playing bool
	redrawn int
}

func (s *stagehand) Connected() bool { return true }
func (s *stagehand) Playing() bool   { return s.playing }
func (s *stagehand) Redraw()         { s.redrawn++ }

// set is a scene with a BoardView on the entity "view", below "table".
type set struct {
	t      *testing.T
	g      *game
	editor *stagehand
}

func openSet(t *testing.T, board string) *set {
	t.Helper()
	skipIfShort(t)
	g, _ := previewed(t, "testdata/world")
	s := &set{t, g, &stagehand{Link: editorlink.None}}
	g.editor = s.editor
	t.Cleanup(g.scenery.close)
	s.store([]scripts.BoardTile{{Name: "a", Says: "first"}, {Name: "b", Place: api.Vec2{X: 50}}})
	table, view := scene.NewTransform(), scene.NewTransform()
	table.Position, view.Position = api.Vec2{X: 1}, api.Vec2{X: 100, Y: 20}
	fields := []api.Field{}
	if board != "" {
		fields = append(fields, api.Field{Name: "Board", Value: api.Value{Kind: api.KindString, String: board}})
	}
	require.NoError(t, g.Load(scene.GameState{Editing: "scenes/set.toml", Current: scene.State{File: "scenes/set.toml", Document: scene.Document{Format: scene.Format, Entities: []scene.EntityData{
		{ID: "table", Name: "Table", Transform: table},
		{ID: "view", Name: "View", Parent: "table", Transform: view, Components: []scene.ComponentData{{Type: api.ScriptComponent, Fields: []api.Field{
			{Name: api.NameField, Value: api.Value{Kind: api.KindString, String: "BoardView"}},
			{Name: api.FieldsField, Value: api.Value{Kind: api.KindStruct, Fields: fields}},
		}}}},
	}}}}))
	g.scenery.update(g)
	require.Eventually(t, func() bool {
		g.scenery.update(g)
		return g.scenery.copying == nil
	}, 10*time.Second, time.Millisecond)
	return s
}

func (s *set) store(tiles []scripts.BoardTile) {
	s.t.Helper()
	v, err := value.Of(tiles)
	require.NoError(s.t, err)
	require.NoError(s.t, s.g.EditData(data.SetField{Table: "boards", Key: "one", Field: "Tiles", Value: v}))
	s.g.scenery.update(s.g)
}

func (s *set) set(field api.FieldName, to any) {
	s.t.Helper()
	v, err := value.Of(to)
	require.NoError(s.t, err)
	require.NoError(s.t, s.g.Apply(scene.SetField{Entity: "view", Component: 0, Field: field, Value: v}))
	s.g.scenery.update(s.g)
}

func (s *set) places() (all []api.Vec2) {
	for _, e := range s.g.scenery.shown() {
		all = append(all, e.Transform.Position)
	}
	return all
}

func (s *set) calls() int64 {
	s.t.Helper()
	view := s.g.scenery.game.Entity("view")
	return field(s.t, s.g.scenery.game, view, "Calls").Int
}

func TestAPreviewInTheScene(t *testing.T) {
	s := openSet(t, "one")
	require.NoError(t, s.g.scenery.problem)
	shown := s.g.scenery.shown()
	require.Len(t, shown, 2)
	first := s.places()
	assert.Equal(t, 100., first[0].X, "it is where the entity is, and not where Start puts it")
	assert.Equal(t, 150., first[1].X)
	assert.Equal(t, "first", field(t, s.g.scenery.game, shown[0], "Text").String)

	calls, redrawn := s.calls(), s.editor.redrawn
	for range 30 {
		s.g.scenery.update(s.g)
	}
	assert.Equal(t, calls, s.calls(), "nothing has changed")
	assert.Equal(t, redrawn, s.editor.redrawn)

	s.set("Move", 7.)
	assert.Equal(t, calls+1, s.calls())
	assert.Equal(t, shown, s.g.scenery.shown(), "they are the same entities")
	assert.Equal(t, []api.Vec2{{X: 107, Y: first[0].Y}, {X: 157, Y: first[1].Y}}, s.places(), "the luck is the same")

	s.store([]scripts.BoardTile{{Name: "b", Says: "second"}})
	require.Equal(t, shown[1:], s.g.scenery.shown())
	assert.Equal(t, "second", field(t, s.g.scenery.game, shown[1], "Text").String)

	place, err := value.Of(api.Vec2{X: 300})
	require.NoError(t, err)
	require.NoError(t, s.g.Apply(scene.SetField{Entity: "view", Component: scene.TransformIndex, Field: "Position", Value: place}))
	s.g.scenery.update(s.g)
	assert.Equal(t, 307., s.places()[0].X, "it follows its entity")
}

func TestAPreviewIsNotInTheGame(t *testing.T) {
	s := openSet(t, "one")
	require.Len(t, s.g.scenery.shown(), 2)
	saved, err := s.g.Save()
	require.NoError(t, err)
	assert.Len(t, saved.Current.Document.Entities, 2)
	_, others := s.g.Running()
	for _, other := range others {
		assert.False(t, other.Made)
	}

	s.editor.playing = true
	s.g.scenery.update(s.g)
	assert.Empty(t, s.g.scenery.shown())
	s.g.begin()
	s.g.step(1. / 60)
	s.editor.playing = false
	s.g.scenery.update(s.g)
	assert.Empty(t, s.g.scenery.shown(), "in a pause, one sees the game")

	require.NoError(t, s.g.Load(saved))
	s.g.scenery.update(s.g)
	assert.Len(t, s.g.scenery.shown(), 2, "it has stopped")
}

func TestPreviewsInTheSceneThatCannotBeSeen(t *testing.T) {
	s := openSet(t, "")
	assert.Empty(t, s.g.scenery.shown(), "the board is not chosen yet")
	assert.Empty(t, s.g.ScriptProblem())

	s.set("Board", "one")
	require.Eventually(t, func() bool {
		s.g.scenery.update(s.g)
		return len(s.g.scenery.shown()) == 2
	}, 10*time.Second, time.Millisecond)
	s.set("Wrong", true)
	assert.Empty(t, s.g.scenery.shown())
	assert.Contains(t, s.g.ScriptProblem(), "the board is wrong")
	s.set("Wrong", false)
	assert.Len(t, s.g.scenery.shown(), 2)
	assert.Empty(t, s.g.ScriptProblem())

	s.set("Loose", true)
	assert.Len(t, s.g.scenery.shown(), 2)
	s.set("Move", 3.)
	assert.Len(t, s.g.scenery.shown(), 2, "those from Spawn are made again")
	assert.Equal(t, 103., s.places()[0].X)
}

func TestClicksOnAPreview(t *testing.T) {
	s := openSet(t, "one")
	s.store([]scripts.BoardTile{{Name: "a", Crate: true}})
	s.set("Move", -100.)
	require.Len(t, s.g.scenery.shown(), 2, "the crate has a label")
	eye := &scene.Eye{Distance: 8}
	hit := s.g.At(api.Vec2{X: 160, Y: 90}, eye)
	require.NotNil(t, hit)
	assert.Equal(t, api.EntityID("view"), hit.ID())
	assert.Nil(t, s.g.At(api.Vec2{X: 1, Y: 1}, eye))
	assert.NotNil(t, s.g.Extent().World, "the editor can look at all of it")
}

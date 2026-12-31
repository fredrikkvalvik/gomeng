package session

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// names returns what the entity tree shows.
func (s *studio) names() (names []string) {
	for _, e := range s.viewer.view().Entities {
		names = append(names, e.Name)
	}
	return names
}

// change returns the next edit that arrives in the game.
func (s *studio) change(p *player) protocol.Change {
	s.t.Helper()
	c, ok := (<-p.received).(protocol.Change)
	require.True(s.t, ok)
	return c
}

func TestUndoAndRedo(t *testing.T) {
	s, p := running(t)
	s.Undo()
	s.Redo()
	assert.Empty(t, p.received, "there is nothing to undo or redo")

	id, err := s.Add(New{Parent: scene.EntityID(s.id)})
	require.NoError(t, err)
	require.NoError(t, s.Edit(scene.Rename{Entity: id, Name: "Tower"}))
	require.NoError(t, s.Move(id, scene.Destination{Before: scene.EntityID(s.id)}))
	copied, err := s.Duplicate(id)
	require.NoError(t, err)
	assert.NotEqual(t, id, copied)
	history := [][]string{
		{"Square", "Child"},
		{"Square", "Child", "Entity"},
		{"Square", "Child", "Tower"},
		{"Tower", "Square", "Child"},
		{"Tower", "Tower copy", "Square", "Child"},
	}
	assert.Equal(t, history[4], s.names())

	// A game that follows the messages must end up with the same scene.
	follower, _, err := scene.EngineTypes().FromDocument(p.begin.State.Current.Document)
	require.NoError(t, err)
	follow := func() {
		_, err := follower.Apply(s.change(p).Edit)
		require.NoError(t, err)
		var names []string
		for _, e := range follower.Entities() {
			names = append(names, e.Name)
		}
		assert.Equal(t, s.names(), names)
	}
	for range 3 {
		_, err := follower.Apply(s.change(p).Edit)
		require.NoError(t, err)
	}
	follow()
	for i := 3; i >= 0; i-- {
		s.Undo()
		assert.Equal(t, history[i], s.names())
		follow()
	}
	view := s.viewer.view()
	assert.False(t, view.CanUndo)
	assert.True(t, view.CanRedo)
	assert.False(t, view.Unsaved, "the scene is as it was")
	for _, want := range history[1:] {
		s.Redo()
		assert.Equal(t, want, s.names())
		follow()
	}

	s.Undo()
	require.NoError(t, s.Edit(scene.Rename{Entity: id, Name: "Other"}))
	assert.False(t, s.viewer.view().CanRedo, "a new edit ends what could be redone")
}

func TestUndoWithoutAGame(t *testing.T) {
	s, p := running(t)
	require.NoError(t, s.Edit(scene.Rename{Entity: scene.EntityID(s.id), Name: "Tower"}))
	p.quit <- nil
	s.waitFor(t, "stopped", inPhase(Stopped))
	s.Undo()
	assert.Equal(t, []string{"Square", "Child"}, s.names())
}

func TestRefusedEditsTakeWhatDependsOnThemAlong(t *testing.T) {
	s, p := running(t)
	id, err := s.Add(New{})
	require.NoError(t, err)
	require.NoError(t, s.Edit(scene.Rename{Entity: scene.EntityID(s.id), Name: "Tower"}))
	require.NoError(t, s.Edit(scene.Rename{Entity: id, Name: "Lost"}))
	added := s.change(p)
	s.change(p)
	lost := s.change(p)
	for _, refused := range []protocol.Refused{{ID: added.ID, Reason: "no room"}, {ID: lost.ID, Reason: "there is no entity"}} {
		require.NoError(t, p.conn.Send(refused))
	}
	require.NoError(t, p.conn.Send(protocol.Scripts{Names: []string{"Mover"}})) // tells that both have been handled
	view := s.waitFor(t, "handled", func(v View) bool { return len(v.Scripts) == 1 })
	assert.Equal(t, "no room", view.Problem, "the first reason explains the rest")
	assert.Equal(t, []string{"Tower", "Child"}, s.names())

	s.Undo()
	assert.Equal(t, []string{"Square", "Child"}, s.names())
	assert.False(t, s.viewer.view().CanUndo, "refused edits must not stay in the history")
}

func TestRefusedUndo(t *testing.T) {
	s, p := running(t)
	require.NoError(t, s.Edit(s.speed(3)))
	s.change(p)
	s.Undo()
	require.NoError(t, p.conn.Send(protocol.Refused{ID: s.change(p).ID, Reason: "no"}))
	view := s.waitFor(t, "refused", func(v View) bool { return v.Problem == "no" })
	assert.True(t, view.Unsaved, "the edit is still there")
	assert.False(t, view.CanUndo || view.CanRedo)
}

func TestRemovingTheSelectedEntity(t *testing.T) {
	s, p := running(t)
	s.Select(s.id)
	<-p.received
	require.NoError(t, s.Edit(scene.RemoveEntity{Entity: scene.EntityID(s.id)}))
	assert.Nil(t, s.viewer.view().Selected)
	assert.Empty(t, s.names())
	s.Undo()
	assert.Equal(t, s.id, s.viewer.view().Selected.ID)
}

// Things are added where the user points, whatever they move with.
func TestAddAtAPlace(t *testing.T) {
	s, _ := running(t)
	placeOf := func(id scene.EntityID) api.Vec2 { return s.inScene(id).Transform.Position }
	view := scene.Matrix{A: 2, D: 2, X: 100, Y: 50} // enlarged twice, with the origin at 100, 50

	parent, err := s.Add(New{Name: "Rock", Place: OnScreen{At: api.Vec2{X: 120, Y: 60}, View: view}})
	require.NoError(t, err)
	assert.Equal(t, "Rock", s.inScene(parent).Name)
	assert.Equal(t, api.Vec2{X: 10, Y: 5}, placeOf(parent))
	child, err := s.Add(New{Parent: parent, Place: OnScreen{At: api.Vec2{X: 121, Y: 60}, View: view}})
	require.NoError(t, err)
	assert.Equal(t, api.Vec2{X: 0.5}, placeOf(child))

	snapped, err := s.Add(New{Place: OnScreen{At: api.Vec2{X: 120, Y: 66}, View: view, Step: 4, Unit: 2}})
	require.NoError(t, err)
	assert.Equal(t, api.Vec2{X: 12, Y: 8}, placeOf(snapped))

	model := scene.ComponentData{Type: "Model"}
	first, err := s.Add(New{Components: []scene.ComponentData{model}, Place: InWorld{At: api.Vec3{X: 1.23456, Z: -3}}})
	require.NoError(t, err)
	second, err := s.Add(New{Parent: first, Place: InWorld{At: api.Vec3{X: 2.23, Z: -3}}})
	require.NoError(t, err)
	in3D := func(id scene.EntityID) api.Vec3 {
		return scene.ComponentsOf[scene.Transform3D](s.inScene(id))[0].Position
	}
	assert.Equal(t, api.Vec3{X: 1.23, Z: -3}, in3D(first))
	assert.Equal(t, api.Vec3{X: 1}, in3D(second))
	assert.Equal(t, api.Vec3{X: 1, Y: 1, Z: 1}, scene.ComponentsOf[scene.Transform3D](s.inScene(first))[0].Scale)

	s.Undo()
	s.Undo()
	assert.Nil(t, s.inScene(first), "a place and what it shows are one step")
}

func TestARefusedStepLeavesNothing(t *testing.T) {
	s, p := withWeapons(t)
	add := data.Add{Table: "weapons", Entry: api.DataEntry{Key: "axe"}}
	s.update(func() {
		weapons := s.data.tables[slices.IndexFunc(s.data.tables, func(t *table) bool { return t.Name == "weapons" })]
		require.NoError(t, s.do(&step{do: []documentEdit{
			sceneEdit{s.scene, s.speed(3)}, tableEdit{weapons, add}, sceneEdit{s.scene, scene.Rename{Entity: scene.EntityID(s.id), Name: "Hero"}},
		}}))
	})
	assert.Equal(t, protocol.ChangeData{Edit: add}, <-p.received)
	told := s.change(p)
	assert.Equal(t, scene.Together{Edits: []scene.Edit{s.speed(3), scene.Rename{Entity: scene.EntityID(s.id), Name: "Hero"}}}, told.Edit, "all that the game can refuse is one edit")
	assert.Contains(t, s.keys("weapons"), "axe")

	require.NoError(t, p.conn.Send(protocol.Refused{ID: told.ID, Reason: "no"}))
	view := s.waitFor(t, "refused", func(v View) bool { return v.Problem == "no" })
	assert.False(t, view.Unsaved || view.CanUndo)
	assert.NotContains(t, s.keys("weapons"), "axe")
	loaded := (<-p.received).(protocol.LoadData)
	for _, table := range loaded.Tables {
		assert.False(t, slices.ContainsFunc(table.Entries, func(e api.DataEntry) bool { return e.Key == "axe" }))
	}
}

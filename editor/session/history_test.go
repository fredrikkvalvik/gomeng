package session

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	id, err := s.Add(s.id)
	require.NoError(t, err)
	require.NoError(t, s.Edit(scene.Rename{Entity: id, Name: "Tower"}))
	require.NoError(t, s.Move(id, "", s.id))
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
	follower, _, err := scene.FromDocument(p.begin.State.Current.Document)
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
	require.NoError(t, s.Edit(scene.Rename{Entity: s.id, Name: "Tower"}))
	p.quit <- nil
	s.waitFor(t, "stopped", inPhase(Stopped))
	s.Undo()
	assert.Equal(t, []string{"Square", "Child"}, s.names())
}

func TestRefusedEditsTakeWhatDependsOnThemAlong(t *testing.T) {
	s, p := running(t)
	id, err := s.Add("")
	require.NoError(t, err)
	require.NoError(t, s.Edit(scene.Rename{Entity: s.id, Name: "Tower"}))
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
	require.NoError(t, s.Edit(scene.RemoveEntity{Entity: s.id}))
	assert.Nil(t, s.viewer.view().Selected)
	assert.Empty(t, s.names())
	s.Undo()
	assert.Equal(t, s.id, s.viewer.view().Selected.ID)
}

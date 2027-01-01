package editortest

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	_ "github.com/fredrikkvalvik/gomeng/examples/mover/scripts" // the game's own scripts, which the Game here runs too
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// TestGameIsLikeARealOne does the same to a Game as to a real one, and compares what they
// answer. Add what a new test relies on. Without a window, a real one sends no pictures.
func TestGameIsLikeARealOne(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	t.Setenv(protocol.WindowlessEnv, "1")
	examples, err := filepath.Abs("../../examples")
	require.NoError(t, err)
	dir := paths.OnDisk(examples).Join("mover")
	real, err := session.FromSource(dir, session.NewLog(func([]session.LogLine) {}))
	require.NoError(t, err)
	want, got := talkTo(t, real, dir), talkTo(t, newGame(t, dir), dir)
	require.Len(t, got, len(want))
	for i := range want {
		require.Equal(t, want[i], got[i], "after "+want[i].To) // what comes after it can be wrong because of it
	}
}

type answer struct {
	To      string
	Answers []protocol.Message
}

// talkTo runs a game and returns what it answers.
func talkTo(t *testing.T, from session.Launcher, dir paths.OnDisk) (all []answer) {
	t.Helper()
	ctx, stop := context.WithTimeout(t.Context(), time.Minute)
	defer stop()
	defer from.Clean()
	_, err := from.Build(ctx)
	require.NoError(t, err)
	connected, exited, err := from.Start(ctx)
	require.NoError(t, err)
	defer func() { stop(); <-exited }()
	var conn *protocol.Conn
	select {
	case c := <-connected:
		defer c.Close()
		conn = protocol.NewConn(c)
	case <-ctx.Done():
		require.NoError(t, ctx.Err())
	}
	require.NoError(t, conn.ReceiveHello())
	next := func() protocol.Message {
		m, err := conn.Receive()
		require.NoError(t, err)
		return m
	}
	// until returns the answers up to one that is what we wait for. How often a game tells about
	// itself is up to it.
	until := func(last func(protocol.Message) bool) (answers []protocol.Message) {
		for {
			switch m := next(); {
			case last(m):
				return append(answers, m)
			default:
				switch m.(type) {
				case protocol.Refused, protocol.Ready, protocol.Scripts, protocol.Types, protocol.Picked:
					answers = append(answers, m)
				}
			}
		}
	}

	id := 0
	do := func(what string, messages ...protocol.Message) {
		t.Helper()
		for _, m := range messages {
			require.NoError(t, conn.Send(m))
		}
		// Whatever comes after the answer to this is from after the messages.
		id++
		require.NoError(t, conn.Send(protocol.Measure{ID: id}))
		answers := until(func(m protocol.Message) bool { return isMeasured(m, id) })
		all = append(all, answer{what, answers})
	}
	state := func(what string, entity api.EntityID) {
		t.Helper()
		require.NoError(t, conn.Send(protocol.Select{Entity: entity}))
		all = append(all, answer{what, until(func(m protocol.Message) bool { s, ok := m.(protocol.EntityState); return ok && s.ID == entity })})
	}

	loaded, _, err := scene.EngineTypes().Load(os.DirFS(string(dir)), startScene)
	require.NoError(t, err)
	doc, err := loaded.Document()
	require.NoError(t, err)
	begin := scene.GameState{Current: scene.State{File: startScene, Document: doc}, Editing: startScene}
	require.NoError(t, conn.Send(protocol.Begin{State: begin}))
	all = append(all, answer{"Begin", until(func(m protocol.Message) bool { _, ok := m.(protocol.Types); return ok })})

	square := loaded.Entities()[0]
	const sprite, mover = 0, 1
	entity := square.ID()
	set := func(component int, field api.FieldName, v any) protocol.Change {
		to := api.Value{}
		if v != nil {
			to, err = value.Of(v)
			require.NoError(t, err)
		}
		return protocol.Change{ID: 7, Edit: scene.SetField{Entity: entity, Component: component, Field: field, Value: to}}
	}
	change := func(what string, m protocol.Change) {
		t.Helper()
		do(what, m)
		state("the state after "+what, square.ID())
	}
	state("Select", square.ID())
	change("a field of a script", set(mover, "Speed", 5.0))
	change("a field without a value", set(mover, "Speed", nil))
	change("a value that does not fit", set(mover, "Speed", "fast"))
	change("a field that is not there", set(mover, "Height", 1.0))
	change("a position", set(scene.TransformIndex, "Position", api.Vec2{X: 100, Y: 50}))
	change("an image that is not there", set(sprite, "Image", "assets/none.png"))
	change("a component that is not there", set(9, "Speed", 5.0))
	change("one more script", protocol.Change{ID: 8, Edit: scene.AddComponent{Entity: entity, Index: 2, Component: scene.ComponentData{Type: "Script", Fields: []api.Field{{Name: "Name", Value: shortText("Mover")}}}}})
	change("a script that is not there", protocol.Change{ID: 9, Edit: scene.AddComponent{Entity: entity, Index: 2, Component: scene.ComponentData{Type: "Script", Fields: []api.Field{{Name: "Name", Value: shortText("Nobody")}}}}})
	const child = "child1" // the same for both games
	add, _ := loaded.NewEntity("Child", entity)
	add.Entities[0].ID = child
	do("a new entity", protocol.Change{ID: 10, Edit: add})
	state("the state of the new entity", child)
	do("a click in the middle", protocol.Pick{ID: 1, At: api.Vec2{X: 100, Y: 50}})
	do("a click just inside", protocol.Pick{ID: 2, At: api.Vec2{X: 115.5, Y: 65.5}})
	do("a click just outside", protocol.Pick{ID: 3, At: api.Vec2{X: 116.5, Y: 50}})
	do("an entity that goes", protocol.Change{ID: 11, Edit: scene.RemoveEntity{Entity: child}})
	do("Load", protocol.Load{State: begin})
	state("the state after Load", square.ID())
	require.NoError(t, conn.Send(protocol.Save{}))
	for _, m := range until(func(m protocol.Message) bool { _, ok := m.(protocol.Saved); return ok }) {
		if saved, ok := m.(protocol.Saved); ok {
			all = append(all, answer{"Save", []protocol.Message{protocol.Saved{Problem: saved.Problem, State: scene.GameState{Current: scene.State{Document: saved.State.Current.Document}}}}})
		}
	}
	return all
}

func isMeasured(m protocol.Message, id int) bool {
	measured, ok := m.(protocol.Measured)
	return ok && measured.ID == id
}

func shortText(s string) api.Value { return api.Value{Kind: api.KindString, String: s} }

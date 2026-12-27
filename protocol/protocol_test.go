package protocol

import (
	"image"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// pipe returns two connected ends.
func pipe(t *testing.T) (a, b *Conn) {
	t.Helper()
	x, y := net.Pipe()
	t.Cleanup(func() { x.Close(); y.Close() })
	return NewConn(x), NewConn(y)
}

func TestEveryMessageArrives(t *testing.T) {
	number := api.Value{Kind: api.KindFloat, Float: 1.5}
	fields := []api.Field{
		{Name: "Off", Value: api.Value{Kind: api.KindBool}}, // gob leaves out zero values
		{Name: "List", Value: api.Value{Kind: api.KindList, List: []api.Value{number}}},
	}
	state := scene.State{
		Document: scene.Document{Format: 1},
		Scripts:  []scene.ScriptState{{Entity: "a", Snapshot: api.Snapshot{Script: "Mover", Fields: fields, State: []byte{1}}}},
	}
	messages := []Message{
		Hello{Version: Version},
		Scene{Document: scene.Document{Format: 1, Entities: []scene.EntityData{{ID: "a", Name: "A", Transform: scene.NewTransform()}}}},
		EntityState{ID: "a", Transform: scene.NewTransform(), Components: []ComponentState{{Type: "Script", Script: "Mover", Fields: fields}}},
		Select{Entity: "a"},
		Select{},
		Ready{Problem: "no"},
		Refused{ID: 3, Reason: "no"},
		Scripts{},
		Saved{State: state, Window: image.Pt(3, 4)},
		Begin{},
		Begin{State: &state, Window: &image.Point{X: 3}},
		Load{State: state},
		Save{},
		Change{ID: 3, Edit: scene.Edit{Entity: "a", Component: scene.TransformIndex, Field: "Rotation", Value: number}},
		Play{Playing: true},
		Play{},
	}
	from, to := pipe(t)
	go func() {
		for _, m := range messages {
			from.Send(m)
		}
	}()
	for _, want := range messages {
		got, err := to.Receive()
		require.NoError(t, err)
		assert.Equal(t, want, got)
	}
}

func TestReceiveHello(t *testing.T) {
	receive := func(first Message) error {
		from, to := pipe(t)
		go from.Send(first)
		return to.ReceiveHello()
	}
	assert.NoError(t, receive(Hello{Version: Version}))
	assert.ErrorContains(t, receive(Hello{Version: Version + 1}), "version 3")
	assert.ErrorContains(t, receive(Play{}), "not Hello")
}

func TestReceiveFailsWhenTheOtherSideCloses(t *testing.T) {
	a, b := pipe(t)
	require.NoError(t, a.Close())
	_, err := b.Receive()
	assert.Error(t, err)
}

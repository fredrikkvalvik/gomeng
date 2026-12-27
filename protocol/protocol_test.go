package protocol

import (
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
	messages := []Message{
		Hello{Version: Version},
		Scene{Document: scene.Document{Format: 1, Entities: []scene.EntityData{{ID: "a", Name: "A", Transform: scene.NewTransform()}}}},
		EntityState{ID: "a", Transform: scene.NewTransform(), Components: []ComponentState{{Type: "Script", Script: "Mover", Fields: fields}}},
		Select{Entity: "a"},
		Select{},
		Change{Edit: scene.Edit{Entity: "a", Component: scene.TransformIndex, Field: "Rotation", Value: number}},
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
	assert.ErrorContains(t, receive(Hello{Version: Version + 1}), "version 2")
	assert.ErrorContains(t, receive(Play{}), "not Hello")
}

func TestReceiveFailsWhenTheOtherSideCloses(t *testing.T) {
	a, b := pipe(t)
	require.NoError(t, a.Close())
	_, err := b.Receive()
	assert.Error(t, err)
}

//go:build dev

package editorlink

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// fakeGame has a scene, and one field in every running script.
type fakeGame struct{ scene *scene.Scene }

func (g fakeGame) Scene() *scene.Scene { return g.scene }

func (g fakeGame) Apply(edit scene.Edit) error { return g.scene.Apply(edit) }

func (g fakeGame) ScriptFields(*scene.Component) ([]api.Field, error) {
	return []api.Field{{Name: "Live", Value: api.Value{Kind: api.KindBool, Bool: true}}}, nil
}

// connect returns a game's link and the editor's end of the connection, with
// the first two messages already read.
func connect(t *testing.T) (*editor, *protocol.Conn, *scene.Entity) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()
	t.Setenv(protocol.AddressEnv, listener.Addr().String())

	s := scene.New()
	entity := s.Add("Square")
	entity.Components = []*scene.Component{
		{Type: "Sprite", Data: &scene.Sprite{Image: "a.png"}},
		{Type: "Script", Data: &scene.Script{Name: "Mover"}},
	}
	link, err := Connect(fakeGame{s})
	require.NoError(t, err)

	accepted, err := listener.Accept()
	require.NoError(t, err)
	conn := protocol.NewConn(accepted)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, conn.ReceiveHello())
	m, err := conn.Receive()
	require.NoError(t, err)
	require.IsType(t, protocol.Scene{}, m)
	assert.Equal(t, entity.ID(), m.(protocol.Scene).Document.Entities[0].ID)
	return link.(*editor), conn, entity
}

// updateUntil runs the link like a game loop does.
func updateUntil(t *testing.T, link Link, done func() bool) {
	t.Helper()
	require.Eventually(t, func() bool { return link.Update() == nil && done() }, 2*time.Second, time.Millisecond)
}

func TestWithoutAnEditorTheGamePlays(t *testing.T) {
	t.Setenv(protocol.AddressEnv, "")
	link, err := Connect(fakeGame{scene.New()})
	require.NoError(t, err)
	assert.NoError(t, link.Update())
	assert.True(t, link.Playing())
}

func TestPlayAndPause(t *testing.T) {
	link, conn, _ := connect(t)
	assert.False(t, link.Playing(), "the game starts paused")
	require.NoError(t, conn.Send(protocol.Play{Playing: true}))
	updateUntil(t, link, link.Playing)
	require.NoError(t, conn.Send(protocol.Play{}))
	updateUntil(t, link, func() bool { return !link.Playing() })
}

func TestChange(t *testing.T) {
	link, conn, entity := connect(t)
	edit := scene.Edit{Entity: entity.ID(), Component: scene.TransformIndex, Field: "Rotation", Value: api.Value{Kind: api.KindInt, Int: 90}}
	bad := edit
	bad.Field = "Missing"
	require.NoError(t, conn.Send(protocol.Change{Edit: bad}))
	require.NoError(t, conn.Send(protocol.Change{Edit: edit}))
	updateUntil(t, link, func() bool { return entity.Transform.Rotation == 90 })
}

func TestStateOfTheSelectedEntity(t *testing.T) {
	link, conn, entity := connect(t)
	require.NoError(t, conn.Send(protocol.Select{Entity: entity.ID()}))
	states := make(chan protocol.Message, 100)
	go func() {
		for {
			m, err := conn.Receive()
			if err != nil {
				return
			}
			states <- m
		}
	}()
	updateUntil(t, link, func() bool { return len(states) == 1 })
	assert.Equal(t, protocol.EntityState{ID: entity.ID(), Transform: scene.NewTransform(), Components: []protocol.ComponentState{
		{Type: "Sprite", Fields: []api.Field{{Name: "Image", Value: api.Value{Kind: api.KindString, String: "a.png"}}}},
		{Type: "Script", Script: "Mover", Fields: []api.Field{{Name: "Live", Value: api.Value{Kind: api.KindBool, Bool: true}}}},
	}}, <-states)

	entity.Transform.Position.X = 5
	updateUntil(t, link, func() bool { return len(states) == 1 })
	assert.Equal(t, 5.0, (<-states).(protocol.EntityState).Transform.Position.X)
}

func TestUpdateFailsWhenTheEditorIsGone(t *testing.T) {
	link, conn, _ := connect(t)
	require.NoError(t, conn.Close())
	require.Eventually(t, func() bool { return link.Update() != nil }, 2*time.Second, time.Millisecond)
	assert.ErrorIs(t, link.Update(), ErrClosed)
}

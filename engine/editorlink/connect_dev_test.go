//go:build dev

package editorlink

import (
	"errors"
	"image"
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
type fakeGame struct {
	scene   *scene.Scene
	loaded  []scene.State
	loadErr error
	problem string
	names   []string
}

func (g *fakeGame) ScenePath() string { return "scenes/main.toml" }

func (g *fakeGame) Scene() *scene.Scene { return g.scene }

func (g *fakeGame) Load(state scene.State) error {
	g.loaded = append(g.loaded, state)
	return g.loadErr
}

func (g *fakeGame) Save() (scene.State, error) {
	doc, err := g.scene.Document()
	return scene.State{Document: doc}, err
}

func (g *fakeGame) Apply(edit scene.Edit) error {
	_, err := g.scene.Apply(edit)
	return err
}

func (g *fakeGame) ScriptProblem() string { return g.problem }

func (g *fakeGame) ScriptNames() []string { return g.names }

func (g *fakeGame) WindowPosition() image.Point { return image.Pt(3, 4) }

func (g *fakeGame) ScriptFields(*scene.Component) ([]api.Field, error) {
	return []api.Field{{Name: "Live", Value: api.Value{Kind: api.KindBool, Bool: true}}}, nil
}

// launch connects a game to an editor that answers with begin. It returns the
// editor's end of the connection, and the result of Connect once there is one.
func launch(t *testing.T, game *fakeGame, begin protocol.Begin) (*protocol.Conn, Link, error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()
	t.Setenv(protocol.AddressEnv, listener.Addr().String())

	var link Link
	var linkErr error
	connected := make(chan struct{})
	go func() {
		link, linkErr = Connect(game)
		close(connected)
	}()
	accepted, err := listener.Accept()
	require.NoError(t, err)
	conn := protocol.NewConn(accepted)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, conn.ReceiveHello())
	m, err := conn.Receive()
	require.NoError(t, err)
	assert.Equal(t, protocol.Scene{Path: "scenes/main.toml"}, m)
	require.NoError(t, conn.Send(begin))
	m, err = conn.Receive()
	require.NoError(t, err)
	<-connected
	assert.Equal(t, protocol.Ready{Problem: textOf(game.loadErr)}, m)
	return conn, link, linkErr
}

// connect returns a game that has begun, its link, the editor's end of the
// connection and what arrives there.
func connect(t *testing.T) (*fakeGame, Link, *protocol.Conn, <-chan protocol.Message, *scene.Entity) {
	t.Helper()
	game := &fakeGame{scene: scene.New()}
	entity := game.scene.Add("Square")
	entity.Components = []*scene.Component{
		{Type: "Sprite", Data: &scene.Sprite{Image: "a.png"}},
		{Type: "Script", Data: &scene.Script{Name: "Mover"}},
	}
	conn, link, err := launch(t, game, protocol.Begin{})
	require.NoError(t, err)
	game.loaded = nil
	received := make(chan protocol.Message, 100)
	go func() {
		for {
			m, err := conn.Receive()
			if err != nil {
				return
			}
			received <- m
		}
	}()
	return game, link, conn, received, entity
}

// updateUntil runs the link like a game loop does.
func updateUntil(t *testing.T, link Link, done func() bool) {
	t.Helper()
	require.Eventually(t, func() bool { return link.Update() == nil && done() }, 2*time.Second, time.Millisecond)
}

func TestWithoutAnEditorTheGamePlays(t *testing.T) {
	t.Setenv(protocol.AddressEnv, "")
	link, err := Connect(&fakeGame{scene: scene.New()})
	require.NoError(t, err)
	assert.NoError(t, link.Update())
	assert.True(t, link.Playing())
}

func TestBegin(t *testing.T) {
	state := scene.State{Document: scene.Document{Format: 1}}
	begin := protocol.Begin{State: state, Window: &image.Point{X: 1, Y: 2}, Playing: true}

	game := &fakeGame{scene: scene.New()}
	_, link, err := launch(t, game, begin)
	require.NoError(t, err)
	assert.Equal(t, []scene.State{state}, game.loaded)
	assert.Equal(t, begin.Window, link.Window())
	assert.True(t, link.Playing())

	_, _, err = launch(t, &fakeGame{scene: scene.New(), loadErr: errors.New("no")}, begin)
	assert.Error(t, err, "a game without a scene must not open its window")
}

func TestPlayAndPause(t *testing.T) {
	_, link, conn, received, _ := connect(t)
	assert.False(t, link.Playing(), "the game starts paused")
	require.NoError(t, conn.Send(protocol.Play{Playing: true}))
	updateUntil(t, link, link.Playing)
	require.NoError(t, conn.Send(protocol.Play{}))
	updateUntil(t, link, func() bool { return !link.Playing() })

	require.NoError(t, conn.Send(protocol.Play{Playing: true}))
	updateUntil(t, link, link.Playing)
	require.NoError(t, link.Pause())
	assert.False(t, link.Playing())
	assert.Equal(t, protocol.Paused{}, <-received)
}

func TestChange(t *testing.T) {
	_, link, conn, received, entity := connect(t)
	edit := scene.SetField{Entity: entity.ID(), Component: scene.TransformIndex, Field: "Rotation", Value: api.Value{Kind: api.KindInt, Int: 90}}
	bad := edit
	bad.Field = "Missing"
	require.NoError(t, conn.Send(protocol.Change{ID: 7, Edit: bad}))
	require.NoError(t, conn.Send(protocol.Change{ID: 8, Edit: edit}))
	updateUntil(t, link, func() bool { return entity.Transform.Rotation == 90 })
	refused := (<-received).(protocol.Refused)
	assert.Equal(t, 7, refused.ID)
	assert.Contains(t, refused.Reason, "Missing")
}

func TestLoadAndSave(t *testing.T) {
	game, link, conn, received, entity := connect(t)
	state := scene.State{Document: scene.Document{Format: 1}}
	game.loadErr = errors.New("no")
	require.NoError(t, conn.Send(protocol.Load{State: state}))
	require.NoError(t, conn.Send(protocol.Save{}))
	updateUntil(t, link, func() bool { return len(received) == 2 })
	assert.Equal(t, []scene.State{state}, game.loaded)
	assert.Equal(t, protocol.Ready{Problem: "no"}, <-received)
	saved := (<-received).(protocol.Saved)
	assert.Equal(t, entity.ID(), saved.State.Document.Entities[0].ID)
	assert.Equal(t, image.Pt(3, 4), saved.Window)
}

func TestScriptsAreSentWhenTheyChange(t *testing.T) {
	game, link, _, received, _ := connect(t)
	for _, want := range []protocol.Scripts{{Names: []string{"Mover"}}, {Problem: "oops", Names: []string{"Mover"}}, {}} {
		game.problem, game.names = want.Problem, want.Names
		require.NoError(t, link.Update())
		require.NoError(t, link.Update())
		assert.Equal(t, want, <-received)
	}
	assert.Empty(t, received)
}

func TestStateOfTheSelectedEntity(t *testing.T) {
	_, link, conn, received, entity := connect(t)
	require.NoError(t, conn.Send(protocol.Select{Entity: entity.ID()}))
	updateUntil(t, link, func() bool { return len(received) == 1 })
	assert.Equal(t, protocol.EntityState{ID: entity.ID(), Transform: scene.NewTransform(), Components: []protocol.ComponentState{
		{Type: "Sprite", Fields: []api.Field{{Name: "Image", Value: api.Value{Kind: api.KindString, String: "a.png"}}}},
		{Type: "Script", Script: "Mover", Fields: []api.Field{{Name: "Live", Value: api.Value{Kind: api.KindBool, Bool: true}}}},
	}}, <-received)

	entity.Transform.Position.X = 5
	updateUntil(t, link, func() bool { return len(received) == 1 })
	assert.Equal(t, 5.0, (<-received).(protocol.EntityState).Transform.Position.X)
}

func TestUpdateFailsWhenTheEditorIsGone(t *testing.T) {
	_, link, conn, _, _ := connect(t)
	require.NoError(t, conn.Close())
	require.Eventually(t, func() bool { return link.Update() != nil }, 2*time.Second, time.Millisecond)
	assert.ErrorIs(t, link.Update(), ErrClosed)
}

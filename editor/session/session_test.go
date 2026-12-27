package session

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// fakeGame is a launcher whose game is a function in this process.
type fakeGame struct {
	buildErr error
	play     func(ctx context.Context, address string) error
}

func (g fakeGame) build(context.Context) error { return g.buildErr }

func (g fakeGame) start(ctx context.Context, address string) (<-chan error, error) {
	exited := make(chan error, 1)
	go func() { exited <- g.play(ctx, address) }()
	return exited, nil
}

func (g fakeGame) clean() {}

// viewer keeps the newest view of a session.
type viewer struct {
	mu   sync.Mutex
	last View
}

func (v *viewer) show(view View) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.last = view
}

func (v *viewer) view() View {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.last
}

func (v *viewer) waitFor(t *testing.T, what string, done func(View) bool) View {
	t.Helper()
	return v.waitAtMost(t, 5*time.Second, what, done)
}

func (v *viewer) waitAtMost(t *testing.T, limit time.Duration, what string, done func(View) bool) View {
	t.Helper()
	require.Eventually(t, func() bool { return done(v.view()) }, limit, time.Millisecond, what)
	return v.view()
}

func inPhase(p Phase) func(View) bool { return func(v View) bool { return v.Phase == p } }

func float(f float64) api.Value { return api.Value{Kind: api.KindFloat, Float: f} }

// connected starts a session with a game that has sent its scene. It returns
// the game's end of the connection and what arrives there.
func connected(t *testing.T) (*Session, *viewer, *protocol.Conn, <-chan protocol.Message, string) {
	t.Helper()
	s := scene.New()
	square := s.Add("Square")
	square.Components = []*scene.Component{{Type: "Script", Data: &scene.Script{Name: "Mover"}}}
	require.NoError(t, s.Add("Child").SetParent(square))
	doc, err := s.Document()
	require.NoError(t, err)

	conns := make(chan *protocol.Conn, 1)
	received := make(chan protocol.Message, 100)
	play := func(_ context.Context, address string) error {
		tcp, err := net.Dial("tcp", address)
		if err != nil {
			return err
		}
		conn := protocol.NewConn(tcp)
		if err := errors.Join(conn.Send(protocol.Hello{Version: protocol.Version}), conn.Send(protocol.Scene{Document: doc})); err != nil {
			return err
		}
		conns <- conn
		for {
			m, err := conn.Receive()
			if err != nil {
				return nil
			}
			received <- m
		}
	}
	v := &viewer{}
	session := start(fakeGame{play: play}, v.show)
	t.Cleanup(session.Close)
	v.waitFor(t, "running", inPhase(Running))
	assert.Equal(t, protocol.Select{}, <-received)
	return session, v, <-conns, received, square.ID()
}

func TestShowsTheScene(t *testing.T) {
	_, v, _, _, id := connected(t)
	view := v.view()
	require.Len(t, view.Entities, 2)
	assert.Equal(t, Entity{ID: id, Name: "Square"}, view.Entities[0])
	assert.Equal(t, id, view.Entities[1].Parent)
	assert.False(t, view.Playing, "games start paused")
	assert.Nil(t, view.Selected)
}

func TestSelectShowsLiveValues(t *testing.T) {
	session, v, conn, received, id := connected(t)
	session.Select(id)
	assert.Equal(t, protocol.Select{Entity: id}, <-received)
	require.NotNil(t, v.view().Selected, "the scene's values show until the game answers")

	live := protocol.EntityState{ID: id, Transform: scene.NewTransform()}
	live.Transform.Position.X = 5
	require.NoError(t, conn.Send(protocol.EntityState{ID: "another"}))
	require.NoError(t, conn.Send(live))
	v.waitFor(t, "live state", func(v View) bool { return v.Selected.Transform.Position.X == 5 })
	assert.Equal(t, live, *v.view().Selected)
}

func TestEditChangesTheSceneAndTheGame(t *testing.T) {
	session, v, conn, received, id := connected(t)
	session.Select(id)
	<-received
	live := protocol.EntityState{ID: id, Transform: scene.NewTransform(), Components: []protocol.ComponentState{
		{Type: "Script", Script: "Mover", Fields: []api.Field{{Name: "Radius", Value: float(1)}, {Name: "Speed", Value: float(1)}}},
	}}
	live.Transform.Position.X = 5
	require.NoError(t, conn.Send(live))
	v.waitFor(t, "live state", func(v View) bool { return v.Selected.Transform.Position.X == 5 })

	edit := scene.Edit{Entity: id, Component: 0, Field: "Speed", Value: float(3)}
	require.NoError(t, session.Edit(edit))
	assert.Equal(t, protocol.Change{Edit: edit}, <-received)
	selected := v.view().Selected
	assert.Equal(t, []api.Field{{Name: "Radius", Value: float(1)}, {Name: "Speed", Value: float(3)}}, selected.Components[0].Fields)
	assert.Equal(t, 5.0, selected.Transform.Position.X, "the other live values stay")

	assert.Error(t, session.Edit(scene.Edit{Entity: id, Component: 9}))
	assert.Empty(t, received, "a bad edit must not reach the game")

	// Without the game, the editor's copy shows only what was edited.
	require.NoError(t, conn.Close())
	view := v.waitFor(t, "stopped", inPhase(Stopped))
	assert.Empty(t, view.Problem, "closing the game is not a problem")
	assert.Equal(t, []api.Field{{Name: "Speed", Value: float(3)}}, view.Selected.Components[0].Fields)
	assert.Zero(t, view.Selected.Transform.Position.X, "movement by scripts must not end up in the scene")
}

func TestPlayAndPause(t *testing.T) {
	session, v, _, received, _ := connected(t)
	for _, playing := range []bool{true, false} {
		session.SetPlaying(playing)
		assert.Equal(t, protocol.Play{Playing: playing}, <-received)
		assert.Equal(t, playing, v.view().Playing)
	}
}

func TestProblemsAreShown(t *testing.T) {
	hello := func(version int) func(context.Context, string) error {
		return func(ctx context.Context, address string) error {
			tcp, err := net.Dial("tcp", address)
			if err != nil {
				return err
			}
			if err := protocol.NewConn(tcp).Send(protocol.Hello{Version: version}); err != nil {
				return err
			}
			if version == protocol.Version {
				tcp.Close()
				return errors.New("exit status 2")
			}
			<-ctx.Done()
			return ctx.Err()
		}
	}
	for problem, game := range map[string]fakeGame{
		"mover.go:3":         {buildErr: errors.New("mover.go:3: syntax error")},
		"build both":         {play: hello(protocol.Version + 1)},
		"crashed":            {play: hello(protocol.Version)},
		"without connecting": {play: func(context.Context, string) error { return nil }},
		"exit status 1":      {play: func(context.Context, string) error { return errors.New("exit status 1") }},
	} {
		v := &viewer{}
		session := start(game, v.show)
		assert.Contains(t, v.waitFor(t, problem, inPhase(Stopped)).Problem, problem)
		session.Close()
	}
}

func TestCloseStopsAGameThatNeverConnects(t *testing.T) {
	v := &viewer{}
	started := make(chan struct{})
	session := start(fakeGame{play: func(ctx context.Context, _ string) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}}, v.show)
	<-started
	session.Close()
	assert.Equal(t, Stopped, v.view().Phase)
	assert.Empty(t, v.view().Problem)
}

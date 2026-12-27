// Package session is the editor without its window: it runs a game, holds the
// scene being edited and keeps the two the same.
package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// exitTime is how long a game that has closed its connection gets to exit.
const exitTime = 3 * time.Second

// Phase is what the game is doing.
type Phase string

// The phases of a session, in order.
const (
	Building Phase = "Building"
	Starting Phase = "Starting"
	Running  Phase = "Running"
	Stopped  Phase = "Stopped"
)

// View is everything there is to show about a session.
type View struct {
	Phase    Phase
	Problem  string // why the game stopped, if something went wrong
	Playing  bool
	Entities []Entity
	Selected *protocol.EntityState // nil if nothing is selected
}

// Entity is a line in the entity tree.
type Entity struct{ ID, Parent, Name string }

// Session runs one game once. Its methods can be used from any goroutine.
type Session struct {
	cancel  context.CancelFunc
	done    chan struct{}
	changed func(View)

	notifying sync.Mutex // held while calling changed, so views arrive in order

	mu       sync.Mutex // guards the fields below
	phase    Phase
	problem  string
	playing  bool
	scene    *scene.Scene          // the editor's copy; nil until the game sends it
	conn     *protocol.Conn        // nil unless the game is running
	selected string                // an entity ID
	live     *protocol.EntityState // the newest from the game
}

// Start builds and launches the game in dir. It calls changed, one call at a
// time, whenever there is something new to show. changed must not call the
// session.
func Start(dir string, changed func(View)) *Session {
	return start(&project{dir: dir}, changed)
}

func start(game launcher, changed func(View)) *Session {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Session{cancel: cancel, done: make(chan struct{}), changed: changed, phase: Building, scene: scene.New()}
	go func() {
		defer close(s.done)
		defer game.clean()
		defer cancel()
		err := s.run(ctx, game)
		if ctx.Err() != nil {
			err = nil // we stopped it ourselves
		}
		s.update(func() {
			s.phase, s.playing, s.conn, s.live = Stopped, false, nil, nil
			if err != nil {
				s.problem = err.Error()
			}
		})
	}()
	return s
}

// Close stops the game and waits until it is gone.
func (s *Session) Close() {
	s.cancel()
	<-s.done
}

// Select chooses the entity to show. An empty ID selects nothing.
func (s *Session) Select(id string) {
	s.update(func() {
		s.selected, s.live = id, nil
		s.send(protocol.Select{Entity: id})
	})
}

// SetPlaying starts or pauses the game's scripts.
func (s *Session) SetPlaying(playing bool) {
	s.update(func() {
		if s.conn != nil {
			s.playing = playing
			s.send(protocol.Play{Playing: playing})
		}
	})
}

// Edit changes the editor's scene, and the running game if there is one.
func (s *Session) Edit(edit scene.Edit) error {
	var err error
	s.update(func() {
		if err = s.scene.Apply(edit); err != nil {
			return
		}
		s.live = withEdit(s.live, edit)
		s.send(protocol.Change{Edit: edit})
	})
	return err
}

// run returns when the game has ended.
func (s *Session) run(ctx context.Context, game launcher) error {
	s.update(func() {})
	if err := game.build(ctx); err != nil {
		return err
	}
	s.update(func() { s.phase = Starting })
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen for the game: %w", err)
	}
	defer listener.Close()
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	exited, err := game.start(ctx, listener.Addr().String())
	if err != nil {
		return err
	}
	ended := make(chan struct{})
	var result error
	go func() {
		result = <-exited
		listener.Close() // stops waiting for a game that never connects
		close(ended)
	}()

	talkErr := s.talk(ctx, listener)
	if talkErr != nil {
		stop()
	}
	select {
	case <-ended:
	case <-time.After(exitTime):
		stop()
		<-ended
	}
	switch {
	case talkErr != nil && !errors.Is(talkErr, net.ErrClosed):
		return talkErr
	case result != nil:
		return fmt.Errorf("the game crashed (%w); its output is in the terminal", result)
	case talkErr != nil:
		return errors.New("the game ended without connecting to the editor")
	}
	return nil
}

// talk handles the game's messages until the connection is lost, which is how
// every game ends, so that is not an error.
func (s *Session) talk(ctx context.Context, listener net.Listener) error {
	accepted, err := listener.Accept()
	if err != nil {
		return fmt.Errorf("wait for the game to connect: %w", err)
	}
	listener.Close() // one game, one connection
	conn := protocol.NewConn(accepted)
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { conn.Close() })()

	if err := conn.ReceiveHello(); err != nil {
		return err
	}
	for {
		m, err := conn.Receive()
		if err != nil {
			return nil
		}
		if err := s.handle(conn, m); err != nil {
			return err
		}
	}
}

func (s *Session) handle(conn *protocol.Conn, m protocol.Message) error {
	switch m := m.(type) {
	case protocol.Scene:
		loaded, _, err := scene.FromDocument(m.Document) // the game has logged the warnings
		if err != nil {
			return fmt.Errorf("the game's scene: %w", err)
		}
		s.update(func() {
			s.scene, s.conn, s.phase = loaded, conn, Running
			s.send(protocol.Select{Entity: s.selected})
		})
	case protocol.EntityState:
		s.update(func() {
			if m.ID == s.selected {
				s.live = &m
			}
		})
	default:
		slog.Warn("message from the game not understood", "type", fmt.Sprintf("%T", m))
	}
	return nil
}

// send sends a message if the game is running. Call it with mu held.
func (s *Session) send(m protocol.Message) {
	if s.conn == nil {
		return
	}
	if err := s.conn.Send(m); err != nil {
		slog.Warn("message to the game not sent", "error", err) // talk notices that it is gone
	}
}

// update makes a change and shows the result.
func (s *Session) update(change func()) {
	s.notifying.Lock()
	defer s.notifying.Unlock()
	s.mu.Lock()
	change()
	view := s.view()
	s.mu.Unlock()
	s.changed(view)
}

func (s *Session) view() View {
	v := View{Phase: s.phase, Problem: s.problem, Playing: s.playing, Selected: s.live}
	for _, e := range s.scene.Entities() {
		line := Entity{ID: e.ID(), Name: e.Name}
		if e.Parent() != nil {
			line.Parent = e.Parent().ID()
		}
		v.Entities = append(v.Entities, line)
	}
	if e := s.scene.Entity(s.selected); e != nil && v.Selected == nil {
		state := protocol.StateOf(e, nil)
		v.Selected = &state
	}
	return v
}

// withEdit returns the state as it will be when the game has made the edit, so
// the old value does not come back until then. Views share states, so it makes
// a new one.
func withEdit(state *protocol.EntityState, edit scene.Edit) *protocol.EntityState {
	if state == nil || state.ID != edit.Entity {
		return state
	}
	edited := *state
	if edit.Component == scene.TransformIndex {
		if err := value.SetField(&edited.Transform, edit.Field, edit.Value); err != nil {
			return state
		}
		return &edited
	}
	if edit.Component >= len(state.Components) {
		return state
	}
	edited.Components = slices.Clone(state.Components)
	c := &edited.Components[edit.Component]
	c.Fields = slices.Clone(c.Fields)
	for i := range c.Fields {
		if c.Fields[i].Name == edit.Field {
			c.Fields[i].Value = edit.Value
		}
	}
	return &edited
}

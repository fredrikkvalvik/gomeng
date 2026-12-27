//go:build dev

package editorlink

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// stateInterval is how often the editor hears about the selected entity.
const stateInterval = 100 * time.Millisecond

// Connect connects to the editor that launched the game. Without an editor, it
// returns a link that always plays.
func Connect(game Game) (Link, error) {
	address := os.Getenv(protocol.AddressEnv)
	if address == "" {
		return noEditor{}, nil
	}
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("connect to the editor: %w", err)
	}
	return newEditor(protocol.NewConn(conn), game)
}

// editor is the link to a running editor.
type editor struct {
	game     Game
	received chan protocol.Message     // closed when the connection is lost
	states   chan protocol.EntityState // holds at most the newest one
	selected string
	playing  bool
	lastSent time.Time
}

func newEditor(conn *protocol.Conn, game Game) (*editor, error) {
	doc, err := game.Scene().Document()
	if err != nil {
		return nil, err
	}
	for _, m := range []protocol.Message{protocol.Hello{Version: protocol.Version}, protocol.Scene{Document: doc}} {
		if err := conn.Send(m); err != nil {
			return nil, err
		}
	}
	e := &editor{game: game, received: make(chan protocol.Message, 64), states: make(chan protocol.EntityState, 1)}
	go e.receive(conn)
	go e.send(conn)
	return e, nil
}

func (e *editor) receive(conn *protocol.Conn) {
	defer close(e.received)
	for {
		m, err := conn.Receive()
		if err != nil {
			return
		}
		e.received <- m
	}
}

// send runs beside the game loop, so that a slow editor cannot hold it up.
func (e *editor) send(conn *protocol.Conn) {
	for state := range e.states {
		if err := conn.Send(state); err != nil {
			return // receive notices that the connection is lost
		}
	}
}

func (e *editor) Playing() bool { return e.playing }

func (e *editor) Update() error {
	for {
		select {
		case m, ok := <-e.received:
			if !ok {
				return ErrClosed
			}
			e.handle(m)
			continue
		default:
		}
		break
	}
	if time.Since(e.lastSent) >= stateInterval {
		e.sendState()
	}
	return nil
}

func (e *editor) handle(m protocol.Message) {
	switch m := m.(type) {
	case protocol.Select:
		e.selected = m.Entity
		e.lastSent = time.Time{} // answer at once
	case protocol.Change:
		if err := e.game.Apply(m.Edit); err != nil {
			slog.Warn("edit not made", "error", err)
		}
	case protocol.Play:
		e.playing = m.Playing
	default:
		slog.Warn("message from the editor not understood", "type", fmt.Sprintf("%T", m))
	}
}

// sendState queues the state of the selected entity. If the last one has not
// been sent yet, it is left out: the next one is only a moment away.
func (e *editor) sendState() {
	entity := e.game.Scene().Entity(e.selected)
	if entity == nil {
		return
	}
	select {
	case e.states <- e.stateOf(entity):
		e.lastSent = time.Now()
	default:
	}
}

func (e *editor) stateOf(entity *scene.Entity) protocol.EntityState {
	state := protocol.EntityState{ID: entity.ID(), Transform: entity.Transform}
	for _, c := range entity.Components {
		cs := protocol.ComponentState{Type: c.Type}
		var err error
		if script, ok := c.Data.(*scene.Script); ok {
			cs.Script = script.Name
			if cs.Fields, err = e.game.ScriptFields(c); err != nil {
				cs.Fields = script.Fields.Fields // what the scene says is the best we have
			}
		} else if cs.Fields, err = c.Fields(); err != nil {
			slog.Warn("component not shown in the editor", "entity", entity.String(), "error", err)
		}
		state.Components = append(state.Components, cs)
	}
	return state
}

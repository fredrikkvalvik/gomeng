//go:build dev

package editorlink

import (
	"errors"
	"fmt"
	"image"
	"log/slog"
	"net"
	"os"
	"slices"
	"time"

	"github.com/fredrikkvalvik/gomeng/protocol"
)

// stateInterval is how often the editor hears about the selected entity.
const stateInterval = 100 * time.Millisecond

// pictureBuffers is how many pictures can be on their way. With two, the game
// can make one while the last is being sent.
const pictureBuffers = 2

// Connect connects to the editor that launched the game, and waits until the
// editor lets it begin. Without an editor, it returns a link that always plays.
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
	window   *image.Point
	received chan protocol.Message // closed when the connection is lost
	outgoing chan protocol.Message
	selected string
	playing  bool
	lastSent time.Time        // when the last EntityState was
	scripts  protocol.Scripts // the last one sent
	space    image.Point      // for pictures; empty if the editor wants none
	stale    bool             // the last picture may not be right any more
	pictures chan protocol.Picture
	buffers  chan []byte // for their pixels, when not in use
}

func newEditor(conn *protocol.Conn, game Game) (*editor, error) {
	e := &editor{
		game: game, received: make(chan protocol.Message, 64), outgoing: make(chan protocol.Message, 64),
		pictures: make(chan protocol.Picture, pictureBuffers), buffers: make(chan []byte, pictureBuffers),
	}
	for range pictureBuffers {
		e.buffers <- nil
	}
	if err := e.begin(conn); err != nil {
		return nil, err
	}
	go e.receive(conn)
	go e.send(conn)
	return e, nil
}

// begin does what the protocol asks for before the game runs.
func (e *editor) begin(conn *protocol.Conn) error {
	for _, m := range []protocol.Message{protocol.Hello{Version: protocol.Version}, protocol.Scene{Path: e.game.ScenePath()}} {
		if err := conn.Send(m); err != nil {
			return err
		}
	}
	logToEditor(conn)
	m, err := conn.Receive()
	if err != nil {
		return err
	}
	begin, ok := m.(protocol.Begin)
	if !ok {
		return fmt.Errorf("the editor's first message is %T, not Begin", m)
	}
	e.window, e.playing = begin.Window, begin.Playing
	err = e.game.Load(begin.State)
	return errors.Join(err, conn.Send(protocol.Ready{Problem: textOf(err)}))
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
	for {
		var err error
		select {
		case m := <-e.outgoing:
			err = conn.Send(m)
		case p := <-e.pictures:
			err = conn.Send(p)
			e.buffers <- p.Pixels
		}
		if err != nil {
			conn.Close() // receive notices that the connection is lost
			return
		}
	}
}

func (e *editor) Connected() bool { return true }

func (e *editor) Playing() bool { return e.playing }

func (e *editor) Pause() error {
	e.playing, e.stale = false, true
	return e.queue(protocol.Paused{})
}

func (e *editor) Window() *image.Point { return e.window }

func (e *editor) Windowless() bool { return os.Getenv(protocol.WindowlessEnv) != "" }

func (e *editor) Update() error {
	for {
		select {
		case m, ok := <-e.received:
			if !ok {
				return ErrClosed
			}
			if err := e.handle(m); err != nil {
				return err
			}
			continue
		default:
		}
		break
	}
	scripts := protocol.Scripts{Problem: e.game.ScriptProblem(), Names: e.game.ScriptNames()}
	if scripts.Problem != e.scripts.Problem || !slices.Equal(scripts.Names, e.scripts.Names) {
		if err := e.queue(scripts); err != nil {
			return err
		}
		e.scripts = scripts
	}
	if time.Since(e.lastSent) >= stateInterval {
		e.sendState()
	}
	return nil
}

func (e *editor) handle(m protocol.Message) error {
	e.stale = true // nearly every message changes what there is to see
	switch m := m.(type) {
	case protocol.Select:
		e.selected = m.Entity
		e.lastSent = time.Time{} // answer at once
	case protocol.Change:
		if err := e.game.Apply(m.Edit); err != nil {
			return e.queue(protocol.Refused{ID: m.ID, Reason: err.Error()})
		}
	case protocol.Show:
		e.space = m.Space
	case protocol.Pick:
		picked := protocol.Picked{ID: m.ID}
		if hit := e.game.At(m.At); hit != nil {
			picked.Hit = protocol.PlacementOf(hit, e.game.Areas(hit))
		}
		return e.queue(picked)
	case protocol.Play:
		e.playing = m.Playing
	case protocol.Load:
		e.lastSent = time.Time{}
		return e.queue(protocol.Ready{Problem: textOf(e.game.Load(m.State))})
	case protocol.Save:
		state, err := e.game.Save()
		return e.queue(protocol.Saved{Problem: textOf(err), State: state, Window: e.game.WindowPosition()})
	default:
		slog.Warn("message from the editor not understood", "type", fmt.Sprintf("%T", m))
	}
	return nil
}

func (e *editor) WantsPicture() (space image.Point, wanted bool) {
	return e.space, e.space.X > 0 && e.space.Y > 0 && (e.stale || e.playing) && len(e.buffers) > 0
}

func (e *editor) SendPicture(p Picture) {
	message := protocol.Picture{Size: p.Size, Scene: p.Scene}
	if selected := e.game.Scene().Entity(e.selected); selected != nil {
		message.Selected = protocol.PlacementOf(selected, e.game.Areas(selected))
	}
	pixels, n := <-e.buffers, 4*p.Size.X*p.Size.Y
	if cap(pixels) < n {
		pixels = make([]byte, n)
	}
	message.Pixels = pixels[:n]
	p.Read(message.Pixels)
	e.pictures <- message // there is room for as many as there are buffers
	e.stale = false
}

// queue sends a message that must arrive. An editor that has let this many
// pile up no longer works.
func (e *editor) queue(m protocol.Message) error {
	select {
	case e.outgoing <- m:
		return nil
	default:
		return ErrClosed
	}
}

// sendState sends the state of the selected entity. If older messages are
// still waiting, it is left out: the next one is only a moment away.
func (e *editor) sendState() {
	entity := e.game.Scene().Entity(e.selected)
	if entity == nil || len(e.outgoing) > 0 {
		return
	}
	e.outgoing <- protocol.StateOf(entity, e.game.ScriptFields)
	e.lastSent = time.Now()
}

func textOf(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

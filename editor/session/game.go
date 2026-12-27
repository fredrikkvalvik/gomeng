package session

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	// connectTime is how long a game gets to load before it must connect.
	connectTime = 30 * time.Second
	// exitTime is how long a game that has closed its connection gets to exit.
	exitTime = 3 * time.Second
)

// game is one running game process.
type game struct {
	conn      *protocol.Conn
	log       *Log
	scenePath string // the file of the scene it starts with
	stop      func() // ends the process; it does not wait
	saved     chan protocol.Saved
	ended     chan struct{} // closed when the process is gone
	err       error         // why it ended, if something went wrong; read it after ended
}

// launch starts the last build and returns when the game waits for Begin.
func launch(ctx context.Context, from launcher, log *Log) (*game, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen for the game: %w", err)
	}
	defer listener.Close() // one game, one connection
	ctx, stop := context.WithCancel(ctx)
	exited, err := from.start(ctx, listener.Addr().String())
	if err != nil {
		stop()
		return nil, err
	}
	g := &game{log: log, stop: stop, saved: make(chan protocol.Saved, 1), ended: make(chan struct{})}
	go func() {
		if err := <-exited; err != nil && ctx.Err() == nil {
			g.err = fmt.Errorf("the game crashed (%w); the log has the details", err)
		}
		listener.Close() // stops waiting for a game that never connects
		close(g.ended)
	}()
	if err := g.greet(ctx, listener.(*net.TCPListener)); err != nil {
		stop()
		<-g.ended
		if g.err != nil {
			return nil, g.err // the crash explains the rest
		}
		return nil, err
	}
	return g, nil
}

func (g *game) greet(ctx context.Context, listener *net.TCPListener) error {
	if err := listener.SetDeadline(time.Now().Add(connectTime)); err != nil {
		return fmt.Errorf("wait for the game to connect: %w", err)
	}
	accepted, err := listener.Accept()
	if errors.Is(err, net.ErrClosed) {
		return errors.New("the game ended without connecting to the editor")
	} else if err != nil {
		return fmt.Errorf("wait for the game to connect: %w", err)
	}
	g.conn = protocol.NewConn(accepted)
	context.AfterFunc(ctx, func() { g.conn.Close() })
	if err := g.conn.ReceiveHello(); err != nil {
		return err
	}
	m, err := g.receive()
	if err != nil {
		return err
	}
	starts, ok := m.(protocol.Scene)
	if !ok {
		return fmt.Errorf("the game sent %T, not where its scene is", m)
	}
	g.scenePath = starts.Path
	return nil
}

// begin lets the game open its window, and returns when it has its scene.
func (g *game) begin(m protocol.Begin) error {
	if err := g.conn.Send(m); err != nil {
		return err
	}
	answer, err := g.receive()
	if err != nil {
		return err
	}
	ready, ok := answer.(protocol.Ready)
	if !ok {
		return fmt.Errorf("the game sent %T, not Ready", answer)
	}
	if ready.Problem != "" {
		return fmt.Errorf("the game could not load the scene: %s", ready.Problem)
	}
	return nil
}

// receive waits for the next message that is not for the log.
func (g *game) receive() (protocol.Message, error) {
	for {
		m, err := g.conn.Receive()
		if err != nil {
			return nil, err
		}
		logged, ok := m.(protocol.Log)
		if !ok {
			return m, nil
		}
		g.log.take(logged)
	}
}

// talk passes on the game's messages until the connection is lost, which is
// how every game ends. Then it makes sure that the process ends too.
func (g *game) talk(handle func(protocol.Message)) {
	for {
		m, err := g.receive()
		if err != nil {
			break
		}
		if saved, ok := m.(protocol.Saved); ok {
			select {
			case g.saved <- saved:
			default: // nobody waited for the last one either
			}
			continue
		}
		handle(m)
	}
	select {
	case <-g.ended:
	case <-time.After(exitTime):
	}
	g.stop()
}

func (g *game) hasEnded() bool {
	select {
	case <-g.ended:
		return true
	default:
		return false
	}
}

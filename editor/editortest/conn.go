package editortest

import (
	"io"
	"net"
	"sync"
	"time"
)

// newConns returns both ends of a connection in memory. It has room for everything that is
// sent, as a network has: with net.Pipe, both ends could wait for each other.
func newConns() (net.Conn, net.Conn) {
	a, b := newStream(), newStream()
	return conn{a, b}, conn{b, a}
}

// conn is one end. What the deadlines and addresses are for does not exist here.
type conn struct{ in, out *stream }

func (c conn) Read(p []byte) (int, error)       { return c.in.read(p) }
func (c conn) Write(p []byte) (int, error)      { return c.out.write(p) }
func (c conn) Close() error                     { c.in.close(); c.out.close(); return nil }
func (c conn) LocalAddr() net.Addr              { return &net.IPAddr{} }
func (c conn) RemoteAddr() net.Addr             { return &net.IPAddr{} }
func (c conn) SetDeadline(time.Time) error      { return nil }
func (c conn) SetReadDeadline(time.Time) error  { return nil }
func (c conn) SetWriteDeadline(time.Time) error { return nil }

// stream is what goes in one direction.
type stream struct {
	mu      sync.Mutex
	changed *sync.Cond
	waiting []byte
	closed  bool
}

func newStream() *stream {
	s := &stream{}
	s.changed = sync.NewCond(&s.mu)
	return s
}

func (s *stream) read(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for len(s.waiting) == 0 && !s.closed {
		s.changed.Wait()
	}
	if len(s.waiting) == 0 {
		return 0, io.EOF
	}
	n := copy(p, s.waiting)
	s.waiting = s.waiting[n:]
	return n, nil
}

func (s *stream) write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0, net.ErrClosed
	}
	s.waiting = append(s.waiting, p...)
	s.changed.Broadcast()
	return len(p), nil
}

func (s *stream) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.changed.Broadcast()
}

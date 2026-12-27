// Package protocol is how the editor and a running game talk: messages sent
// with gob over a TCP connection on this machine.
//
// The editor listens and launches the game with its address in AddressEnv. The
// game connects and sends Hello, then its Scene. After that, either side sends
// its messages at any time.
package protocol

import (
	"encoding/gob"
	"fmt"
	"net"
	"sync"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Version changes whenever the messages do. Both sides must have the same one.
const Version = 1

// AddressEnv is the environment variable that tells a game where its editor
// listens. A game without it runs on its own.
const AddressEnv = "GOMENG_EDITOR"

// Message is one of the message types below.
type Message interface{ message() }

// Messages from the game to the editor.
type (
	// Hello is always the first message.
	Hello struct{ Version int }

	// Scene is the scene the game has loaded.
	Scene struct{ Document scene.Document }

	// EntityState is what the selected entity looks like right now. It is sent
	// several times a second.
	EntityState struct {
		ID         string
		Transform  scene.Transform
		Components []ComponentState // in the order of the entity's components
	}
)

// Messages from the editor to the game.
type (
	// Select asks for EntityState messages about an entity. An empty ID stops
	// them.
	Select struct{ Entity string }

	// Change makes an edit to the running game.
	Change struct{ Edit scene.Edit }

	// Play starts or pauses the scripts. A game starts paused.
	Play struct{ Playing bool }
)

// ComponentState is one component in an EntityState.
type ComponentState struct {
	Type   string
	Script string      // for a Script component, the script's name
	Fields []api.Field // for a Script component, the fields of the script itself
}

func (Hello) message()       {}
func (Scene) message()       {}
func (EntityState) message() {}
func (Select) message()      {}
func (Change) message()      {}
func (Play) message()        {}

func init() {
	// Fixed names, so that Hello can be read even if the packages move.
	gob.RegisterName("gomeng.Hello", Hello{})
	gob.RegisterName("gomeng.Scene", Scene{})
	gob.RegisterName("gomeng.EntityState", EntityState{})
	gob.RegisterName("gomeng.Select", Select{})
	gob.RegisterName("gomeng.Change", Change{})
	gob.RegisterName("gomeng.Play", Play{})
}

// Conn sends and receives messages. One goroutine may receive while others
// send.
type Conn struct {
	conn    net.Conn
	decoder *gob.Decoder

	sending sync.Mutex
	encoder *gob.Encoder
}

// NewConn wraps a network connection.
func NewConn(conn net.Conn) *Conn {
	return &Conn{conn: conn, decoder: gob.NewDecoder(conn), encoder: gob.NewEncoder(conn)}
}

// Send sends a message.
func (c *Conn) Send(m Message) error {
	c.sending.Lock()
	defer c.sending.Unlock()
	if err := c.encoder.Encode(&m); err != nil {
		return fmt.Errorf("send %T: %w", m, err)
	}
	return nil
}

// Receive waits for the next message.
func (c *Conn) Receive() (Message, error) {
	var m Message
	if err := c.decoder.Decode(&m); err != nil {
		return nil, fmt.Errorf("receive message: %w", err)
	}
	return m, nil
}

// ReceiveHello waits for the game's first message and checks its version.
func (c *Conn) ReceiveHello() error {
	m, err := c.Receive()
	if err != nil {
		return err
	}
	hello, ok := m.(Hello)
	if !ok {
		return fmt.Errorf("the first message is %T, not Hello", m)
	}
	if hello.Version != Version {
		return fmt.Errorf("the game speaks version %d of the editor protocol, and this editor version %d: build both from the same Gomeng version", hello.Version, Version)
	}
	return nil
}

// Close ends the connection. A Receive that is waiting returns an error.
func (c *Conn) Close() error { return c.conn.Close() }

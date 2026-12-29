//go:build dev

package editorlink

import (
	"errors"
	"fmt"
	"image"
	"log/slog"
	"math"
	"net"
	"os"
	"slices"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// stateInterval is how often the editor hears about the selected entity.
const stateInterval = 100 * time.Millisecond

// pictureBuffers is how many pictures can be on their way. With two, the game
// can make one while the last is being sent.
const pictureBuffers = 2

const (
	// movingPixels is the most a picture has while the scene keeps changing.
	// Larger ones take too long to read back from the graphics card.
	movingPixels = 2560 * 1440
	// stillTime is how long nothing must change before the scene counts as
	// still.
	stillTime = 100 * time.Millisecond
)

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
	compared time.Time        // when others was last compared
	scripts  protocol.Scripts // the last one sent
	others   protocol.Others  // the last one sent
	types    *api.Types       // the last one sent
	show     protocol.Show    // the pictures that the editor wants
	stale    bool             // the last picture may not be right any more
	coarse   bool             // the last picture was smaller than the space
	pictured time.Time        // when the last picture was sent
	entry    *Entry           // to show by itself, or nil
	pictures chan pictured
	buffers  chan []byte // for their pixels, when not in use
}

// pictured is a message with a picture, and the buffer that has its pixels.
type pictured struct {
	message protocol.Message
	pixels  []byte
}

func newEditor(conn *protocol.Conn, game Game) (*editor, error) {
	e := &editor{
		game: game, received: make(chan protocol.Message, 64), outgoing: make(chan protocol.Message, 64),
		pictures: make(chan pictured, pictureBuffers), buffers: make(chan []byte, pictureBuffers),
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
	for _, m := range []protocol.Message{protocol.Hello{Version: protocol.Version}, protocol.Scenes{Start: e.game.ScenePath(), Global: e.game.GlobalPath()}} {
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
	if err = e.game.SetData(begin.Data); err == nil {
		err = e.game.Load(begin.State)
	}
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
			err = conn.Send(p.message)
			e.buffers <- p.pixels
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
	if types := e.game.Types(); types != e.types {
		if err := e.queue(protocol.Types{Types: *types}); err != nil {
			return err
		}
		e.types = types
	}
	if e.playing {
		e.stale = true
	}
	if time.Since(e.lastSent) >= stateInterval {
		e.sendState()
	}
	return e.sendOthers()
}

// sendOthers tells the editor when entities that it does not have come or go.
func (e *editor) sendOthers() error {
	if time.Since(e.compared) < stateInterval {
		return nil
	}
	e.compared = time.Now()
	file, running := e.game.Running()
	others := protocol.Others{Scene: file}
	for _, other := range running {
		name := protocol.EntityName{ID: other.Entity.ID(), Name: other.Entity.Name, Scene: other.Scene, Made: other.Made, Hidden: other.Entity.IsHidden()}
		if parent := other.Entity.Parent(); parent != nil {
			name.Parent = parent.ID()
		}
		others.Entities = append(others.Entities, name)
	}
	if others.Scene == e.others.Scene && slices.Equal(others.Entities, e.others.Entities) {
		return nil
	}
	e.others = others
	return e.queue(others)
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
	case protocol.LoadData:
		e.restartEntry()
		if err := e.game.SetData(m.Tables); err != nil {
			slog.Error("data from the editor not used", "error", err)
		}
	case protocol.ChangeData:
		e.restartEntry()
		if err := e.game.EditData(m.Edit); err != nil {
			// The editor has made the same edit already, so this is a mistake in one of them.
			slog.Error("edit to data not made", "error", err)
		}
	case protocol.Show:
		e.show = m
	case protocol.ShowEntry:
		e.showEntry(m)
	case protocol.Pick:
		picked := protocol.Picked{ID: m.ID}
		if hit := e.game.At(m.At, e.show.Eye); hit != nil {
			picked.Hit = e.placementOf(hit)
		}
		return e.queue(picked)
	case protocol.Measure:
		return e.queue(protocol.Measured{ID: m.ID, Extent: e.game.Extent()})
	case protocol.Play:
		e.playing = m.Playing
	case protocol.Load:
		e.lastSent, e.compared = time.Time{}, time.Time{}
		return e.queue(protocol.Ready{Problem: textOf(e.game.Load(m.State))})
	case protocol.Save:
		state, err := e.game.Save()
		return e.queue(protocol.Saved{Problem: textOf(err), State: state, Window: e.game.WindowPosition()})
	default:
		slog.Warn("message from the editor not understood", "type", fmt.Sprintf("%T", m))
	}
	return nil
}

func (e *editor) Redraw() { e.stale = true }

// WantsPicture asks for smaller pictures while the scene keeps changing, if the
// space is large. When it is still, one of the full size follows.
func (e *editor) WantsPicture() (Wanted, bool) {
	if e.show.Space.X <= 0 || e.show.Space.Y <= 0 || len(e.buffers) == 0 {
		return Wanted{}, false
	}
	wanted := Wanted{Size: e.show.Space, Look: e.show.Look, Eye: e.show.Eye}
	if e.still() {
		return wanted, e.stale || e.coarse
	}
	wanted.Size = smaller(e.show.Space)
	if wanted.Look != nil && wanted.Size != e.show.Space {
		look := *wanted.Look // of the same part
		look.Scale *= float64(wanted.Size.X) / float64(e.show.Space.X)
		wanted.Look = &look
	}
	return wanted, e.stale
}

// placementOf says where an entity is in the pictures.
func (e *editor) placementOf(entity *scene.Entity) *protocol.Placement {
	at := protocol.PlacementOf(entity, e.game.View(entity), e.game.Look(entity), e.game.Areas(entity))
	at.Outline = e.game.Outline(entity, e.show.Eye)
	return at
}

// still says if the scene has not just changed.
func (e *editor) still() bool { return time.Since(e.pictured) >= stillTime }

// smaller returns space, or the same shape with movingPixels if that is less.
func smaller(space image.Point) image.Point {
	scale := math.Sqrt(movingPixels / (float64(space.X) * float64(space.Y)))
	if scale >= 1 {
		return space
	}
	return image.Pt(int(float64(space.X)*scale), int(float64(space.Y)*scale))
}

func (e *editor) SendPicture(p Picture) {
	message := protocol.Picture{Size: p.Size, Screen: p.Screen, Corner: p.Corner, Scale: p.Scale, Whole: p.Whole, Eye: e.show.Eye != nil, Scene: p.Scene, World: p.World, Unit: p.Unit}
	if selected := e.game.Entity(e.selected); selected != nil {
		message.Selected = e.placementOf(selected)
		if message.Eye && message.Selected.Outline == nil {
			message.Selected = nil // it is on the game's screen, which is not in the picture
		}
	}
	message.Pixels = e.read(p)
	e.pictures <- pictured{message, message.Pixels} // there is room for as many as there are buffers
	e.coarse = !e.still() && smaller(e.show.Space) != e.show.Space
	e.stale, e.pictured = false, time.Now()
}

// read puts the pixels of a picture in the next free buffer.
func (e *editor) read(p Picture) []byte {
	pixels, n := <-e.buffers, 4*p.Size.X*p.Size.Y
	if cap(pixels) < n {
		pixels = make([]byte, n)
	}
	p.Read(pixels[:n])
	return pixels[:n]
}

func (e *editor) showEntry(m protocol.ShowEntry) {
	if m.Space.X <= 0 || m.Space.Y <= 0 {
		e.entry = nil
		return
	}
	version := 0
	if e.entry != nil {
		version = e.entry.Version
		if e.entry.Space == m.Space && e.entry.Around == m.Around || e.entry.Table != m.Table || e.entry.Key != m.Key {
			version++ // or else it is only the view that is different
		}
	}
	e.entry = &Entry{Table: m.Table, Key: m.Key, Space: m.Space, Around: m.Around, Version: version}
}

// restartEntry lets the entry start over because of new data.
func (e *editor) restartEntry() {
	if e.entry != nil {
		e.entry.Version++
	}
}

func (e *editor) WantsEntry() *Entry { return e.entry }

func (e *editor) SendEntry(p EntryPicture) bool {
	m := protocol.EntryPicture{Table: p.Entry.Table, Key: p.Entry.Key, Problem: p.Problem}
	if p.Problem != "" {
		return e.queue(m) == nil // Update finds out that the editor is gone
	}
	if len(e.buffers) == 0 {
		return false
	}
	m.Picture = protocol.Picture{Size: p.Picture.Size, Screen: p.Picture.Screen, Corner: p.Picture.Corner, Scale: p.Picture.Scale, Whole: p.Picture.Whole, Pixels: e.read(p.Picture)}
	if p.Entity != nil {
		m.Picture.Selected = protocol.PlacementOf(p.Entity, p.View, p.Look, nil)
	}
	e.pictures <- pictured{m, m.Picture.Pixels}
	return true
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
	entity := e.game.Entity(e.selected)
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

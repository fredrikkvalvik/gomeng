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
	"reflect"
	"slices"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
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
// editor lets it begin. Without an editor, it returns a link that always plays. It returns
// ErrClosed if whoever launched the game only wanted to know its types.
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
	game        Game
	window      *image.Point
	received    chan protocol.Message // closed when the connection is lost
	outgoing    chan protocol.Message
	selected    api.EntityID
	playing     bool
	lastSent    time.Time              // when the last EntityState was compared or sent
	told        *protocol.EntityState  // that one, or nil if the editor may need it once more
	compared    time.Time              // when others was last compared
	scripts     protocol.Scripts       // the last one sent
	others      protocol.Others        // the last one sent
	types       *api.Types             // the last one sent
	show        protocol.Show          // the pictures that the editor wants
	standsStill bool                   // what the editor shows, see protocol.StandStill
	overlays    protocol.ShowOverlays  // the last one received
	stale       bool                   // the last picture may not be right any more
	coarse      bool                   // the last picture was smaller than the space
	pictured    time.Time              // when the last picture was sent
	stillAfter  time.Duration          // stillTime, except in tests
	previews    []*preview             // to show by themselves
	thumbnail   protocol.DrawThumbnail // the one that the editor waits for, if it has a File
	pictures    chan pictured
	buffers     buffers // for the pixels of the scene
}

// preview is one that the editor wants. It has buffers of its own, so that one cannot keep
// another or the scene from being seen.
type preview struct {
	Preview
	round   int // the last one of ShowPreview
	buffers buffers
}

// buffers are those that are not in use.
type buffers chan []byte

func newBuffers() buffers {
	b := make(buffers, pictureBuffers)
	for range pictureBuffers {
		b <- nil
	}
	return b
}

// pictured is a message with a picture, and the buffer that has its pixels.
type pictured struct {
	message protocol.Message
	pixels  []byte
	from    buffers
}

func newEditor(conn *protocol.Conn, game Game) (*editor, error) {
	e := &editor{
		game: game, received: make(chan protocol.Message, 64), outgoing: make(chan protocol.Message, 64),
		pictures: make(chan pictured, 64), buffers: newBuffers(), stillAfter: stillTime,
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
	if err := conn.Send(protocol.Hello{Version: protocol.Version}); err != nil {
		return err
	}
	logToEditor(conn)
	m, err := conn.Receive()
	if err != nil {
		return err
	}
	if _, ok := m.(protocol.Describe); ok {
		return errors.Join(ErrClosed, conn.Send(protocol.Types{Types: *e.game.Types()}), conn.Close())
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
			p.from <- p.pixels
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
	if e.playing && !e.standsStill {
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
	e.others, e.told = others, nil
	return e.queue(others)
}

func (e *editor) handle(m protocol.Message) error {
	e.stale = true // nearly every message changes what there is to see
	e.told = nil   // and what the editor makes of an EntityState
	switch m := m.(type) {
	case protocol.Select:
		e.selected = m.Entity
		e.lastSent = time.Time{} // answer at once
	case protocol.Change:
		if err := e.game.Apply(m.Edit); err != nil {
			return e.queue(protocol.Refused{ID: m.ID, Reason: err.Error()})
		}
	case protocol.LoadData:
		e.newData()
		if err := e.game.SetData(m.Tables); err != nil {
			slog.Error("data from the editor not used", "error", err)
		}
	case protocol.ChangeData:
		e.newData()
		if err := e.game.EditData(m.Edit); err != nil {
			// The editor has made the same edit already, so this is a mistake in one of them.
			slog.Error("edit to data not made", "error", err)
		}
	case protocol.Show:
		e.show = m
	case protocol.ShowOverlays:
		e.overlays = m
	case protocol.ShowPreview:
		e.showPreview(m)
	case protocol.DrawThumbnail:
		e.thumbnail = m
	case protocol.Pick:
		picked := protocol.Picked{ID: m.ID}
		if hit := e.game.At(m.At, e.show.Eye); hit != nil {
			picked.Hit = e.placementOf(hit)
		}
		return e.queue(picked)
	case protocol.Touch:
		return e.queue(protocol.Touched{ID: m.ID, Places: e.game.Surface(m.Entity, m.At, e.show.Eye)})
	case protocol.TouchPreview:
		return e.queue(protocol.Touched{ID: m.ID, Places: e.game.PreviewSurface(m.Preview, m.At, m.Through)})
	case protocol.UseTool:
		answer, err := e.game.RunTool(m.Call)
		return e.queue(protocol.ToolUsed{ID: m.ID, Problem: textOf(err), Answer: answer})
	case protocol.Measure:
		return e.queue(protocol.Measured{ID: m.ID, Extent: e.game.Extent()})
	case protocol.Play:
		e.playing = m.Playing
	case protocol.StandStill:
		e.standsStill = m.On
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

func (e *editor) Overlays() Overlays {
	return Overlays{On: e.overlays.Names, HidePictures: e.overlays.HidePictures, Selected: e.selected}
}

// WantsPicture asks for smaller pictures while the scene keeps changing, if the
// space is large. When it is still, one of the full size follows.
func (e *editor) WantsPicture() (Wanted, bool) {
	if e.show.Space.X <= 0 || e.show.Space.Y <= 0 || len(e.buffers) == 0 {
		return Wanted{}, false
	}
	if e.still() {
		return wantedOf(e.show, e.show.Space), e.stale || e.coarse
	}
	return wantedOf(e.show, smaller(e.show.Space)), e.stale
}

// wantedOf returns the picture of a size that shows what the editor wants to see.
func wantedOf(show protocol.Show, size image.Point) Wanted {
	wanted := Wanted{Size: size, Look: show.Look, Eye: show.Eye}
	if wanted.Look != nil && size != show.Space {
		look := *wanted.Look // of the same part
		look.Scale *= float64(size.X) / float64(show.Space.X)
		wanted.Look = &look
	}
	return wanted
}

// placementOf says where an entity is in the pictures.
func (e *editor) placementOf(entity *scene.Entity) *protocol.Placement {
	at := protocol.PlacementOf(entity, e.game.View(entity), e.game.Look(entity), e.game.Areas(entity))
	at.Outline = e.game.Outline(entity, e.show.Eye)
	return at
}

// still says if the scene has not just changed.
func (e *editor) still() bool { return time.Since(e.pictured) >= e.stillAfter }

// smaller returns space, or the same shape with movingPixels if that is less.
func smaller(space image.Point) image.Point {
	scale := math.Sqrt(movingPixels / (float64(space.X) * float64(space.Y)))
	if scale >= 1 {
		return space
	}
	return image.Pt(int(float64(space.X)*scale), int(float64(space.Y)*scale))
}

func (e *editor) SendPicture(p Picture) {
	message := pictureOf(p)
	message.Eye = e.show.Eye != nil
	if selected := e.game.Entity(e.selected); selected != nil {
		message.Selected = e.placementOf(selected)
		if message.Eye && message.Selected.Outline == nil {
			message.Selected = nil // it is on the game's screen, which is not in the picture
		}
	}
	message.Pixels = e.buffers.read(p)
	e.pictures <- pictured{message, message.Pixels, e.buffers} // SendPreview leaves room for it
	e.coarse = !e.still() && smaller(e.show.Space) != e.show.Space
	e.stale, e.pictured = false, time.Now()
}

// pictureOf returns the message for a picture, still without its pixels.
func pictureOf(p Picture) protocol.Picture {
	return protocol.Picture{Size: p.Size, Screen: p.Screen, Corner: p.Corner, Scale: p.Scale, Whole: p.Whole, Scene: p.Scene, World: p.World, Unit: p.Unit}
}

// read puts the pixels of a picture in the next free buffer.
func (b buffers) read(p Picture) []byte {
	pixels, n := <-b, 4*p.Size.X*p.Size.Y
	if cap(pixels) < n {
		pixels = make([]byte, n)
	}
	p.Read(pixels[:n])
	return pixels[:n]
}

func (e *editor) showPreview(m protocol.ShowPreview) {
	at := slices.IndexFunc(e.previews, func(p *preview) bool { return p.ID == m.ID })
	if m.Space.X <= 0 || m.Space.Y <= 0 {
		if at >= 0 {
			e.previews = slices.Delete(e.previews, at, at+1)
		}
		return
	}
	if at < 0 {
		at = len(e.previews)
		e.previews = append(e.previews, &preview{round: m.Round, buffers: newBuffers()})
	}
	p := e.previews[at]
	version := p.Version
	if m.Round != p.round {
		version++
	}
	p.round = m.Round
	// It hardly ever stands still, so it never gets the larger pictures that the scene does.
	p.Preview = Preview{ID: m.ID, Of: m.Of, Surface: m.Surface, Wanted: wantedOf(m.Show, smaller(m.Space)), Speed: m.Speed, Handles: m.Handles, Remembered: m.Remembered, Selected: m.Selected, Try: m.Try, Version: version, Data: p.Data}
}

// newData lets the previews know that the data is not the same.
func (e *editor) newData() {
	for _, p := range e.previews {
		p.Data++
	}
}

func (e *editor) WantsPreviews() []Preview {
	wanted := make([]Preview, len(e.previews))
	for i, p := range e.previews {
		wanted[i] = p.Preview
		if e.standsStill {
			wanted[i].Speed = 0
		}
	}
	return wanted
}

func (e *editor) SendPreview(p PreviewPicture) bool {
	m := protocol.PreviewPicture{ID: p.ID, Of: p.Of, Problem: p.Problem, First: p.First, Now: p.Now, Handles: p.Handles}
	if p.Problem != "" {
		return e.queue(m) == nil // Update finds out that the editor is gone
	}
	at := slices.IndexFunc(e.previews, func(wanted *preview) bool { return wanted.ID == p.ID })
	if at < 0 || len(e.previews[at].buffers) == 0 || len(e.pictures) >= cap(e.pictures)-pictureBuffers {
		return false
	}
	buffers := e.previews[at].buffers
	m.Picture = pictureOf(p.Picture)
	m.Picture.Eye = p.First.World != nil
	if p.Entity != nil {
		m.Picture.Selected = protocol.PlacementOf(p.Entity, p.View, p.Look, nil)
	}
	m.Picture.Pixels = buffers.read(p.Picture)
	e.pictures <- pictured{m, m.Picture.Pixels, buffers}
	return true
}

func (e *editor) WantsThumbnail() (paths.InGame, int) {
	if e.playing {
		return paths.NoFile, 0 // it would take time from the game
	}
	return e.thumbnail.File, e.thumbnail.Side
}

func (e *editor) SendThumbnail(t Thumbnail) {
	_ = e.queue(protocol.Thumbnail{File: t.File, Uses: t.Uses, Pixels: t.Pixels}) // Update finds out that the editor is gone
	e.thumbnail = protocol.DrawThumbnail{}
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

// sendState sends the state of the selected entity, if the editor does not have it. If older
// messages are still waiting, it is left out: the next one is only a moment away.
func (e *editor) sendState() {
	entity := e.game.Entity(e.selected)
	if entity == nil {
		e.told = nil
		return
	}
	if len(e.outgoing) > 0 || e.told != nil && e.playing && e.standsStill {
		return
	}
	e.lastSent = time.Now()
	state := protocol.StateOf(entity, e.game.ScriptFields)
	if e.told != nil && reflect.DeepEqual(*e.told, state) {
		return
	}
	e.told = &state
	e.outgoing <- state
}

func textOf(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

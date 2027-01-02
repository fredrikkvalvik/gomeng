// Package protocol is how the editor and a running game talk: messages sent
// with gob over a TCP connection on this machine. The pixels of a Picture follow
// the message that it is or is in as they are, because gob is slow for that much data.
//
// The editor listens and launches the game with its address in AddressEnv. The
// game connects and sends Hello, and waits. The editor answers with Begin, which has the scene
// and the data, and the game with Ready, and then runs. Its window shows only while it plays.
// After that, either side sends its messages at any time. Who only wants to know the types of a
// game sends Describe instead of Begin.
package protocol

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"image"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Version changes whenever the messages do. Both sides must have the same one.
const Version = 58

// AddressEnv is the environment variable that tells a game where its editor
// listens. A game without it runs on its own.
const AddressEnv = "GOMENG_EDITOR"

// WindowlessEnv is the environment variable that, if set, makes a game with an
// editor run without opening its window. Tests use it.
const WindowlessEnv = "GOMENG_WINDOWLESS"

// Message is one of the message types below.
type Message interface{ message() }

// Messages from the game to the editor.
type (
	// Hello is always the first message.
	Hello struct{ Version int }

	// Ready answers Begin and Load. If there is a problem, the scene the game
	// had before is still there, or if it had none, the game ends.
	Ready struct{ Problem string }

	// EntityState is what the selected entity looks like right now. It is sent
	// several times a second.
	EntityState struct {
		ID         api.EntityID
		Transform  scene.Transform
		Components []ComponentState // in the order of the entity's components
	}

	// Refused means the game could not make a Change.
	Refused struct {
		ID     int
		Reason string
	}

	// Scripts says which scripts there are. It is sent when that changes.
	Scripts struct {
		Problem string // what is wrong with them now, or nothing
		Names   []api.ScriptName
	}

	// Types describes the types of data and the fields of scripts. It is sent when
	// the game begins and when its scripts have changed.
	Types struct{ Types api.Types }

	// Others lists the entities that run and that the editor does not have: those
	// that scripts have made, and those of other scenes. It is sent when that
	// changes.
	Others struct {
		Scene    paths.InGame // the file of the current scene, if it is not the one being edited
		Entities []EntityName
	}

	// Log is something the game or a script has logged. It can come at any time
	// after Hello.
	Log struct {
		Time   time.Time
		Level  slog.Level
		Text   string
		Script api.ScriptName // the one it is from, if it is from one
		Entity api.EntityID   // the one it is about, if it is about one
	}

	// Paused means that the user closed the game's window, which pauses it.
	Paused struct{}

	// Picture is what the scene looks like. The game sends one when that may have
	// changed, but only as fast as the editor takes them.
	Picture struct {
		Size   image.Point // in pixels
		Screen image.Point // the size of the game's screen, in the game's own pixels
		Corner api.Vec2    // the place on the screen that is in its corner
		Scale  float64     // how many pixels it has for each of the screen's
		Whole  bool        // the game enlarges its screen by whole numbers only, so show it like that
		Eye    bool        // it is the 3D world, seen from the Eye of Show
		// Scene turns places in the scene into places on the game's screen, for what is not
		// fixed. World does so for the 3D world, and is nil if that does not fill the screen.
		// See Matrix3D.See.
		Scene scene.Matrix
		World *scene.Matrix3D
		Unit  float64 // of the places in the scene, in the game's own pixels
		// Selected is nil if nothing is, and for what is in 2D when it is seen from an Eye.
		Selected *Placement // nil if nothing is selected
		Pixels   []byte     // RGBA, row by row
	}

	// PreviewPicture is what something looks like by itself, in a small scene of its own, or
	// why it cannot be shown. It answers ShowPreview, and comes again whenever that has
	// changed.
	PreviewPicture struct {
		ID      int // of the ShowPreview
		Of      api.DataID
		Problem string // why there is no Picture, or nothing
		// Picture is of the small scene. Selected is the entity in its middle, or nil in 3D.
		Picture Picture
		First   scene.Extent // what there was to see when it began; in 3D it has a World
		Now     scene.Extent // the same now
		Handles []api.PreviewHandle
	}

	// Thumbnail answers DrawThumbnail.
	Thumbnail struct {
		File   paths.InGame
		Uses   []paths.InGame // the files that it depends on
		Pixels []byte         // RGBA, row by row; none if there is nothing to see
	}

	// Picked answers Pick.
	Picked struct {
		ID  int
		Hit *Placement // nil if there is nothing
	}

	// Touched answers Touch and TouchPreview, with what is found at each point where something is.
	Touched struct {
		ID     int
		Places []api.Vec3
	}

	// ToolUsed answers UseTool.
	ToolUsed struct {
		ID      int
		Problem string // the mistake in the tool, or nothing
		Answer  api.ToolAnswer
	}

	// Measured answers Measure.
	Measured struct {
		ID     int
		Extent scene.Extent
	}

	// Saved answers Save.
	Saved struct {
		Problem string // why there is no State
		State   scene.GameState
		Window  image.Point // its position on the screen
	}
)

// Messages from the editor to the game.
type (
	// Begin lets the game run.
	Begin struct {
		State   scene.GameState // what to start with
		Data    []api.DataTable // all of it: the game does not read its files
		Window  *image.Point    // where a window was that this one replaces
		Playing bool            // the game it replaces is playing
	}

	// Describe asks for the Types instead of letting the game run. It ends after that.
	Describe struct{}

	// Load replaces everything that runs.
	Load struct{ State scene.GameState }

	// LoadData replaces all data.
	LoadData struct{ Tables []api.DataTable }

	// ChangeData makes an edit to the data. The game takes every edit that the
	// editor could make.
	ChangeData struct{ Edit data.Edit }

	// Save asks for the whole running state.
	Save struct{}

	// Select asks for EntityState messages about an entity. An empty ID stops
	// them.
	Select struct{ Entity api.EntityID }

	// Show asks for Pictures that fill a space, in pixels. An empty one stops them. Look
	// says which part of the game's screen they show, and can go beyond it. Without one,
	// that is all of the screen, as large as fits. With an Eye, the pictures show the 3D
	// world from there instead of what the game's cameras see, and Pick goes by that too.
	Show struct {
		Space image.Point
		Look  *scene.Look
		Eye   *scene.Eye
	}

	// ShowOverlays says which overlays are drawn over the game, in its window and in the
	// Pictures. Those have the overlays for the components of the selected entity too, with
	// only what is about that one.
	ShowOverlays struct {
		Names        []string
		HidePictures bool // only the overlays are seen
	}

	// ShowPreview asks for PreviewPictures of something by itself. An empty Space stops
	// them. Every message has all that the editor wants, not only what is new.
	ShowPreview struct {
		// ID says which preview this is about: the game shows one for each. An editor has
		// one in each of its windows.
		ID int
		// Show is about the small scene. Without a Look in 2D or an Eye in 3D, it is seen
		// as First.LookAll says.
		Show
		Of         api.DataID
		Surface    bool                // it is on the surface of a workbench, where it may be empty
		Round      int                 // another number starts it over
		Speed      float64             // of its time; 0 is a pause
		Handles    []api.PreviewHandle // those that the user has dragged
		Remembered []api.Field         // what the editor has for script.Remember
		Selected   []api.MarkName      // with the tools of the entry
		Try        data.Edit           // an edit to the data that counts only here, or nil
	}

	// DrawThumbnail asks for a small picture of a model or a template, as it is in its file.
	// The answer comes when the game does not play. Only the last one gets an answer.
	DrawThumbnail struct {
		File paths.InGame
		Side int // how long its sides are, in pixels
	}

	// UseTool lets a tool of the game act and describe itself. The game changes nothing: the
	// editor makes what is in the answer into edits.
	UseTool struct {
		ID   int
		Call api.ToolCall
	}

	// Measure asks how far everything goes that the game shows.
	Measure struct{ ID int }

	// Pick asks what is at a point on the game's screen.
	Pick struct {
		ID int
		At api.Vec2
	}

	// Touch asks for the places at some points on the game's screen, as the children of an
	// entity count them. In 3D that is on what is seen there, or on the ground of the entity.
	Touch struct {
		ID     int
		Entity api.EntityID
		At     []api.Vec2
	}

	// TouchPreview is Touch for a preview in 3D. The places are in its world: on what is seen
	// there, or on the ground.
	TouchPreview struct {
		ID      int
		Preview int // see ShowPreview
		At      []api.Vec2
		Through bool // it goes through what is shown by the name of something Selected, which the user drags
	}

	// Change makes an edit to the running game. The ID is for Refused.
	Change struct {
		ID   int
		Edit scene.Edit
	}

	// Play starts or pauses the scripts.
	Play struct{ Playing bool }

	// StandStill says if what the editor shows stands still, because the user looks at something
	// else. The game then sends no pictures of what moves in its scene, and all previews
	// pause. What changes in another way is still shown.
	StandStill struct{ On bool }
)

// EntityName is one entity in Others.
type EntityName struct {
	ID     api.EntityID
	Name   string
	Parent api.EntityID // or empty
	Scene  paths.InGame // the file of the scene it is in
	Made   bool         // by a script, so it is not in that file
	Hidden bool         // it, or one it moves with
}

// ComponentState is one component in an EntityState.
type ComponentState struct {
	Type   api.ComponentName
	Script api.ScriptName // for a Script component
	Fields []api.Field    // for a Script component, the fields of the script itself
}

func (Hello) message()          {}
func (Ready) message()          {}
func (EntityState) message()    {}
func (Refused) message()        {}
func (Scripts) message()        {}
func (Types) message()          {}
func (Others) message()         {}
func (Log) message()            {}
func (Paused) message()         {}
func (Picture) message()        {}
func (Touch) message()          {}
func (TouchPreview) message()   {}
func (Touched) message()        {}
func (PreviewPicture) message() {}
func (ShowPreview) message()    {}
func (ShowOverlays) message()   {}
func (Picked) message()         {}
func (Thumbnail) message()      {}
func (DrawThumbnail) message()  {}
func (Measured) message()       {}
func (UseTool) message()        {}
func (ToolUsed) message()       {}
func (Saved) message()          {}
func (Begin) message()          {}
func (Describe) message()       {}
func (Load) message()           {}
func (LoadData) message()       {}
func (ChangeData) message()     {}
func (Save) message()           {}
func (Select) message()         {}
func (Show) message()           {}
func (Pick) message()           {}
func (Measure) message()        {}
func (Change) message()         {}
func (Play) message()           {}
func (StandStill) message()     {}

func init() {
	// Fixed names, so that Hello can be read even if the packages move.
	gob.RegisterName("gomeng.Hello", Hello{})
	gob.RegisterName("gomeng.Ready", Ready{})
	gob.RegisterName("gomeng.EntityState", EntityState{})
	gob.RegisterName("gomeng.Refused", Refused{})
	gob.RegisterName("gomeng.Scripts", Scripts{})
	gob.RegisterName("gomeng.Types", Types{})
	gob.RegisterName("gomeng.Others", Others{})
	gob.RegisterName("gomeng.Log", Log{})
	gob.RegisterName("gomeng.Paused", Paused{})
	gob.RegisterName("gomeng.Picture", Picture{})
	gob.RegisterName("gomeng.PreviewPicture", PreviewPicture{})
	gob.RegisterName("gomeng.ShowPreview", ShowPreview{})
	gob.RegisterName("gomeng.ShowOverlays", ShowOverlays{})
	gob.RegisterName("gomeng.Picked", Picked{})
	gob.RegisterName("gomeng.Thumbnail", Thumbnail{})
	gob.RegisterName("gomeng.DrawThumbnail", DrawThumbnail{})
	gob.RegisterName("gomeng.Measured", Measured{})
	gob.RegisterName("gomeng.UseTool", UseTool{})
	gob.RegisterName("gomeng.ToolUsed", ToolUsed{})
	gob.RegisterName("gomeng.Saved", Saved{})
	gob.RegisterName("gomeng.Begin", Begin{})
	gob.RegisterName("gomeng.Describe", Describe{})
	gob.RegisterName("gomeng.Load", Load{})
	gob.RegisterName("gomeng.LoadData", LoadData{})
	gob.RegisterName("gomeng.ChangeData", ChangeData{})
	gob.RegisterName("gomeng.Save", Save{})
	gob.RegisterName("gomeng.Select", Select{})
	gob.RegisterName("gomeng.Show", Show{})
	gob.RegisterName("gomeng.Pick", Pick{})
	gob.RegisterName("gomeng.Measure", Measure{})
	gob.RegisterName("gomeng.Touch", Touch{})
	gob.RegisterName("gomeng.TouchPreview", TouchPreview{})
	gob.RegisterName("gomeng.Touched", Touched{})
	gob.RegisterName("gomeng.Change", Change{})
	gob.RegisterName("gomeng.Play", Play{})
	gob.RegisterName("gomeng.StandStill", StandStill{})

	// The kinds of edit in Change.
	gob.RegisterName("gomeng.SetField", scene.SetField{})
	gob.RegisterName("gomeng.Together", scene.Together{})
	gob.RegisterName("gomeng.Rename", scene.Rename{})
	gob.RegisterName("gomeng.AddEntities", scene.AddEntities{})
	gob.RegisterName("gomeng.RemoveEntity", scene.RemoveEntity{})
	gob.RegisterName("gomeng.MoveEntity", scene.MoveEntity{})
	gob.RegisterName("gomeng.AddComponent", scene.AddComponent{})
	gob.RegisterName("gomeng.RemoveComponent", scene.RemoveComponent{})
	gob.RegisterName("gomeng.SetLinks", scene.SetLinks{})
	gob.RegisterName("gomeng.PaintTiles", scene.PaintTiles{})
	gob.RegisterName("gomeng.ResizeTiles", scene.ResizeTiles{})

	// The kinds of edit in ChangeData.
	gob.RegisterName("gomeng.data.SetField", data.SetField{})
	gob.RegisterName("gomeng.data.Add", data.Add{})
	gob.RegisterName("gomeng.data.Remove", data.Remove{})
	gob.RegisterName("gomeng.data.Move", data.Move{})
	gob.RegisterName("gomeng.data.Together", data.Together{})
	gob.RegisterName("gomeng.data.Rename", data.Rename{})
}

// Conn sends and receives messages. One goroutine may receive while others
// send.
type Conn struct {
	conn    net.Conn
	reader  *bufio.Reader // the decoder reads no further than its message
	decoder *gob.Decoder

	sending sync.Mutex
	encoder *gob.Encoder
}

// NewConn wraps a network connection.
func NewConn(conn net.Conn) *Conn {
	reader := bufio.NewReader(conn)
	return &Conn{conn: conn, reader: reader, decoder: gob.NewDecoder(reader), encoder: gob.NewEncoder(conn)}
}

// Send sends a message.
func (c *Conn) Send(m Message) error {
	c.sending.Lock()
	defer c.sending.Unlock()
	var pixels []byte
	if picture, ok := pictureIn(m); ok {
		if n, err := pixelBytes(picture.Size); err != nil {
			return err
		} else if n != len(picture.Pixels) {
			return fmt.Errorf("a picture of %v has %d bytes of pixels, not %d", picture.Size, len(picture.Pixels), n)
		}
		pixels, picture.Pixels = picture.Pixels, nil
		m = withPicture(m, picture)
	}
	if err := c.encoder.Encode(&m); err != nil {
		return fmt.Errorf("send %T: %w", m, err)
	}
	if pixels != nil {
		if _, err := c.conn.Write(pixels); err != nil {
			return fmt.Errorf("send pixels: %w", err)
		}
	}
	return nil
}

// Receive waits for the next message.
func (c *Conn) Receive() (Message, error) {
	var m Message
	if err := c.decoder.Decode(&m); err != nil {
		return nil, fmt.Errorf("receive message: %w", err)
	}
	if picture, ok := pictureIn(m); ok {
		var err error
		if picture.Pixels, err = receivePixels(c.reader, picture.Size); err != nil {
			return nil, fmt.Errorf("receive pixels: %w", err)
		}
		return withPicture(m, picture), nil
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
	if hello.Version == Version {
		return nil
	}
	todo := "run this in the folder of the game: gomeng update"
	if hello.Version > Version {
		todo = "get a newer gomeng"
	}
	return fmt.Errorf("the game and this editor are from different versions of Gomeng: %s (protocol %d and %d)", todo, hello.Version, Version)
}

// Close ends the connection. A Receive that is waiting returns an error.
func (c *Conn) Close() error { return c.conn.Close() }

// Package editorlink connects a running game to the editor that launched it.
// Only dev builds can connect.
package editorlink

import (
	"errors"
	"image"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// ErrClosed means the editor has gone away.
var ErrClosed = errors.New("the editor closed the connection")

// Link is a game's side of the connection. Use it from the game loop's
// goroutine only.
type Link interface {
	// Update handles what the editor sent since the last call and tells it what
	// changed. Call it every tick. It returns ErrClosed when the editor is gone.
	Update() error
	// Connected says whether there is an editor.
	Connected() bool
	// Playing says whether scripts should run.
	Playing() bool
	// Pause stops playing, because the user closed the window, and tells the
	// editor.
	Pause() error
	// Window returns the position of the window that the game's own replaces, or
	// nil if it does not replace one.
	Window() *image.Point
	// Redraw lets the next picture be sent, also if nothing else changes the scene.
	Redraw()
	// WantsPicture says whether to send a picture of the scene now, and which one. While
	// what the editor shows stands still, it leaves out what only moves.
	WantsPicture() (Wanted, bool)
	// SendPicture sends one. Call it only if WantsPicture says so.
	SendPicture(p Picture)
	// Overlays says what the user wants to see over the game.
	Overlays() Overlays
	// WantsPreviews returns what the editor wants to see by itself, each with another ID.
	WantsPreviews() []Preview
	// SendPreview sends what a preview looks like, or why it cannot be seen. It returns
	// false if the editor has not taken the last ones of it yet.
	SendPreview(p PreviewPicture) bool
	// WantsThumbnail returns the file of a model or a template that the editor wants a small
	// picture of, or nothing, and how long its sides are in pixels.
	WantsThumbnail() (file paths.InGame, side int)
	// SendThumbnail answers that.
	SendThumbnail(t Thumbnail)
	// Windowless says whether to run without a window, as tests do.
	Windowless() bool
}

// Wanted is a picture that the editor wants. See protocol.Show.
type Wanted struct {
	Size image.Point // in pixels
	Look *scene.Look // nil for the whole screen
	Eye  *scene.Eye  // nil for the game's own cameras
}

// Picture is what the scene looks like.
type Picture struct {
	Size   image.Point         // in pixels
	Screen image.Point         // the size of the game's screen, in the game's own pixels
	Corner api.Vec2            // the place on the screen that is in its corner
	Scale  float64             // how many pixels it has for each of the screen's
	Whole  bool                // it is enlarged by whole numbers only
	Scene  scene.Matrix        // from places in the scene to the screen, for what is not fixed
	World  *scene.Matrix3D     // the same from the 3D world, or nil if that does not fill the screen
	Unit   float64             // of the places in the scene, in the game's own pixels
	Read   func(pixels []byte) // gets the pixels, as RGBA
}

// Overlays is what the user wants to see over the game. See protocol.ShowOverlays.
type Overlays struct {
	On           []string     // the names of those that are on
	HidePictures bool         // nothing else is seen
	Selected     api.EntityID // or empty
}

// Preview is an entry of data to show by itself. See protocol.ShowPreview.
type Preview struct {
	ID      int
	Of      api.DataID
	Surface bool // it may be empty
	Wanted
	Speed      float64 // 0 is a pause, also while what the editor shows stands still
	Handles    []api.PreviewHandle
	Remembered []api.Field
	Selected   []api.MarkName
	Try        data.Edit
	Version    int // another one whenever it must start over
	Data       int // another one whenever the data is, which can be all that a preview needs to go on
}

// PreviewPicture is what a Preview looks like. See protocol.PreviewPicture.
type PreviewPicture struct {
	ID         int // of the Preview
	Of         api.DataID
	Problem    string // why there is no Picture, if there is none
	Picture    Picture
	First, Now scene.Extent
	Handles    []api.PreviewHandle
	Entity     *scene.Entity // in the middle, or nil if it is gone or if that is in 3D
	// View and Look are those of Entity; see Game.
	View, Look scene.Matrix
}

// Thumbnail is a small picture of a file. See protocol.Thumbnail.
type Thumbnail struct {
	File   paths.InGame
	Uses   []paths.InGame
	Pixels []byte
}

// Other is a running entity that the editor does not know.
type Other struct {
	Entity *scene.Entity
	Scene  paths.InGame // the file of the scene it is in
	Made   bool         // by a script, so it is not in that file
}

// Game is what the link needs from the game.
type Game interface {
	// Entity returns the running entity with an ID, or nil.
	Entity(id api.EntityID) *scene.Entity
	// Running returns the entities that the editor does not know: those that
	// scripts have made, and those of other scenes. If the game has gone to
	// another scene than the one that is being edited, file is where that is
	// from.
	Running() (file paths.InGame, others []Other)
	// Load replaces everything that runs. If it fails, all of it stays.
	Load(state scene.GameState) error
	// Save returns everything as it is now.
	Save() (scene.GameState, error)
	// Apply makes an edit to the scene that is being edited, and to what runs in
	// it.
	Apply(edit scene.Edit) error
	// ScriptFields returns the fields of a running script as they are now.
	ScriptFields(c *scene.Component) ([]api.Field, error)
	// At returns the topmost entity at a point on the game's screen, or nil. With an eye,
	// that is in the 3D world as it is seen from there.
	At(p api.Vec2, eye *scene.Eye) *scene.Entity
	// Surface returns the places at some points on the game's screen, as the children of an
	// entity count them. It leaves out points where nothing is.
	Surface(entity api.EntityID, at []api.Vec2, eye *scene.Eye) []api.Vec3
	// PreviewSurface is Surface for the 3D world of a preview, as the editor sees it now. It can go
	// through what is selected.
	PreviewSurface(id int, at []api.Vec2, through bool) []api.Vec3
	// Outline returns where an entity in the 3D world is seen, also from an eye. It is nil
	// for others.
	Outline(e *scene.Entity, eye *scene.Eye) *scene.Outline
	// Extent returns how far everything goes that the game shows.
	Extent() scene.Extent
	// Areas returns what the components of an entity cover, in pixels relative to
	// it.
	Areas(e *scene.Entity) []scene.Rect
	// View returns the matrix that turns places in the scene into places on the
	// game's screen, for an entity.
	View(e *scene.Entity) scene.Matrix
	// Look returns the matrix that turns places in what an entity looks like into
	// places on the game's screen. They are in pixels, relative to the entity.
	Look(e *scene.Entity) scene.Matrix
	// Types describes what the scripts have that the editor makes forms for. The
	// result is another one whenever the scripts are.
	Types() *api.Types
	// SetData replaces all data. From then on, the game's files do not count.
	SetData(tables []api.DataTable) error
	// EditData makes an edit to the data.
	EditData(edit data.Edit) error
	// RunTool lets a tool of the editor act, and says what it looks like then.
	RunTool(call api.ToolCall) (api.ToolAnswer, error)
	// ScriptProblem says what is wrong with the scripts now, or nothing.
	ScriptProblem() string
	// ScriptNames returns the names of all scripts the game has.
	ScriptNames() []api.ScriptName
	// WindowPosition is where the game's window is on the screen.
	WindowPosition() image.Point
}

// None is the link of a game that has no editor.
var None Link = noEditor{}

// noEditor is the link of a game that runs on its own.
type noEditor struct{}

func (noEditor) Update() error { return nil }

func (noEditor) Connected() bool { return false }

func (noEditor) Playing() bool { return true }

func (noEditor) Pause() error { return nil }

func (noEditor) Window() *image.Point { return nil }

func (noEditor) Redraw() {}

func (noEditor) WantsPicture() (Wanted, bool) { return Wanted{}, false }

func (noEditor) SendPicture(Picture) {}

func (noEditor) Overlays() Overlays { return Overlays{} }

func (noEditor) WantsPreviews() []Preview { return nil }

func (noEditor) SendPreview(PreviewPicture) bool { return true }

func (noEditor) WantsThumbnail() (paths.InGame, int) { return paths.NoFile, 0 }

func (noEditor) SendThumbnail(Thumbnail) {}

func (noEditor) Windowless() bool { return false }

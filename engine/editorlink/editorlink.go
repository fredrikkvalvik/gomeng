// Package editorlink connects a running game to the editor that launched it.
// Only dev builds can connect.
package editorlink

import (
	"errors"
	"image"

	"github.com/fredrikkvalvik/gomeng/engine/api"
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
	// Windowless says whether to run without a window, as tests do.
	Windowless() bool
}

// Game is what the link needs from the game.
type Game interface {
	// ScenePath is where the scene file is that the game starts with.
	ScenePath() string
	Scene() *scene.Scene
	// Load replaces the scene. If it fails, the old one stays.
	Load(state scene.State) error
	// Save returns the scene as it is now, with its scripts.
	Save() (scene.State, error)
	// Apply makes an edit to the scene and to what runs in it.
	Apply(edit scene.Edit) error
	// ScriptFields returns the fields of a running script as they are now.
	ScriptFields(c *scene.Component) ([]api.Field, error)
	// ScriptProblem says what is wrong with the scripts now, or nothing.
	ScriptProblem() string
	// ScriptNames returns the names of all scripts the game has.
	ScriptNames() []string
	// WindowPosition is where the game's window is on the screen.
	WindowPosition() image.Point
}

// noEditor is the link of a game that runs on its own.
type noEditor struct{}

func (noEditor) Update() error { return nil }

func (noEditor) Connected() bool { return false }

func (noEditor) Playing() bool { return true }

func (noEditor) Pause() error { return nil }

func (noEditor) Window() *image.Point { return nil }

func (noEditor) Windowless() bool { return false }

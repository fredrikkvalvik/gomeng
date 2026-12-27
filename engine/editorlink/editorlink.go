// Package editorlink connects a running game to the editor that launched it.
// Only dev builds can connect.
package editorlink

import (
	"errors"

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
	// Playing says whether scripts should run.
	Playing() bool
}

// Game is what the link needs from the game.
type Game interface {
	Scene() *scene.Scene
	// Apply makes an edit to the scene and to what runs in it.
	Apply(edit scene.Edit) error
	// ScriptFields returns the fields of a running script as they are now.
	ScriptFields(c *scene.Component) ([]api.Field, error)
}

// noEditor is the link of a game that runs on its own.
type noEditor struct{}

func (noEditor) Update() error { return nil }

func (noEditor) Playing() bool { return true }

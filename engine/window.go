package engine

import (
	"errors"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// runWithEditor runs a game whose window shows only while it plays.
func (g *game) runWithEditor() error {
	ebiten.SetWindowVisible(false)
	ebiten.SetWindowClosingHandled(true)
	w := &editedGame{game: g}
	if at := g.editor.Window(); at != nil {
		ebiten.SetWindowPosition(at.X, at.Y)
		// A new version that goes on playing was made by saving a file, so the
		// user is typing in another window.
		w.unfocused = g.editor.Playing()
	}
	return ebiten.RunGameWithOptions(w, &ebiten.RunGameOptions{InitUnfocused: w.unfocused})
}

// runWithoutWindow is the loop for tests: everything but drawing.
func (g *game) runWithoutWindow() error {
	ticks := time.NewTicker(time.Second / time.Duration(ebiten.TPS()))
	defer ticks.Stop()
	for range ticks.C {
		if err := g.Update(); errors.Is(err, ebiten.Termination) {
			return nil
		} else if err != nil {
			return err
		}
	}
	return nil
}

// raiseTicks is how long a window without focus floats to get in front.
const raiseTicks = 5

// editedGame is a game with an editor, in Ebitengine's loop.
type editedGame struct {
	*game
	unfocused bool // the window never takes the focus by itself
	shown     bool
	raised    int           // ticks until the window stops floating
	picture   *ebiten.Image // what the editor sees; nil until it wants to
}

func (w *editedGame) Update() error {
	if ebiten.IsWindowBeingClosed() {
		if err := w.editor.Pause(); err != nil {
			return err
		}
	}
	if err := w.game.Update(); err != nil {
		return err
	}
	if w.raised > 0 {
		if w.raised--; w.raised == 0 {
			ebiten.SetWindowFloating(false)
		}
	}
	if playing := w.editor.Playing(); playing != w.shown {
		w.shown = playing
		if playing && w.unfocused {
			// Without the focus, a window opens behind the active one.
			ebiten.SetWindowFloating(true)
			w.raised = raiseTicks
		}
		ebiten.SetWindowVisible(playing)
	}
	return nil
}

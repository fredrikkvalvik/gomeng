package engine

import (
	"errors"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// runWithEditor runs a game whose window shows only while it plays.
func (g *game) runWithEditor() error {
	w := &editedGame{game: g}
	o := window.Options{Title: g.config.Title, Size: g.windowSize, Position: g.editor.Window(), Hidden: true, KeepsOpen: true}
	if o.Position != nil {
		// A new version that goes on playing was made by saving a file, so the
		// user is typing in another window.
		w.unfocused = g.editor.Playing()
	}
	o.Unfocused = w.unfocused
	return window.Run(w, o)
}

// runWithoutWindow is the loop for tests: everything but drawing.
func (g *game) runWithoutWindow() error {
	ticks := time.NewTicker(time.Second / window.UpdatesPerSecond)
	defer ticks.Stop()
	for range ticks.C {
		if err := g.Update(); errors.Is(err, window.ErrOver) {
			return nil
		} else if err != nil {
			return err
		}
	}
	return nil
}

// raiseTicks is how long a window without focus floats to get in front.
const raiseTicks = 5

// editedGame is a game with an editor, in the window's loop.
type editedGame struct {
	*game
	unfocused bool // the window never takes the focus by itself
	shown     bool
	raised    int              // ticks until the window stops floating
	picture   *graphics.Target // what the editor sees; nil until it wants to
}

func (w *editedGame) Update() error {
	if window.Closing() {
		if err := w.editor.Pause(); err != nil {
			return err
		}
	}
	if err := w.game.Update(); err != nil {
		return err
	}
	if w.raised > 0 {
		if w.raised--; w.raised == 0 {
			window.Float(false)
		}
	}
	if playing := w.editor.Playing(); playing != w.shown {
		w.shown = playing
		if playing && w.unfocused {
			// Without the focus, a window opens behind the active one.
			window.Float(true)
			w.raised = raiseTicks
		}
		window.Show(playing)
	}
	return nil
}

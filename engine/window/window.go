// Package window opens the window of a program and runs its loop there: it says when the
// next update is due, reads the keys and the mouse for it, and shows what is drawn.
//
// This package and graphics are the only ones that know raylib. A program has one window
// at most, and only the main thread can use it, so everything here belongs there except Do.
package window

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"runtime"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/fredrikkvalvik/gomeng/engine/graphics"
)

// The main function keeps the thread that it starts on, because init runs there too.
func init() { runtime.LockOSThread() }

// ErrOver is returned by an Update to end the loop. Nothing went wrong then.
var ErrOver = errors.New("the game is over")

// Game is what runs in a window.
type Game interface {
	// Update lets one moment pass, UpdatesPerSecond times a second.
	Update() error
	// Draw draws on a black target with the pixels of the window, also while that is
	// hidden.
	Draw(target *graphics.Target)
}

// Options say how the window begins.
type Options struct {
	Title string
	// Size returns how large it is on a display of a size.
	Size      func(display image.Point) image.Point
	Position  *image.Point // on the display; nil for the middle
	Hidden    bool         // until Show
	Unfocused bool         // it never takes the focus by itself
	KeepsOpen bool         // the user cannot close it, but Closing says that they try to
}

// opened is the window as the loop knows it.
var opened struct {
	Options
	shown, closing bool
	target         *graphics.Target
}

// Run opens the window and runs the game until the window is closed or the game is over.
func Run(game Game, o Options) error {
	if err := open(o); err != nil {
		return err
	}
	defer rl.CloseWindow()
	Show(!o.Hidden)
	clock := pace{last: time.Now()}
	for {
		time.Sleep(clock.wait(time.Now()))
		poll()
		opened.closing = rl.WindowShouldClose()
		if opened.closing && !o.KeepsOpen {
			return nil
		}
		for range clock.due(time.Now()) {
			if err := game.Update(); errors.Is(err, ErrOver) {
				return nil
			} else if err != nil {
				return err
			}
			forgetPresses()
		}
		if size := Size(); opened.target == nil || opened.target.Bounds().Size() != size {
			if opened.target != nil {
				opened.target.Free()
			}
			opened.target = graphics.NewTarget(size)
		}
		opened.target.Fill(color.Black)
		game.Draw(opened.target)
		if !opened.shown {
			graphics.Submit()
			continue
		}
		opened.target.Show()
		rl.SwapScreenBuffer() // waits for the display
	}
}

// open makes the window, still hidden.
func open(o Options) error {
	rl.SetTraceLogLevel(rl.LogWarning)
	var flags uint32 = rl.FlagWindowHidden | rl.FlagWindowHighdpi | rl.FlagWindowResizable | rl.FlagVsyncHint
	flags |= rl.FlagWindowAlwaysRun // or raylib waits while the window is minimized
	if o.Unfocused {
		flags |= rl.FlagWindowUnfocused
	}
	rl.SetConfigFlags(flags)
	rl.InitWindow(640, 480, o.Title)
	if !rl.IsWindowReady() {
		return fmt.Errorf("no window could be opened: is there a display, and does it have OpenGL 3.3?")
	}
	rl.SetExitKey(rl.KeyNull)
	watchClicks()
	opened.Options, opened.shown, opened.closing, opened.target = o, false, false, nil
	if o.Size == nil {
		return nil
	}
	monitor := rl.GetCurrentMonitor()
	// Sizes are in points, of which each has a few pixels. A Mac measures its displays
	// in points as well, others in pixels.
	pixels := 1.
	if runtime.GOOS != "darwin" {
		pixels = float64(rl.GetWindowScaleDPI().X)
	}
	display := image.Pt(rl.GetMonitorWidth(monitor), rl.GetMonitorHeight(monitor))
	size := o.Size(image.Pt(int(float64(display.X)/pixels), int(float64(display.Y)/pixels)))
	rl.SetWindowSize(size.X, size.Y)
	at := o.Position
	if at == nil {
		corner := rl.GetMonitorPosition(monitor)
		around := display.Sub(image.Pt(int(float64(size.X)*pixels), int(float64(size.Y)*pixels)))
		at = &image.Point{X: int(corner.X) + around.X/2, Y: int(corner.Y) + around.Y/3}
	}
	rl.SetWindowPosition(at.X, at.Y)
	return nil
}

// Size is how many pixels the window has on the display. It is zero without a window.
func Size() image.Point {
	if !rl.IsWindowReady() {
		return image.Point{}
	}
	return image.Pt(max(rl.GetRenderWidth(), 1), max(rl.GetRenderHeight(), 1))
}

// Show shows the window, or hides it.
func Show(shown bool) {
	if opened.shown = shown; !shown {
		rl.SetWindowState(rl.FlagWindowHidden)
		return
	}
	rl.ClearWindowState(rl.FlagWindowHidden)
	if !opened.Unfocused {
		rl.SetWindowFocused()
	}
}

// Float keeps the window in front of all others, or stops that.
func Float(on bool) {
	if on {
		rl.SetWindowState(rl.FlagWindowTopmost)
	} else {
		rl.ClearWindowState(rl.FlagWindowTopmost)
	}
}

// Position is where the window is on the display. It is the origin without a window.
func Position() image.Point {
	if !rl.IsWindowReady() {
		return image.Point{}
	}
	at := rl.GetWindowPosition()
	return image.Pt(int(at.X), int(at.Y))
}

// Closing says that the user has tried to close the window since the last update.
func Closing() bool { return opened.closing }

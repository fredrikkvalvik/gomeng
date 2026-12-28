package window

import (
	"sync/atomic"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Only the main thread can draw, but the tests of a package run on others. So Beside
// keeps the main thread for what they hand over with Do.

var (
	working atomic.Bool
	work    = make(chan func())
)

// breath is how often a hidden window answers the system while it has nothing to do.
const breath = 100 * time.Millisecond

// Beside runs f, with a window beside it that is never shown. Call it on the main thread.
func Beside(f func()) error {
	if err := open(Options{Unfocused: true}); err != nil {
		return err
	}
	defer rl.CloseWindow()
	working.Store(true)
	defer working.Store(false)
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		f()
	}()
	breaths := time.NewTicker(breath)
	defer breaths.Stop()
	for {
		select {
		case do := <-work:
			do()
		case <-breaths.C:
			rl.PollInputEvents()
		case <-ended:
			return nil
		}
	}
}

// Do runs f where it can draw, and waits for it. It returns false if that is not possible,
// because the caller does not run inside of Beside.
func Do(f func()) bool {
	if !working.Load() {
		return false
	}
	done := make(chan struct{})
	work <- func() {
		defer close(done)
		f()
	}
	<-done
	return true
}

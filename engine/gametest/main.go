package gametest

import (
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// The graphics card only works for the main thread of a program, inside
// Ebitengine's loop. So Main runs that loop there, with the tests beside it, and
// they hand over what draws.

func init() { runtime.LockOSThread() } // init runs on the main thread

// drawing is true while the loop runs.
var drawing atomic.Bool

var work = make(chan func())

// draw runs f in the loop and waits for it.
func draw(f func()) {
	done := make(chan struct{})
	work <- func() {
		defer close(done)
		f()
	}
	<-done
}

// Main runs the tests of a game that take pictures. Call it from TestMain. It
// needs a computer with a screen.
func Main(m *testing.M) {
	l := &loop{ended: make(chan int, 1)}
	ebiten.SetWindowSize(1, 1)
	ebiten.SetWindowVisible(false)
	drawing.Store(true)
	go func() { l.ended <- m.Run() }()
	if err := ebiten.RunGameWithOptions(l, &ebiten.RunGameOptions{InitUnfocused: true, SkipTaskbar: true}); err != nil {
		fmt.Fprintln(os.Stderr, "pictures of the game:", err)
		os.Exit(1)
	}
	os.Exit(l.code)
}

// loop is Ebitengine's loop without a game.
type loop struct {
	ended chan int
	code  int
}

func (l *loop) Update() error {
	select {
	case l.code = <-l.ended:
		return ebiten.Termination
	default:
		return nil
	}
}

func (l *loop) Draw(*ebiten.Image) {
	select {
	case f := <-work:
		f()
	default:
	}
}

func (l *loop) Layout(int, int) (int, int) { return 1, 1 }

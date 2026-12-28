package gametest

import (
	"fmt"
	"os"
	"testing"

	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// Main runs the tests of a game that take pictures. Call it from TestMain. It
// needs a computer with a screen.
func Main(m *testing.M) {
	code := 0
	if err := window.Beside(func() { code = m.Run() }); err != nil {
		fmt.Fprintln(os.Stderr, "pictures of the game:", err)
		os.Exit(1)
	}
	os.Exit(code)
}

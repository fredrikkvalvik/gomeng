// Package scripts holds the game's scripts, one per file.
//
// Their names begin with Climb, because the tests of the engine have the scripts
// of all examples in one program, where no two can have the same name.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
)

// Host is how the engine gets at the scripts in this package.
func Host() *script.Host {
	return script.NewHost(physics2d.New(physics2d.Settings{Meter: 1}))
}

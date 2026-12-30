// Package scripts holds the game's scripts, one per file.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
)

// Host is how the engine gets at the scripts in this package.
func Host() *script.Host {
	return script.NewHost(physics2d.New(physics2d.Settings{Gravity: 900, Meter: 32}))
}

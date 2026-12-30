// Package scripts holds the game's scripts, one per file. Their names in scenes
// begin with Looks, because in compiled code they share one list with the scripts
// of the other examples.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
)

// Host is how the engine gets at the scripts in this package.
func Host() *script.Host {
	return script.NewHost(physics2d.New(physics2d.Settings{Meter: 1}))
}

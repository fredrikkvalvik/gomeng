// Package scripts holds the game's scripts. They are in the package looks, which
// all looks of the scene share.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	_ "github.com/fredrikkvalvik/gomeng/examples/looks" // registers them
)

// Host is how the engine gets at the scripts in this package.
func Host() *script.Host { return script.NewHost() }

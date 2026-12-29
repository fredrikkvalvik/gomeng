// Package scripts has the map that the game shows, and the workbench to draw one.
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Host is how the engine gets at the scripts in this package.
func Host() *script.Host { return script.NewHost() }

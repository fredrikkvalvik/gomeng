// Package scripts holds the game's scripts, one per file.
//
// Scenes know them by names that begin with Swarm. The tests of the engine run
// several games in one program, and there no two scripts can have the same name.
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Host is how the engine gets at the scripts in this package.
func Host() *script.Host { return script.NewHost() }

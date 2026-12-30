// Package scripts holds the game's scripts, one per file. What there is to play
// with is in cards.go, enemies.go and waves.go.
//
// Scripts have the name of their type with Defense in front, because the engine's
// tests are one program with the scripts of all examples, and two of those cannot
// have the same name.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

// Host is how the engine gets at the scripts in this package.
func Host() *script.Host { return script.NewHost(sound.New()) }

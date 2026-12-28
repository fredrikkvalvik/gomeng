// Package scripts holds the game's scripts, one per file. Their names in scenes
// begin with Looks, because in compiled code they share one list with the scripts
// of the other examples.
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Host is how the engine gets at the scripts in this package.
func Host() *script.Host { return script.NewHost() }

// tiles returns the map of the scene, if it is there.
func tiles(ctx script.Context) (script.Map, bool) {
	ground, ok := ctx.Find("Map")
	if !ok {
		return nil, false
	}
	return ground.Map()
}

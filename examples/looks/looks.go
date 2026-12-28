// Package looks has the scripts of a small scene that comes in several looks:
// looks-pixel is pixel art, and looks-smooth has detailed pictures. The scripts
// know only units, so they are the same for all of them.
package looks

import "github.com/fredrikkvalvik/gomeng/engine/script"

// tiles returns the map of the scene, if it is there.
func tiles(ctx script.Context) (script.Map, bool) {
	ground, ok := ctx.Find("Map")
	if !ok {
		return nil, false
	}
	return ground.Map()
}

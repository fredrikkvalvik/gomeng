package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/camera"
)

// mapName is the name of the entity with the map, which everything that walks
// is a child of.
const mapName = "Map"

// look moves the camera to the hero, but never beyond the edges of the map. The
// hero calls it after walking. A script on the camera could have its turn before
// the hero's, and would then always be one update behind.
func look(hero script.Context) {
	eye, ok := hero.Find("Camera")
	place, there := hero.Find(mapName)
	if !ok || !there {
		return
	}
	tiles, ok := place.Map()
	if !ok {
		return
	}
	eye.SetPosition(camera.Keep(hero.Position(), hero.View(), camera.AreaOf(tiles)))
}

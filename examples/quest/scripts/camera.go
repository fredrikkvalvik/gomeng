package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// mapName is the name of the entity with the map, which everything that walks
// is a child of.
const mapName = "Map"

// Half the size of the screen, in units. A tile is one unit.
const (
	halfWidth  = 10
	halfHeight = 5.625
)

// look moves the camera to the hero, but never beyond the edges of the map. The
// hero calls it after walking. A script on the camera could have its turn before
// the hero's, and would then always be one update behind.
func look(hero script.Context) {
	camera, ok := hero.Find("Camera")
	place, there := hero.Find(mapName)
	if !ok || !there {
		return
	}
	tiles, ok := place.Map()
	if !ok {
		return
	}
	columns, rows := tiles.Size()
	at := hero.Position()
	camera.SetPosition(script.Vec2{
		X: min(max(at.X, halfWidth), float64(columns)-halfWidth),
		Y: min(max(at.Y, halfHeight), float64(rows)-halfHeight),
	})
}

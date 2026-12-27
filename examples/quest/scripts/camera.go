package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// mapName is the name of the entity with the map, which everything that walks
// is a child of.
const mapName = "Map"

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
	first, beyond := tiles.Center(script.Cell{}), tiles.Center(script.Cell{X: columns, Y: rows})
	at := hero.Position()
	camera.SetPosition(script.Vec2{
		X: min(max(at.X, 160), beyond.X-first.X-160), // half a screen from the edge
		Y: min(max(at.Y, 90), beyond.Y-first.Y-90),
	})
}

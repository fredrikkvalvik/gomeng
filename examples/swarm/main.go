// Swarm is an action game: one hero, ten minutes, and more enemies all the time.
// It is in pixel art, and shows one script that moves hundreds of entities,
// upgrades to choose from, and a camera that follows.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/swarm/scripts"
)

var config = engine.Config{
	ID:         "gomeng-swarm-2",
	Title:      "Swarm",
	Width:      320,
	Height:     180,
	UnitPixels: 16, // a tile is one unit
	PixelArt:   true,
	Scripts:    scripts.Host(),
	Scene:      "scenes/menu.toml",
	Global:     "scenes/global.toml", // the Theme and the Music for all scenes
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

// Swarm is an action game: one hero, ten minutes, and more enemies all the time.
// It is in pixel art, and shows one script that moves hundreds of entities,
// upgrades to choose from, and a camera that follows.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/swarm/scripts"
)

func main() {
	err := engine.Run(engine.Config{
		ID:       "gomeng-swarm",
		Title:    "Swarm",
		Width:    320,
		Height:   180,
		PixelArt: true,
		Scripts:  scripts.Host(),
		Scene:    "scenes/menu.toml",
		Global:   "scenes/global.toml", // the Theme and the Music for all scenes
	})
	if err != nil {
		log.Fatal(err)
	}
}

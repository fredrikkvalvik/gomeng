// Defense is a tower defense that is played with a deck of cards, in pixel art.
// The player builds between the waves, and keeps the towers for the whole run.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/defense/scripts"
)

func main() {
	err := engine.Run(engine.Config{
		ID:       "gomeng-defense",
		Title:    "Castle and Cards",
		Width:    320,
		Height:   180,
		PixelArt: true,
		Scripts:  scripts.Host(),
		Scene:    "scenes/menu.toml",
		Global:   "scenes/global.toml", // the Theme and the music for all scenes
	})
	if err != nil {
		log.Fatal(err)
	}
}

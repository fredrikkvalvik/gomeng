// Defense is a tower defense that is played with a deck of cards, in pixel art.
// The player builds between the waves, and keeps the towers for the whole run.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/defense/scripts"
)

var config = engine.Config{
	ID:         "gomeng-defense-2",
	Title:      "Castle and Cards",
	Width:      320,
	Height:     180,
	UnitPixels: 16, // a tile is one unit
	PixelArt:   true,
	Scripts:    scripts.Host(),
	Scene:      "scenes/menu.toml",
	Global:     "scenes/global.toml", // the Theme and the music for all scenes
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

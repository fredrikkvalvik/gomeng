// Climb is a platformer in pixel art: three levels up a mountain, with a camera
// that follows, moving platforms, springs and enemies.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/climb/scripts"
)

var config = engine.Config{
	ID:         "gomeng-climb-2",
	Title:      "Climb",
	Width:      320,
	Height:     180,
	UnitPixels: 16, // a tile is one unit
	PixelArt:   true,
	Scripts:    scripts.Host(),
	Scene:      "scenes/menu.toml",
	Global:     "scenes/global.toml", // what counts for the whole run
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

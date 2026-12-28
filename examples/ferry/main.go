// Ferry is a game about a small boat in a 3D world: bring people from island to
// island before the sun sets. The people are pixel art, and so is what the camera makes
// of the rest.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/ferry/scripts"
)

var config = engine.Config{
	ID:          "gomeng-ferry",
	Title:       "Ferry",
	Width:       480,
	Height:      270,
	SmallScreen: true, // 3D gets pixels as large as those of the images
	UnitPixels:  16,   // of an image are one metre
	Scripts:     scripts.Host(),
	Scene:       "scenes/menu.toml",
	Global:      "scenes/global.toml",
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

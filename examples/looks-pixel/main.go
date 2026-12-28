// Looks-pixel is a small scene in pixel art. Looks-smooth is the same scene with
// detailed pictures.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/looks-pixel/scripts"
)

var config = engine.Config{
	Title:      "Pixel art",
	Width:      320,
	Height:     180,
	UnitPixels: 16, // a tile is one unit
	PixelArt:   true,
	Scripts:    scripts.Host(),
	Scene:      "scenes/main.toml",
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

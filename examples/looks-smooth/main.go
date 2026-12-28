// Looks-smooth is a small scene with detailed pictures. Looks-pixel is the same
// scene in pixel art.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/looks-smooth/scripts"
)

var config = engine.Config{
	Title:      "Smooth pictures",
	Width:      1280,
	Height:     720,
	UnitPixels: 64, // a tile is one unit
	Scripts:    scripts.Host(),
	Scene:      "scenes/main.toml",
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

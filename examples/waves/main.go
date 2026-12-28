// Waves is a small game of scripts that work together: a tower shoots at the
// enemies that a spawner makes, and a bank keeps the gold from scene to scene.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/waves/scripts"
)

var config = engine.Config{
	Title:   "Waves",
	Width:   640,
	Height:  480,
	Filter:  engine.Smooth, // its images have soft edges
	Scripts: scripts.Host(),
	Scene:   "scenes/main.toml",
	Global:  "scenes/global.toml",
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

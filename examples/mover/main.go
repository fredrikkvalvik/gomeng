// Mover is the smallest game: one sprite, moved by one script.
//
//	mise run dev       scripts reload when saved
//	mise run release   scripts are compiled in
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/mover/scripts"
)

var config = engine.Config{
	Title:   "Mover",
	Width:   640,
	Height:  480,
	Scripts: scripts.Host(),
	Scene:   "scenes/main.toml",
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

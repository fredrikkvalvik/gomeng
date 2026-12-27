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

func main() {
	err := engine.Run(engine.Config{
		Title:   "Mover",
		Width:   640,
		Height:  480,
		Scripts: scripts.Host(),
		Scene:   "scenes/main.toml",
	})
	if err != nil {
		log.Fatal(err)
	}
}

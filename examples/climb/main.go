// Climb is a platformer in pixel art: three levels up a mountain, with a camera
// that follows, moving platforms, springs and enemies.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/climb/scripts"
)

func main() {
	err := engine.Run(engine.Config{
		ID:       "gomeng-climb",
		Title:    "Climb",
		Width:    320,
		Height:   180,
		PixelArt: true,
		Scripts:  scripts.Host(),
		Scene:    "scenes/menu.toml",
		Global:   "scenes/global.toml", // what counts for the whole run
	})
	if err != nil {
		log.Fatal(err)
	}
}

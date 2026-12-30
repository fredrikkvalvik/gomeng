// Climb is a platformer in pixel art: three levels up a mountain, with a camera
// that follows, moving platforms, springs and enemies.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/climb/scripts"
)

func main() {
	if err := engine.Run(scripts.Host()); err != nil {
		log.Fatal(err)
	}
}

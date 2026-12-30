// Ferry is a game about a small boat in a 3D world: bring people from island to
// island before the sun sets. The people are pixel art, and so is what the camera makes
// of the rest.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/ferry/scripts"
)

func main() {
	if err := engine.Run(scripts.Host()); err != nil {
		log.Fatal(err)
	}
}

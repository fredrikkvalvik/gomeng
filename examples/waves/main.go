// Waves is a small game of scripts that work together: a tower shoots at the
// enemies that a spawner makes, and a bank keeps the gold from scene to scene.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/waves/scripts"
)

func main() {
	if err := engine.Run(scripts.Host()); err != nil {
		log.Fatal(err)
	}
}

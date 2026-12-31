// The game that cmd/profile opens in the editor. It is in a module of its own then, with the
// name game.
package main

import (
	"log"

	"game/scripts"

	"github.com/fredrikkvalvik/gomeng/engine"
)

func main() {
	if err := engine.Run(scripts.Host()); err != nil {
		log.Fatal(err)
	}
}

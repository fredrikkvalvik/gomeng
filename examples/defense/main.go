// Defense is a tower defense that is played with a deck of cards, in pixel art.
// The player builds between the waves, and keeps the towers for the whole run.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/defense/scripts"
)

func main() {
	if err := engine.Run(scripts.Host()); err != nil {
		log.Fatal(err)
	}
}

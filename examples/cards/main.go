// Cards is a hand of cards to play onto a map with the mouse. It shows text, a
// camera, and clicking and dragging.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/cards/scripts"
)

func main() {
	err := engine.Run(engine.Config{
		Title:   "Cards",
		Width:   640,
		Height:  480,
		Scripts: scripts.Host(),
		Scene:   "scenes/main.toml",
	})
	if err != nil {
		log.Fatal(err)
	}
}

// Cards is a hand of cards to play onto a map with the mouse. It is in pixel art,
// and shows text, a camera, dragging, menus and a window.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/cards/scripts"
)

func main() {
	if err := engine.Run(scripts.Host()); err != nil {
		log.Fatal(err)
	}
}

// Cards is a hand of cards to play onto a map with the mouse. It is in pixel art,
// and shows text, a camera, dragging, menus and a window.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/cards/scripts"
)

var config = engine.Config{
	ID:         "gomeng-cards-2",
	Title:      "Cards",
	Width:      320,
	Height:     180,
	UnitPixels: 16, // a tile is one unit
	PixelArt:   true,
	Scripts:    scripts.Host(),
	Scene:      "scenes/menu.toml",
	Global:     "scenes/global.toml", // the Theme for all scenes
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

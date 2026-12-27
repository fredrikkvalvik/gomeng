// Cards is a hand of cards to play onto a map with the mouse. It is in pixel art,
// and shows text, a camera, dragging, menus and a window.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/cards/scripts"
)

func main() {
	err := engine.Run(engine.Config{
		ID:       "gomeng-cards",
		Title:    "Cards",
		Width:    320,
		Height:   180,
		PixelArt: true,
		Scripts:  scripts.Host(),
		Scene:    "scenes/menu.toml",
		Global:   "scenes/global.toml", // the Theme for all scenes
	})
	if err != nil {
		log.Fatal(err)
	}
}

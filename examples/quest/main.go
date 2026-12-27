// Quest is a small role-playing game in pixel art: a village, a cave, people to
// talk to, things to find and fights in turns. The keyboard is enough to play it.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/quest/scripts"
)

func main() {
	err := engine.Run(engine.Config{
		ID:       "gomeng-quest",
		Title:    "The Silver Bell",
		Width:    320,
		Height:   180,
		PixelArt: true,
		Scripts:  scripts.Host(),
		Scene:    "scenes/menu.toml",
		Global:   "scenes/global.toml", // the story, and the windows of all scenes
	})
	if err != nil {
		log.Fatal(err)
	}
}

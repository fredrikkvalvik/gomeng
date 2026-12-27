// Quest is a small role-playing game in pixel art: a village, a cave, people to
// talk to, things to find and fights in turns. The keyboard is enough to play it.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/quest/scripts"
)

var config = engine.Config{
	ID:         "gomeng-quest-2",
	Title:      "The Silver Bell",
	Width:      320,
	Height:     180,
	UnitPixels: 16, // a tile is one unit
	PixelArt:   true,
	Scripts:    scripts.Host(),
	Scene:      "scenes/menu.toml",
	Global:     "scenes/global.toml", // the story, and the windows of all scenes
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

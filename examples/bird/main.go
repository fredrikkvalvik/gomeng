// Bird is a small game with physics: a bird falls, flaps, and has to get through the gaps
// between pipes.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/bird/scripts"
)

var config = engine.Config{
	Title:   "Bird",
	Width:   288,
	Height:  320,
	Scripts: scripts.Host(),
	Scene:   "main",
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

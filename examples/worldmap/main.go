// Worldmap shows a map of places and the paths between them, and has an editor for such maps: a
// workbench with modes, actions and a selection. The guide builds it step by step.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/worldmap/scripts"
)

var config = engine.Config{
	ID:      "gomeng-worldmap",
	Title:   "World map",
	Width:   640,
	Height:  360,
	Scripts: scripts.Host(),
	Scene:   "scenes/main.toml",
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

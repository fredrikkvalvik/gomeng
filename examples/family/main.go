// Family shows entities that move, turn and scale along with their parent. It is
// a place to try dragging in the editor.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/family/scripts"
)

var config = engine.Config{
	Title:   "Family",
	Width:   640,
	Height:  480,
	Scripts: scripts.Host(),
	Scene:   "scenes/main.toml",
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

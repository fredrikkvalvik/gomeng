// Family shows entities that move, turn and scale along with their parent. It is
// a place to try dragging in the editor.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/family/scripts"
)

func main() {
	err := engine.Run(engine.Config{
		Title:   "Family",
		Width:   640,
		Height:  480,
		Scripts: scripts.Host(),
		Scene:   "scenes/main.toml",
	})
	if err != nil {
		log.Fatal(err)
	}
}

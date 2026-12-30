// Family shows entities that move, turn and scale along with their parent. It is
// a place to try dragging in the editor.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/family/scripts"
)

func main() {
	if err := engine.Run(scripts.Host()); err != nil {
		log.Fatal(err)
	}
}

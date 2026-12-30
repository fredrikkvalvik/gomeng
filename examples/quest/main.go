// Quest is a small role-playing game in pixel art: a village, a cave, people to
// talk to, things to find and fights in turns. The keyboard is enough to play it.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/quest/scripts"
)

func main() {
	if err := engine.Run(scripts.Host()); err != nil {
		log.Fatal(err)
	}
}

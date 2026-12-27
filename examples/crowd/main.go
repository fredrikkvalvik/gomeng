// Crowd is a thousand entities with a script each, to see how the engine and the
// editor cope with many. Change Count to try more.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/crowd/scripts"
)

func main() {
	err := engine.Run(engine.Config{
		Title:   "Crowd",
		Width:   640,
		Height:  480,
		Scripts: scripts.Host(),
		Scene:   "scenes/main.toml",
	})
	if err != nil {
		log.Fatal(err)
	}
}

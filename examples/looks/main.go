// Looks is a small scene to try the choices of what a game looks like.
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/looks/scripts"
)

var config = engine.Config{
	Title:       "Looks",
	Width:       320,
	Height:      180,
	UnitPixels:  16, // a tile is one unit
	Filter:      engine.Crisp,
	SmallScreen: false,
	WholeSteps:  false,
	Scripts:     scripts.Host(),
	Scene:       "scenes/main.toml",
}

func main() {
	if err := engine.Run(config); err != nil {
		log.Fatal(err)
	}
}

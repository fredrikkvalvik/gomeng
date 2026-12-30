// Mover is the smallest game: one sprite, moved by one script.
//
//	mise run dev       scripts reload when saved
//	mise run release   scripts are compiled in
package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/examples/mover/scripts"
)

func main() {
	if err := engine.Run(scripts.Host()); err != nil {
		log.Fatal(err)
	}
}

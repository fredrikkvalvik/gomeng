package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"

	"github.com/fredrikkvalvik/gomeng/project/newgame/scripts"
)

func main() {
	if err := engine.Run(scripts.Host()); err != nil {
		log.Fatal(err)
	}
}

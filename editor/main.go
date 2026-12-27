// Editor is the Gomeng editor. It takes the directory of the game to edit:
//
//	go run . ../examples/mover
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/fredrikkvalvik/gomeng/editor/ui"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: editor <game directory>")
		os.Exit(2)
	}
	if err := ui.Run(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

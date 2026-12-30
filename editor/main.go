// Editor is the Gomeng editor. It takes the directory of the game to edit, and
// without one opens the last one again:
//
//	go run ./editor examples/mover
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/fredrikkvalvik/gomeng/editor/ui"
)

func main() {
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: editor [game directory]")
		os.Exit(2)
	}
	dir := ""
	if len(os.Args) == 2 {
		dir = os.Args[1]
	}
	if err := ui.Run(dir); err != nil {
		log.Fatal(err)
	}
}

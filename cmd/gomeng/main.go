// Gomeng does things with the folder of a game from the command line:
//
//	gomeng check [folder]    looks for files that the game names but does not have
//	gomeng export [folder]   makes releases for Linux, Windows and this computer
//
// Without a folder, it is the one that you are in.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/fredrikkvalvik/gomeng/project"
)

const usage = `usage:
  gomeng check [folder]    look for files that the game names but does not have
  gomeng export [folder]   make releases for Linux, Windows and this computer`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 || len(args) > 2 {
		return errors.New(usage)
	}
	dir := "."
	if len(args) == 2 {
		dir = args[1]
	}
	switch args[0] {
	case "check":
		problems, err := project.Check(ctx, dir)
		if err == nil && len(problems) > 0 {
			err = project.ProblemsError(problems)
		}
		if err == nil {
			fmt.Println("No problems found.")
		}
		return err
	case "export":
		paths, err := project.Export(ctx, dir, project.Targets()...)
		for _, path := range paths {
			fmt.Println(path)
		}
		return err
	}
	return errors.New(usage)
}

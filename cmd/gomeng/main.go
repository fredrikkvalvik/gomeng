// Gomeng does things with the folder of a game from the command line:
//
//	gomeng new <folder>      makes a small game in a new folder, with its name
//	gomeng check [folder]    looks for files that the game names but does not have
//	gomeng export [folder]   makes releases for Linux, Windows and this computer
//
// Without a folder, check and export take the one that you are in.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/fredrikkvalvik/gomeng/project"
)

const usage = `usage:
  gomeng new <folder>      make a small game in a new folder, with its name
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
	case "new":
		if len(args) == 1 {
			return errors.New(usage)
		}
		if err := project.New(ctx, dir, filepath.Base(dir)); err != nil {
			return err
		}
		fmt.Println("The game is in " + dir)
		return nil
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

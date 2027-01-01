// Gomeng makes, edits, plays and tests games from the command line. The editor is a part of it.
// Start it without anything to see its commands.
//
// This package has only the commands and what they say. The work is in project and in the
// packages of the editor.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/project"
)

func main() {
	if newProgram().Execute() != nil {
		os.Exit(1) // Cobra has said why
	}
}

// newProgram returns the command gomeng with those below it.
func newProgram() *cobra.Command {
	cobra.EnableCommandSorting = false // they are in the order one usually needs them
	program := &cobra.Command{
		Use:   "gomeng",
		Short: "Make games in Go",
		Example: `  gomeng new my-game
  cd my-game
  gomeng edit`,
		// What is wrong with a game has nothing to do with how the command is used. Cobra
		// looks at the arguments before this.
		PersistentPreRun: func(cmd *cobra.Command, _ []string) { cmd.SilenceUsage = true },
	}
	program.SetOut(os.Stdout) // without this, Cobra prints answers where errors go
	program.AddCommand(newCommand(), editCommand(), runCommand(), generateCommand(), testCommand(), checkCommand(), exportCommand(), updateCommand(), configCommand(), versionCommand())
	return program
}

// onGame makes a command about a game: the one in the folder that it gets, or the one that
// the user is in.
func onGame(name string, about cobra.Command, do func(cmd *cobra.Command, dir paths.OnDisk) error) *cobra.Command {
	about.Use = name + " [folder]"
	about.Args = cobra.MaximumNArgs(1)
	about.ValidArgsFunction = folders
	about.RunE = func(cmd *cobra.Command, args []string) error {
		dir, err := project.Find(folderIn(args))
		if err != nil {
			return err
		}
		return do(cmd, dir)
	}
	return &about
}

// folderIn returns the folder that the user has given to a command, or the one that they are in.
func folderIn(args []string) paths.OnDisk {
	if len(args) == 0 {
		return paths.Here
	}
	return paths.NewOnDisk(args[0])
}

// folders lets shells complete the name of a folder.
func folders(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return nil, cobra.ShellCompDirectiveFilterDirs
}

// interruptible returns a context that is done when the user presses Ctrl+C, so that what a
// command has started ends too.
func interruptible() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

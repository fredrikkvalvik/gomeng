package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/ui"
	"github.com/fredrikkvalvik/gomeng/project"
)

func newCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "new <folder>",
		Short:             "Make a small game in a new folder",
		Long:              "New makes a small game in a new folder, with its name. It gets the engine from GitHub.",
		Example:           "  gomeng new my-game",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: folders,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, stop := interruptible()
			defer stop()
			dir, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			cmd.Println("Getting the engine. The first time, this takes a moment.")
			note, err := project.New(ctx, dir, filepath.Base(dir))
			if err != nil {
				return err
			}
			if note != "" {
				cmd.Println(note)
			}
			cmd.Printf(`The game is in %s

What to do next:
  cd "%s"
  gomeng edit    opens the game in the editor
  gomeng run     plays it
`, dir, args[0])
			return nil
		},
	}
}

func editCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "edit [folder]",
		Short:             "Open a game in the editor",
		Long:              "Edit opens a game in the editor. When you are not in a game, it opens the last one that you had open.",
		Example:           "  gomeng edit\n  gomeng edit examples/waves",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: folders,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := project.Find(append(args, ".")[0])
			if errors.Is(err, project.ErrNoGame) && len(args) == 0 {
				folders, err := session.UserFolders()
				if err != nil {
					return err
				}
				if dir = folders.LastGame(); dir != "" {
					cmd.Println("There is no game here. Opening the last one, " + dir)
				}
			} else if err != nil {
				return err
			}
			if dir != "" {
				if err := project.Fits(cmd.Context(), dir); err != nil {
					return err
				}
			}
			return ui.Run(dir)
		},
	}
}

// generateCommand has a command below it for each kind of file that it can make in a game.
func generateCommand() *cobra.Command {
	generate := &cobra.Command{
		Use:     "generate",
		Aliases: []string{"gen"},
		Short:   "Make files in a game, such as a script",
		Long:    "Generate makes files in the game that you are in, for you to go on with. It never writes over a file.",
		Example: "  gomeng generate script Bird",
		Args:    cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	generate.AddCommand(generateScriptCommand())
	return generate
}

func generateScriptCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "script <name>",
		Short:             "Make a script",
		Long:              "Script makes a file with a new script in the folder scripts of the game. With a folder in front of the name, the script goes in a package of its own there, which the package scripts then imports.",
		Example:           "  gomeng generate script Bird\n  gomeng generate script enemies/Boss",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := project.Find(".")
			if err != nil {
				return err
			}
			ctx, stop := interruptible()
			defer stop()
			made, err := project.NewScript(ctx, dir, args[0])
			if err != nil {
				return err
			}
			cmd.Println("The script is in " + made.Path)
			if made.Note != "" {
				cmd.Println(made.Note)
				return nil
			}
			cmd.Println("In the editor, it is under Add component.")
			return nil
		},
	}
}

func runCommand() *cobra.Command {
	return onGame("run", cobra.Command{
		Short:   "Play a game",
		Long:    "Run plays a game without the editor. When you save a script, the game goes on with the new one. Ctrl+C ends it.",
		Example: "  gomeng run",
	}, func(cmd *cobra.Command, dir string) error {
		ctx, stop := interruptible()
		defer stop()
		return project.Run(ctx, dir, cmd.OutOrStdout(), cmd.ErrOrStderr())
	})
}

func testCommand() *cobra.Command {
	return onGame("test", cobra.Command{
		Short:   "Run the tests of a game",
		Long:    "Test runs the tests of a game twice: with the scripts built in, as players have them, and with scripts that reload, as in the editor.",
		Example: "  gomeng test",
	}, func(cmd *cobra.Command, dir string) error {
		ctx, stop := interruptible()
		defer stop()
		return project.Test(ctx, dir, cmd.OutOrStdout())
	})
}

func checkCommand() *cobra.Command {
	return onGame("check", cobra.Command{
		Short:   "Look for files that a game names but does not have",
		Long:    "Check looks for files that a game names but does not have, such as an image with another name than in the scene.",
		Example: "  gomeng check",
	}, func(cmd *cobra.Command, dir string) error {
		ctx, stop := interruptible()
		defer stop()
		problems, err := project.Check(ctx, dir)
		if err != nil {
			return err
		}
		if len(problems) > 0 {
			return project.ProblemsError(problems)
		}
		cmd.Println("No problems found.")
		return nil
	})
}

func exportCommand() *cobra.Command {
	return onGame("export", cobra.Command{
		Short:   "Make files to give to players",
		Long:    "Export makes a file for each kind of computer that a player can start: Linux, Windows and the one you are on. They go in the folder build of the game.",
		Example: "  gomeng export",
	}, func(cmd *cobra.Command, dir string) error {
		ctx, stop := interruptible()
		defer stop()
		paths, err := project.Export(ctx, dir, project.Targets()...)
		for _, path := range paths {
			cmd.Println(path)
		}
		return err
	})
}

func updateCommand() *cobra.Command {
	return onGame("update", cobra.Command{
		Short:   "Give a game the engine that fits this program",
		Long:    "Update gives a game the engine that fits this program. It never takes an older one. To update the program itself, install it again.",
		Example: "  gomeng update",
	}, func(cmd *cobra.Command, dir string) error {
		ctx, stop := interruptible()
		defer stop()
		done, err := project.Update(ctx, dir)
		if err != nil {
			return err
		}
		for _, note := range done.Notes {
			cmd.Println(note)
		}
		if done.Now == done.Before {
			cmd.Printf("%s has that engine already: %s\n", filepath.Base(dir), done.Now)
			return nil
		}
		cmd.Printf("%s had the engine %s, and has %s now.\nTo see if everything still works: gomeng test\n", filepath.Base(dir), done.Before, done.Now)
		return nil
	})
}

func configCommand() *cobra.Command {
	config := &cobra.Command{
		Use:   "config",
		Short: "Show every setting, and which file it is from",
		Long: `Config shows every setting of the editor with its value, and the file that says so.
In a game, the settings of that game count too.`,
		Example: "  gomeng config\n  gomeng config edit",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			folders, err := session.UserFolders()
			if err != nil {
				return err
			}
			dir, err := project.Find(".")
			if errors.Is(err, project.ErrNoGame) {
				dir = ""
			} else if err != nil {
				return err
			}
			settings := folders.SettingsOf(dir)
			if dir != "" {
				cmd.Println("The game in " + dir + "\n")
			}
			table := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(table, "SETTING\tVALUE\tFROM\tWHAT IT IS")
			for _, s := range settings.All() {
				from := cmp.Or(s.From, "start value")
				if inGame, ok := strings.CutPrefix(from, dir+string(filepath.Separator)); ok && dir != "" {
					from = inGame
				}
				value := []rune(s.Value)
				if len(value) > 40 { // it would push the other columns out of sight, and its file has it all
					value = append(value[:39], '…')
				}
				fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", s.Name, string(value), from, s.About)
			}
			if err := table.Flush(); err != nil {
				return err
			}
			for _, problem := range settings.Problems() {
				cmd.PrintErrln("\n" + problem.Error())
			}
			return nil
		},
	}
	config.AddCommand(&cobra.Command{
		Use:     "path",
		Short:   "Show where your own settings are",
		Long:    "Path shows the file with your own settings, which count for every game. It need not be there yet.",
		Example: "  gomeng config path",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			folders, err := session.UserFolders()
			if err == nil {
				cmd.Println(folders.ConfigFile())
			}
			return err
		},
	}, &cobra.Command{
		Use:   "edit",
		Short: "Open your own settings",
		Long: `Edit opens the file with your own settings, which count for every game. It takes the editor
that VISUAL or EDITOR names, or else the command that opens code in Gomeng.`,
		Example: "  gomeng config edit",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			folders, err := session.UserFolders()
			if err != nil {
				return err
			}
			open, err := folders.EditConfig(os.Getenv)
			if err != nil {
				return err
			}
			open.Stdin, open.Stdout, open.Stderr = os.Stdin, os.Stdout, os.Stderr
			if err := open.Run(); err != nil {
				return fmt.Errorf("open your settings: %w", err)
			}
			return nil
		},
	})
	return config
}

func versionCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "version",
		Short:   "Show the version of this program, and of the engine of the game you are in",
		Example: "  gomeng version",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			version := project.Program()
			if version == "" {
				version = "unknown, because it was not installed"
			}
			cmd.Println("This program: " + version)
			dir, err := project.Find(".")
			if errors.Is(err, project.ErrNoGame) {
				return nil
			}
			if err != nil {
				return err
			}
			ctx, stop := interruptible()
			defer stop()
			engine, err := project.EngineOf(ctx, dir)
			if err != nil {
				return err
			}
			cmd.Printf("The engine of %s: %s\n", filepath.Base(dir), engine)
			return project.Fits(ctx, dir)
		},
	}
}

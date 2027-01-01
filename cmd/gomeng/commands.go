package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/editor/ui"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/project"
)

func newCommand() *cobra.Command {
	var example string
	command := &cobra.Command{
		Use:               "new <folder>",
		Short:             "Make a game",
		Example:           "  gomeng new my-game\n  gomeng new my-game --example bird",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: folders,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, stop := interruptible()
			defer stop()
			dir, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			note, err := project.NewFrom(ctx, paths.NewOnDisk(dir), filepath.Base(dir), example)
			if err != nil {
				return err
			}
			if note != "" {
				cmd.Println(note)
			}
			cmd.Printf("Created %s\n", args[0])
			return nil
		},
	}
	command.Flags().StringVar(&example, "example", "", "Copy the example with this `name`")
	return command
}

func editCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "edit [folder]",
		Short:             "Open the editor",
		Long:              "Open a game in the editor. Outside of a game, this is the last one.",
		Example:           "  gomeng edit\n  gomeng edit examples/bird",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: folders,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := project.Find(folderIn(args))
			if errors.Is(err, project.ErrNoGame) && len(args) == 0 {
				folders, err := settings.UserFolders(session.CodeCommand)
				if err != nil {
					return err
				}
				if dir = session.LastGame(folders); dir.IsSet() {
					cmd.Println("Opening", dir)
				}
			} else if err != nil {
				return err
			}
			if dir.IsSet() {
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
		Short:   "Make files in a game",
		Long:    "Make files in a game.",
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
		Example:           "  gomeng generate script Bird\n  gomeng generate script enemies/Boss",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := project.Find(paths.Here)
			if err != nil {
				return err
			}
			ctx, stop := interruptible()
			defer stop()
			made, err := project.NewScript(ctx, dir, args[0])
			if err != nil {
				return err
			}
			cmd.Println("Created", made.Path.From(dir))
			if made.Note != "" {
				cmd.Println(made.Note)
			}
			return nil
		},
	}
}

func runCommand() *cobra.Command {
	return onGame("run", cobra.Command{
		Short:   "Play a game",
		Example: "  gomeng run",
	}, func(cmd *cobra.Command, dir paths.OnDisk) error {
		ctx, stop := interruptible()
		defer stop()
		return project.Run(ctx, dir, cmd.OutOrStdout(), cmd.ErrOrStderr())
	})
}

func testCommand() *cobra.Command {
	return onGame("test", cobra.Command{
		Short:   "Test a game",
		Long:    "Run the tests of a game, with scripts built in and with scripts that reload.",
		Example: "  gomeng test",
	}, func(cmd *cobra.Command, dir paths.OnDisk) error {
		ctx, stop := interruptible()
		defer stop()
		return project.Test(ctx, dir, cmd.OutOrStdout())
	})
}

func checkCommand() *cobra.Command {
	return onGame("check", cobra.Command{
		Short:   "Look for missing files, and for fields that refer to nothing",
		Example: "  gomeng check",
	}, func(cmd *cobra.Command, dir paths.OnDisk) error {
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
		Short:   "Make files for players",
		Long:    "Make files for Linux, Windows and this computer, in the folder build.",
		Example: "  gomeng export",
	}, func(cmd *cobra.Command, dir paths.OnDisk) error {
		ctx, stop := interruptible()
		defer stop()
		releases, err := project.Export(ctx, dir, project.Targets()...)
		for _, release := range releases {
			cmd.Println(release)
		}
		return err
	})
}

func updateCommand() *cobra.Command {
	return onGame("update", cobra.Command{
		Short:   "Update the engine of a game",
		Example: "  gomeng update",
	}, func(cmd *cobra.Command, dir paths.OnDisk) error {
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
			cmd.Printf("%s is up to date (%s)\n", dir.Base(), project.Short(done.Now))
			return nil
		}
		cmd.Printf("%s: %s → %s\n", dir.Base(), project.Short(done.Before), project.Short(done.Now))
		return nil
	})
}

func configCommand() *cobra.Command {
	config := &cobra.Command{
		Use:     "config",
		Short:   "Show the settings",
		Example: "  gomeng config\n  gomeng config edit",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			folders, err := settings.UserFolders(session.CodeCommand)
			if err != nil {
				return err
			}
			dir, err := project.Find(paths.Here)
			if errors.Is(err, project.ErrNoGame) {
				dir = paths.Nowhere
			} else if err != nil {
				return err
			}
			settings := folders.SettingsOf(dir)
			if dir.IsSet() {
				cmd.Printf("The game in %s\n\n", dir)
			}
			table := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(table, "SETTING\tVALUE\tFROM\tWHAT IT IS")
			for _, s := range settings.All(ui.AllSettings) {
				from := cmp.Or(string(s.From.From(dir)), "start value")
				value := []rune(s.Value)
				if len(value) > 40 { // it would push the other columns out of sight, and its file has it all
					value = append(value[:39], '…')
				}
				fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", s.Name, string(value), from, s.About)
			}
			if err := table.Flush(); err != nil {
				return err
			}
			for _, problem := range settings.Problems(ui.AllSettings) {
				cmd.PrintErrln("\n" + problem.Error())
			}
			return nil
		},
	}
	config.AddCommand(&cobra.Command{
		Use:     "path",
		Short:   "Show where your own settings are",
		Example: "  gomeng config path",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			folders, err := settings.UserFolders(session.CodeCommand)
			if err == nil {
				cmd.Println(folders.ConfigFile())
			}
			return err
		},
	}, &cobra.Command{
		Use:     "edit",
		Short:   "Open your own settings",
		Long:    "Open your own settings with VISUAL, EDITOR or code_command.",
		Example: "  gomeng config edit",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			folders, err := settings.UserFolders(session.CodeCommand)
			if err != nil {
				return err
			}
			open, err := session.EditConfig(folders, os.Getenv)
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
		Short:   "Show the versions of gomeng and the game",
		Example: "  gomeng version",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			version := project.Program()
			if version == "" {
				version = "unknown"
			}
			cmd.Println("gomeng " + version)
			dir, err := project.Find(paths.Here)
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
			cmd.Printf("%s %s\n", dir.Base(), engine)
			return project.Fits(ctx, dir)
		},
	}
}

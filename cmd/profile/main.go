// Profile measures how much of the processor the editor takes, next to the targets of
// docs/plans/066-a-light-editor.md. It is for people who work on the editor: mise run profile.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"syscall"
	"time"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/editor/ui"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// folderEnv is set for the process that has the editor: the folder with all that it uses. The
// first process only makes that and removes it, also if the editor crashes.
const folderEnv = "GOMENG_PROFILE"

// What is in that folder.
const gameFolder, settingsFolder, stateFolder paths.OnDisk = "game", "settings", "state"

const goMod, goSum paths.OnDisk = "go.mod", "go.sum"

const (
	gameDir = "cmd/profile/testdata/game"
	// endsWithin is how long the editor has to close by itself.
	endsWithin = 5 * time.Second
)

func main() {
	details := flag.Bool("details", false, "also show which functions of the editor take the time")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "mise run profile [%s] [--details]\nLeave the windows in view, and the computer alone, until it is done.\n", names())
	}
	flag.Parse()
	chosen, err := choose(flag.Arg(0))
	if err == nil {
		if folder := os.Getenv(folderEnv); folder != "" {
			err = profile(paths.NewOnDisk(folder), chosen, *details)
		} else {
			err = inFolder()
		}
	}
	if err == nil {
		return
	}
	if ended := new(exec.ExitError); !errors.As(err, &ended) || !ended.Exited() { // or else the editor has said why
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(1)
}

// inFolder runs this program again, in a new folder with a game.
func inFolder() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	folder, err := os.MkdirTemp("", "gomeng-profile-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder)
	if err := copyGame(paths.NewOnDisk(folder).Join(gameFolder)); err != nil {
		return fmt.Errorf("copy the game: %w", err)
	}
	program, err := os.Executable()
	if err != nil {
		return err
	}
	editor := exec.CommandContext(ctx, program, os.Args[1:]...)
	editor.Env = append(os.Environ(), folderEnv+"="+folder)
	editor.Stdout, editor.Stderr = os.Stdout, os.Stderr
	editor.Cancel = func() error { return editor.Process.Signal(os.Interrupt) }
	editor.WaitDelay = endsWithin
	err = editor.Run()
	if ctx.Err() != nil {
		return errors.New("stopped")
	}
	return err
}

// copyGame makes a game of its own module, which has the engine in the current folder.
func copyGame(dir paths.OnDisk) error {
	engine, err := os.Getwd()
	if err != nil {
		return err
	}
	module, err := os.ReadFile(string(goMod))
	if err != nil {
		return err
	}
	sums, err := os.ReadFile(string(goSum))
	if err != nil {
		return err
	}
	if err := os.CopyFS(string(dir), os.DirFS(gameDir)); err != nil {
		return err
	}
	const name = "github.com/fredrikkvalvik/gomeng"
	module = regexp.MustCompile(`(?m)^module .*$`).ReplaceAll(module, []byte("module game"))
	module = fmt.Appendf(module, "\nrequire %s v0.0.0\n\nreplace %s => %s\n", name, name, engine)
	return errors.Join(os.WriteFile(string(dir.Join(goMod)), module, 0o644), os.WriteFile(string(dir.Join(goSum)), sums, 0o644))
}

// profile opens the editor and measures some situations in it.
func profile(folder paths.OnDisk, chosen []situation, details bool) error {
	p := &profiler{details: details}
	p.driver = &ui.Driver{
		Folders: settings.Folders{Settings: folder.Join(settingsFolder), State: folder.Join(stateFolder)},
		Drive:   func(w *ui.Window) error { return p.measure(w, chosen) },
		Frame:   func() { p.frames.Add(1) },
	}
	return p.driver.Run(folder.Join(gameFolder))
}

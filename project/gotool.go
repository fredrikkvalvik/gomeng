package project

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// devTag selects a build whose scripts reload.
const devTag = "dev"

// goTool returns a command of Go in the folder of a game.
func goTool(ctx context.Context, dir paths.OnDisk, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = string(dir)
	// Nothing in the engine needs a C compiler, and with one, the first build takes longer.
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	return cmd
}

func runGo(ctx context.Context, dir paths.OnDisk, args ...string) error {
	_, err := askGo(ctx, dir, args...)
	return err
}

// askGo returns what Go answers.
func askGo(ctx context.Context, dir paths.OnDisk, args ...string) (string, error) {
	out, err := goTool(ctx, dir, args...).Output()
	return string(bytes.TrimSpace(out)), explain(err)
}

// explain returns what a program has written about its error, which says more than the
// exit status.
func explain(err error) error {
	if errors.Is(err, exec.ErrNotFound) {
		return errors.New("go is not in PATH: https://go.dev/dl")
	}
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		if said := bytes.TrimSpace(exit.Stderr); len(said) > 0 {
			return errors.New(string(said))
		}
	}
	return err
}

// gameProgram is what a program is called that Build makes for a moment.
const gameProgram paths.OnDisk = "game"

// windowsEnding is what the name of a program ends with on Windows, or that would not start it.
const windowsEnding paths.OnDisk = ".exe"

// Build makes a program of the game in a folder, whose scripts reload. On Windows its name gets an
// ending, so it returns the path.
func Build(ctx context.Context, dir, to paths.OnDisk) (program paths.OnDisk, err error) {
	program = to
	if runtime.GOOS == "windows" {
		program += windowsEnding
	}
	return program, runGo(ctx, dir, "build", "-tags", devTag, "-o", string(program), ".")
}

package project

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// devTag selects a build whose scripts reload.
const devTag = "dev"

// goTool returns a command of Go in the folder of a game.
func goTool(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	// Nothing in the engine needs a C compiler, and with one, the first build takes longer.
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	return cmd
}

func runGo(ctx context.Context, dir string, args ...string) error {
	_, err := askGo(ctx, dir, args...)
	return err
}

// askGo returns what Go answers.
func askGo(ctx context.Context, dir string, args ...string) (string, error) {
	out, err := goTool(ctx, dir, args...).Output()
	return string(bytes.TrimSpace(out)), explain(err)
}

// explain returns what a program has written about its error, which says more than the
// exit status.
func explain(err error) error {
	if errors.Is(err, exec.ErrNotFound) {
		return errors.New("the program go was not found: install Go from https://go.dev/dl, or add its folder bin to your PATH, and open a new terminal")
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if said := bytes.TrimSpace(exit.Stderr); len(said) > 0 {
			return errors.New(string(said))
		}
	}
	return err
}

// Build makes a program of the game in a folder, whose scripts reload. It returns the path
// of the program, which is in another folder and has the given name.
func Build(ctx context.Context, dir, in, name string) (program string, err error) {
	program = filepath.Join(in, name)
	if runtime.GOOS == "windows" {
		program += ".exe" // or Windows would not start it
	}
	return program, runGo(ctx, dir, "build", "-tags", devTag, "-o", program, ".")
}

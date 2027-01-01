package project

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Run plays the game in a folder, whose scripts reload, until it ends or ctx is done. The
// game writes to out and problems.
//
// It builds the game first, because go run leaves the game behind when somebody ends only
// go itself.
func Run(ctx context.Context, dir paths.OnDisk, out, problems io.Writer) error {
	temporary, err := os.MkdirTemp("", "gomeng-run-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temporary)
	program, err := Build(ctx, dir, paths.NewOnDisk(temporary).Join(gameProgram))
	if err == nil {
		err = play(ctx, dir, program, out, problems)
	} else {
		err = errors.Join(err, Fits(ctx, dir))
	}
	if ctx.Err() != nil {
		return nil // whoever ended it knows
	}
	return err
}

// endsWithin is how long a game has to end by itself.
const endsWithin = 3 * time.Second

func play(ctx context.Context, dir, program paths.OnDisk, out, problems io.Writer) error {
	game := exec.CommandContext(ctx, string(program))
	game.Dir, game.Stdout, game.Stderr = string(dir), out, problems
	game.Cancel = func() error {
		if game.Process.Signal(os.Interrupt) == nil {
			return nil
		}
		return game.Process.Kill() // Windows has no such signal
	}
	game.WaitDelay = endsWithin
	if err := game.Run(); err != nil {
		return fmt.Errorf("the game ended: %w", err)
	}
	return nil
}

// Test runs the tests of the game in a folder with its scripts built in, as players have
// them, and with interpreted ones, as in the editor. What Go says goes to out.
func Test(ctx context.Context, dir paths.OnDisk, out io.Writer) error {
	failed := false
	for _, mode := range []struct {
		title string
		flags []string
	}{
		{"With the scripts built in:", nil},
		{"With scripts that reload:", []string{"-tags", devTag}},
	} {
		fmt.Fprintln(out, mode.title)
		test := goTool(ctx, dir, append(append([]string{"test"}, mode.flags...), "./...")...)
		test.Stdout, test.Stderr = out, out
		err := test.Run()
		if exit := (*exec.ExitError)(nil); err != nil && !errors.As(err, &exit) {
			return explain(err)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		failed = failed || err != nil
	}
	if failed {
		return errors.Join(errors.New("the tests failed"), Fits(ctx, dir))
	}
	return nil
}

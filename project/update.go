package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"golang.org/x/mod/semver"
)

// Updated is what Update has done.
type Updated struct {
	Before, Now string   // the versions of the engine
	Notes       []string // what the user has to know or do
}

// Update gives the game in a folder the engine that fits this program. It never takes an
// older one. If something fails, the game is as before.
func Update(ctx context.Context, dir string) (Updated, error) {
	return update(ctx, dir, Program())
}

// update is Update for a program with a version.
func update(ctx context.Context, dir, program string) (done Updated, err error) {
	name := filepath.Base(dir)
	e, err := EngineOf(ctx, dir)
	switch {
	case err != nil:
		return done, err
	case e.own:
		return done, fmt.Errorf("%s is in the folder of the engine, and always has the engine from there", name)
	case e.Version == "":
		return done, fmt.Errorf("the go.mod of %s replaces the engine with the one %s. To take that out, run go mod edit -dropreplace=%s", name, e, engineModule)
	}
	version, note, err := fitting(ctx, dir, program)
	if err != nil {
		return done, fmt.Errorf("find the engine for this program: %w", err)
	}
	if semver.Compare(e.Version, version) > 0 {
		return done, fmt.Errorf("%s has a newer engine than this program: %s, and here %s. To update the program, run %s", name, e.Version, version, installCommand)
	}
	done = Updated{Before: e.Version, Now: version}
	if note != "" {
		done.Notes = append(done.Notes, note)
	}

	restore, err := remember(filepath.Join(dir, "go.mod"), filepath.Join(dir, "go.sum"))
	if err != nil {
		return done, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(fmt.Errorf("update %s: %w", name, err), restore())
		}
	}()
	for _, args := range [][]string{
		// Older games have the program as a tool of their own. It is no part of a game now,
		// and Go refuses to tidy up while this line is there.
		{"mod", "edit", "-droptool=" + engineModule + "/cmd/gomeng"},
		{"get", engineModule + "@" + version},
		{"mod", "tidy"},
	} {
		if err := runGo(ctx, dir, args...); err != nil {
			return done, err
		}
	}
	if tasks, err := os.ReadFile(filepath.Join(dir, "mise.toml")); err == nil && bytes.Contains(tasks, []byte("go tool gomeng")) {
		done.Notes = append(done.Notes, "The mise.toml of the game runs go tool gomeng, which is gone. Write gomeng there instead.")
	}
	return done, nil
}

// remember returns what puts files back as they are now.
func remember(paths ...string) (restore func() error, err error) {
	files := map[string][]byte{}
	for _, path := range paths {
		text, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if err == nil {
			files[path] = text
		}
	}
	return func() (err error) {
		for path, text := range files {
			err = errors.Join(err, os.WriteFile(path, text, 0o644))
		}
		return err
	}, nil
}

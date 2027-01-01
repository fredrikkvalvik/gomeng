package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"golang.org/x/mod/semver"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Files that every game has in its folder for the tools.
const goMod, goSum, miseFile, ignoreFile paths.InGame = "go.mod", "go.sum", "mise.toml", ".gitignore"

// Updated is what Update has done.
type Updated struct {
	Before, Now string   // the versions of the engine
	Notes       []string // what the user has to know or do
}

// Update gives the game in a folder the engine that fits this program. It never takes an
// older one. If something fails, the game is as before.
func Update(ctx context.Context, dir paths.OnDisk) (Updated, error) {
	return update(ctx, dir, Program())
}

// update is Update for a program with a version.
func update(ctx context.Context, dir paths.OnDisk, program string) (done Updated, err error) {
	name := dir.Base()
	e, err := EngineOf(ctx, dir)
	switch {
	case err != nil:
		return done, err
	case e.own:
		return done, fmt.Errorf("%s uses the engine in the same folder", name)
	case e.Version == "":
		return done, fmt.Errorf("go.mod of %s replaces the engine with the one %s", name, e)
	}
	version, note, err := fitting(ctx, dir, program)
	if err != nil {
		return done, fmt.Errorf("find the engine for this program: %w", err)
	}
	if semver.Compare(e.Version, version) > 0 {
		return done, fmt.Errorf("%s has an engine that is newer than this gomeng. Run: %s", name, installCommand)
	}
	done = Updated{Before: e.Version, Now: version}
	if note != "" {
		done.Notes = append(done.Notes, note)
	}

	restore, err := remember(goMod.OnDisk(dir), goSum.OnDisk(dir))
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
	if moved, err := moveSettings(dir); err != nil {
		return done, err
	} else if moved {
		done.Notes = append(done.Notes, fmt.Sprintf("The settings of the game are in %s now.", api.SettingsTable))
	}
	if err := HasSettings(dir); err != nil {
		done.Notes = append(done.Notes, err.Error())
	}
	if tasks, err := os.ReadFile(string(miseFile.OnDisk(dir))); err == nil && bytes.Contains(tasks, []byte("go tool gomeng")) {
		done.Notes = append(done.Notes, string(miseFile)+": change \"go tool gomeng\" to \"gomeng\"")
	}
	return done, nil
}

// remember returns what puts files back as they are now.
func remember(all ...paths.OnDisk) (restore func() error, err error) {
	files := map[paths.OnDisk][]byte{}
	for _, path := range all {
		text, err := os.ReadFile(string(path))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if err == nil {
			files[path] = text
		}
	}
	return func() (err error) {
		for path, text := range files {
			err = errors.Join(err, os.WriteFile(string(path), text, 0o644))
		}
		return err
	}, nil
}

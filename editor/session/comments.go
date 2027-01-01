package session

import (
	"context"
	"log/slog"
	"maps"
	"reflect"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/project"
)

// This file reads what the comments in the code say about components, scripts and fields, for
// View.Comments. A game tells its types each time that its scripts have loaded, and then the
// comments can be new as well.

// packagesOf returns the packages that have the types of a game, sorted.
func packagesOf(types api.Types) []string {
	packages := map[string]bool{}
	note := func(in string) {
		if path := project.PackageOf(in); path != "" {
			packages[path] = true
		}
	}
	for _, name := range scene.EngineTypes().Names() {
		note(scene.EngineTypes().In(name))
	}
	for _, s := range types.Structs {
		for _, f := range s.Fields {
			note(f.In)
		}
	}
	for _, s := range types.Scripts {
		note(s.In)
	}
	for _, c := range types.Components {
		note(c.In)
	}
	return slices.Sorted(maps.Keys(packages))
}

// followComments reads the comments again after each signal that the game has told its types. It
// does not hold up the game or the window: the fields are there before what is said about them.
func (s *Session) followComments(ctx context.Context) {
	var of *game
	var packages []string
	var folders map[string]paths.OnDisk
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.typesCame:
		}
		s.mu.Lock()
		now, types := s.game, s.data.types
		s.mu.Unlock()
		// Only a new game can have its packages in other folders.
		if needed := packagesOf(*types); now != of || !slices.Equal(needed, packages) {
			found, err := s.launcher.Folders(ctx, needed)
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				slog.Warn("the comments in the code were not found", "error", err)
				continue
			}
			of, packages, folders = now, needed, found
		}
		comments := project.ReadComments(folders)
		s.mu.Lock()
		same := reflect.DeepEqual(comments, s.comments)
		s.mu.Unlock()
		if !same {
			s.update(func() { s.comments = comments })
		}
	}
}

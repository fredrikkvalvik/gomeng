package project

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"runtime/debug"
	"strings"
)

// Engine is the one that a game uses.
type Engine struct {
	Version string // as Go writes it; empty if the game does not get it by a version
	From    string // where it is instead, usually a folder on this computer
	folder  string // with its code
	own     bool   // the game is in the same module, as the examples are
}

func (e Engine) String() string { return cmp.Or(e.Version, "from "+e.From) }

// EngineOf returns the engine of the game in a folder.
func EngineOf(ctx context.Context, dir string) (Engine, error) {
	// This package is part of every engine. Asking for it also gets an engine that is not on
	// this computer yet.
	const part = "/protocol"
	out, err := askGo(ctx, dir, "list", "-json=Dir,Module", engineModule+part)
	var found struct {
		Dir    string
		Module struct {
			Version, Dir string
			Main         bool
			Replace      *struct{ Path, Version, Dir string }
		}
	}
	if err == nil {
		err = json.Unmarshal([]byte(out), &found)
	}
	if err != nil {
		return Engine{}, fmt.Errorf("find the engine of the game: %w", err)
	}
	e := Engine{Version: found.Module.Version, folder: found.Module.Dir, own: found.Module.Main}
	if e.own {
		e.Version, e.From = "", e.folder
	}
	if other := found.Module.Replace; other != nil {
		e.Version, e.From = "", cmp.Or(other.Dir, other.Path)
		if other.Version != "" {
			e.From = other.Path + " " + other.Version
		}
	}
	return e, nil
}

// changed is what Go adds to the version of a program made from code with changes that are
// in no commit.
const changed = "+dirty"

// Program returns the version of the program that runs, which has the engine of the same
// one. Go knows none for what go run starts.
func Program() string {
	if info, ok := debug.ReadBuildInfo(); ok && strings.HasPrefix(info.Main.Version, "v") {
		return info.Main.Version
	}
	return ""
}

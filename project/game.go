package project

import (
	"errors"
	"fmt"
	"go/build"
	"os"
	"path/filepath"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// ErrNoGame means that Find has found nothing.
var ErrNoGame = errors.New("there is no Gomeng game here")

// Find returns the folder of the game that a folder is in: upwards from there, the first
// one that Is a game.
func Find(from paths.OnDisk) (paths.OnDisk, error) {
	whole, err := filepath.Abs(string(from))
	if err != nil {
		return paths.Nowhere, err
	}
	from = paths.NewOnDisk(whole)
	if err := isFolder(from); err != nil {
		return paths.Nowhere, err
	}
	for dir := from; ; dir = dir.Folder() {
		if Is(dir) == nil {
			return dir, nil
		}
		if dir == dir.Folder() {
			return paths.Nowhere, fmt.Errorf("%w: %s", ErrNoGame, from)
		}
	}
}

// Is says why a folder is not a game, if it is not. Code that does not compile is fine.
func Is(dir paths.OnDisk) error {
	if err := isFolder(dir); err != nil {
		return err
	}
	if code := packageIn(dir); code.Name != "main" || !slices.Contains(code.Imports, engineModule+"/engine") {
		return fmt.Errorf("%s is not a Gomeng game: it needs a main.go that imports %s", dir, engineModule+"/engine")
	}
	return nil
}

// packageIn returns what could be read of the package in a folder. Its name is empty if there
// is none.
func packageIn(dir paths.OnDisk) *build.Package {
	from := build.Default
	from.BuildTags = append(slices.Clone(from.BuildTags), devTag)
	code, _ := from.ImportDir(string(dir), 0)
	return code
}

func isFolder(dir paths.OnDisk) error {
	info, err := os.Stat(string(dir))
	if err == nil && !info.IsDir() {
		err = fmt.Errorf("%s is not a folder", dir)
	}
	return err
}

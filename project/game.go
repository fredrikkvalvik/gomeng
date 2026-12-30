package project

import (
	"errors"
	"fmt"
	"go/build"
	"os"
	"path/filepath"
	"slices"
)

// ErrNoGame means that Find has found nothing.
var ErrNoGame = errors.New("there is no Gomeng game here")

// Find returns the folder of the game that a folder is in: upwards from there, the first
// one that Is a game.
func Find(from string) (string, error) {
	from, err := filepath.Abs(from)
	if err != nil {
		return "", err
	}
	if err := isFolder(from); err != nil {
		return "", err
	}
	for dir := from; ; dir = filepath.Dir(dir) {
		if Is(dir) == nil {
			return dir, nil
		}
		if dir == filepath.Dir(dir) {
			return "", fmt.Errorf("%w: neither %s nor a folder above it has a main.go that imports %s", ErrNoGame, from, engineModule+"/engine")
		}
	}
}

// Is says why a folder is not a game, if it is not. Code that does not compile is fine.
func Is(dir string) error {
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
func packageIn(dir string) *build.Package {
	from := build.Default
	from.BuildTags = append(slices.Clone(from.BuildTags), devTag)
	code, _ := from.ImportDir(dir, 0)
	return code
}

func isFolder(dir string) error {
	info, err := os.Stat(dir)
	if err == nil && !info.IsDir() {
		err = fmt.Errorf("%s is not a folder", dir)
	}
	return err
}

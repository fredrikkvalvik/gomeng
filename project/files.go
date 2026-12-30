package project

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
)

// inRelease are the settings of a game and the folders with its files. What is elsewhere is
// not in a release.
var inRelease = []string{api.SettingsTable, "assets", "data", "scenes", "templates"}

// otherFormats are the files that the engine reads and no field holds the path of; the
// last three belong to models. What has no format, such as the files of a drawing
// program, is not in a release.
var otherFormats = []string{".toml", ".bin", ".jpg", ".jpeg"}

func hasFormat(name string) bool {
	return filekind.Of(name) != "" || slices.Contains(otherFormats, strings.ToLower(path.Ext(name)))
}

// unnameable cannot be in the name of a file that Go packs.
const unnameable = "\"'`*<>?|\\:"

// filesOf returns the paths of the files that a game needs in a release, and those
// that cannot be in one.
func filesOf(game fs.FS) (files []string, problems []Problem, err error) {
	for _, folder := range inRelease {
		if _, err := fs.Stat(game, folder); err != nil {
			continue // not every game has all
		}
		err := fs.WalkDir(game, folder, func(name string, entry fs.DirEntry, err error) error {
			hidden := strings.HasPrefix(entry.Name(), ".")
			switch {
			case err != nil:
				return err
			case entry.IsDir() && hidden:
				return fs.SkipDir
			case entry.IsDir() || hidden || !hasFormat(name):
			case !entry.Type().IsRegular():
				problems = append(problems, Problem{File: name, Text: "is a link to another file, which a release cannot have"})
			case strings.ContainsAny(name, unnameable):
				problems = append(problems, Problem{File: name, Text: "has a character in its name that a release cannot have: " + unnameable})
			default:
				files = append(files, name)
			}
			return nil
		})
		if err != nil {
			return nil, nil, fmt.Errorf("find the files of the game: %w", err)
		}
	}
	return files, problems, nil
}

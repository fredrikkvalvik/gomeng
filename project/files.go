package project

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// inRelease are the settings of a game and the folders with its files. What is elsewhere is
// not in a release.
var inRelease = []paths.InGame{data.FileOf(api.SettingsTable), filekind.AssetDir, data.Dir, filekind.SceneDir, filekind.TemplateDir}

// otherFormats are the files that the engine reads and no field holds the path of; the
// last three belong to models. What has no format, such as the files of a drawing
// program, is not in a release.
var otherFormats = []string{".toml", ".bin", ".jpg", ".jpeg"}

func hasFormat(file paths.InGame) bool {
	return filekind.Of(file) != api.NoRef || slices.Contains(otherFormats, strings.ToLower(path.Ext(string(file))))
}

// unnameable cannot be in the name of a file that Go packs.
const unnameable = "\"'`*<>?|\\:"

// filesOf returns the files that a game needs in a release, and those that cannot be in one.
func filesOf(game fs.FS) (files []paths.InGame, problems []Problem, err error) {
	for _, folder := range inRelease {
		if _, err := fs.Stat(game, string(folder)); err != nil {
			continue // not every game has all
		}
		err := fs.WalkDir(game, string(folder), func(name string, entry fs.DirEntry, err error) error {
			file, hidden := paths.NewInGame(name), strings.HasPrefix(entry.Name(), ".")
			switch {
			case err != nil:
				return err
			case entry.IsDir() && hidden:
				return fs.SkipDir
			case entry.IsDir() || hidden || !hasFormat(file):
			case !entry.Type().IsRegular():
				problems = append(problems, Problem{File: file, Text: "is a link to another file, which a release cannot have"})
			case strings.ContainsAny(name, unnameable):
				problems = append(problems, Problem{File: file, Text: "has a character in its name that a release cannot have: " + unnameable})
			default:
				files = append(files, file)
			}
			return nil
		})
		if err != nil {
			return nil, nil, fmt.Errorf("find the files of the game: %w", err)
		}
	}
	return files, problems, nil
}

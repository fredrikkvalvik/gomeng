package session

import (
	"io/fs"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/modelfile"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// File is a file of the game that a field can hold the path of.
type File struct {
	Path paths.InGame
	Kind api.RefType
	// Animations are the names of those that a model has.
	Animations []string
}

// assets lists the files in filekind.AssetDir. Only the goroutine that follows files uses it.
type assets struct {
	dir    paths.OnDisk               // the game's
	times  map[paths.InGame]time.Time // see View.Changed; list makes it
	models modelfile.Known
}

// list returns the files there are, sorted by path. Images that belong to a model are left
// out, because they come with it. before is what there was, for when the directory cannot be
// read.
func (a *assets) list(before []File) (files []File) {
	game := os.DirFS(string(a.dir))
	var belong []paths.InGame
	times := map[paths.InGame]time.Time{}
	a.timeTemplates(game, times)
	err := fs.WalkDir(game, string(filekind.AssetDir), func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case strings.HasPrefix(entry.Name(), "."):
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		case entry.IsDir():
			return nil
		}
		info, err := fs.Stat(game, name)
		if err != nil || info.IsDir() {
			return nil //nolint:nilerr // it has just gone, or a link leads nowhere
		}
		path := paths.NewInGame(name)
		times[path] = info.ModTime()
		if filekind.Of(path) == api.NoRef {
			return nil // but it can be a part of a model
		}
		file := File{Path: path, Kind: filekind.Of(path)}
		if modelfile.IsModel(path) {
			model, _ := a.models.Of(game, path) // the game says what is wrong with one that is used
			file.Animations = model.Animations
			belong = append(belong, model.Files...)
		}
		files = append(files, file)
		return nil
	})
	if err != nil {
		if _, gone := os.Stat(string(filekind.AssetDir.OnDisk(a.dir))); os.IsNotExist(gone) {
			a.times = times
			return nil // not every game has files
		}
		return before // a moment without a directory is no news
	}
	a.times = times
	return slices.DeleteFunc(files, func(f File) bool { return slices.Contains(belong, f.Path) })
}

// timeTemplates finds out when the templates were last written.
func (a *assets) timeTemplates(game fs.FS, times map[paths.InGame]time.Time) {
	templates, _ := fs.Glob(game, string(filekind.Path(api.RefTemplate, api.NewRefName("*"))))
	for _, name := range templates {
		if info, err := fs.Stat(game, name); err == nil {
			times[paths.NewInGame(name)] = info.ModTime()
		}
	}
}

// followAssets updates the list when files come, change or go.
func (s *Session) followAssets(a *assets) {
	s.mu.Lock()
	before, known := s.files, s.times
	s.mu.Unlock()
	files := a.list(before)
	if !reflect.DeepEqual(files, before) || !maps.EqualFunc(a.times, known, time.Time.Equal) {
		times := a.times
		s.update(func() {
			s.files, s.times = files, times
			s.checkData()
		})
	}
}

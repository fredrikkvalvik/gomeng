package session

import (
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/modelfile"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// AssetDir is where a game has its images, models, sounds and fonts.
const AssetDir = "assets"

// File is a file of the game that a field can hold the path of.
type File struct {
	Path string // in the game's directory, with slashes on every system
	Kind string // such as api.RefImage
	// Animations are the names of those that a model has.
	Animations []string
}

// assets lists the files in AssetDir. Only the goroutine that follows files uses it.
type assets struct {
	dir    string               // the game's
	times  map[string]time.Time // see View.Changed; list makes it
	models modelfile.Known
}

// list returns the files there are, sorted by path. Images that belong to a model are left
// out, because they come with it. before is what there was, for when the directory cannot be
// read.
func (a *assets) list(before []File) (files []File) {
	game := os.DirFS(a.dir)
	var belong []string
	times := map[string]time.Time{}
	a.timeTemplates(game, times)
	err := fs.WalkDir(game, AssetDir, func(name string, entry fs.DirEntry, err error) error {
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
		times[name] = info.ModTime()
		if filekind.Of(name) == "" {
			return nil // but it can be a part of a model
		}
		file := File{Path: name, Kind: filekind.Of(name)}
		if modelfile.IsModel(name) {
			model, _ := a.models.Of(game, name) // the game says what is wrong with one that is used
			file.Animations = model.Animations
			for _, part := range model.Files {
				belong = append(belong, path.Join(path.Dir(name), part))
			}
		}
		files = append(files, file)
		return nil
	})
	if err != nil {
		if _, gone := os.Stat(filepath.Join(a.dir, AssetDir)); os.IsNotExist(gone) {
			a.times = times
			return nil // not every game has files
		}
		return before // a moment without a directory is no news
	}
	a.times = times
	return slices.DeleteFunc(files, func(f File) bool { return slices.Contains(belong, f.Path) })
}

// timeTemplates finds out when the templates were last written.
func (a *assets) timeTemplates(game fs.FS, times map[string]time.Time) {
	templates, _ := fs.Glob(game, path.Join(scene.TemplateDir, "*"+sceneExt))
	for _, name := range templates {
		if info, err := fs.Stat(game, name); err == nil {
			times[name] = info.ModTime()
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

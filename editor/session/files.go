package session

import (
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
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
}

// assets lists the files in AssetDir. Only the goroutine that follows files uses it.
type assets struct {
	dir   string                // the game's
	times map[string]time.Time  // see View.Changed; list makes it
	parts map[string]modelParts // by the path of a .gltf file
}

// modelParts is what a .gltf file needs beside it.
type modelParts struct {
	changed time.Time
	files   []string // paths like that of a File
}

// list returns the files there are, sorted by path. Images that belong to a .gltf file are
// left out, because they come with the model. before is what there was, for when the
// directory cannot be read.
func (a *assets) list(before []File) (files []File) {
	game := os.DirFS(a.dir)
	var belong []string
	parts, times := map[string]modelParts{}, map[string]time.Time{}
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
			return nil // it has just gone, or a link leads nowhere
		}
		times[name] = info.ModTime()
		if filekind.Of(name) == "" {
			return nil // but it can be a part of a model
		}
		files = append(files, File{Path: name, Kind: filekind.Of(name)})
		if strings.ToLower(path.Ext(name)) == ".gltf" {
			parts[name] = a.partsOf(game, name, info.ModTime())
			belong = append(belong, parts[name].files...)
		}
		return nil
	})
	if err != nil {
		if _, gone := os.Stat(filepath.Join(a.dir, AssetDir)); os.IsNotExist(gone) {
			a.times = times
			return nil // not every game has files
		}
		return before // a moment without a directory is no news
	}
	a.parts, a.times = parts, times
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

// partsOf reads a .gltf file, unless it is as it was the last time.
func (a *assets) partsOf(game fs.FS, name string, changed time.Time) modelParts {
	if known, ok := a.parts[name]; ok && known.changed.Equal(changed) {
		return known
	}
	m := modelParts{changed: changed}
	text, err := fs.ReadFile(game, name)
	if err != nil {
		return m
	}
	names, _ := modelfile.Named(text) // the game says what is wrong with a model that is used
	for _, part := range names {
		m.files = append(m.files, path.Join(path.Dir(name), part))
	}
	return m
}

// followAssets updates the list when files come, change or go.
func (s *Session) followAssets(a *assets) {
	s.mu.Lock()
	before, known := s.files, s.times
	s.mu.Unlock()
	files := a.list(before)
	if !slices.Equal(files, before) || !maps.EqualFunc(a.times, known, time.Time.Equal) {
		times := a.times
		s.update(func() {
			s.files, s.times = files, times
			s.checkData()
		})
	}
}

package session

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/modelfile"
)

// AssetDir is where a game has its images, models, sounds and fonts.
const AssetDir = "assets"

// File is a file of the game that a field can hold the path of.
type File struct {
	Path    string // in the game's directory, with slashes on every system
	Kind    string // such as api.FileImage
	Changed time.Time
}

// assets lists the files in AssetDir. Only the goroutine that follows files uses it.
type assets struct {
	dir   string                // the game's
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
	parts := map[string]modelParts{}
	err := fs.WalkDir(game, AssetDir, func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case strings.HasPrefix(entry.Name(), "."):
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		case entry.IsDir() || filekind.Of(name) == "":
			return nil
		}
		info, err := fs.Stat(game, name)
		if err != nil || info.IsDir() {
			return nil // it has just gone, or a link leads nowhere
		}
		files = append(files, File{Path: name, Kind: filekind.Of(name), Changed: info.ModTime()})
		if strings.ToLower(path.Ext(name)) == ".gltf" {
			parts[name] = a.partsOf(game, name, info.ModTime())
			belong = append(belong, parts[name].files...)
		}
		return nil
	})
	if err != nil {
		if _, gone := os.Stat(filepath.Join(a.dir, AssetDir)); os.IsNotExist(gone) {
			return nil // not every game has files
		}
		return before // a moment without a directory is no news
	}
	a.parts = parts
	return slices.DeleteFunc(files, func(f File) bool { return slices.Contains(belong, f.Path) })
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
	before := s.files
	s.mu.Unlock()
	files := a.list(before)
	if !slices.EqualFunc(files, before, func(a, b File) bool { return a.Path == b.Path && a.Changed.Equal(b.Changed) }) {
		s.update(func() { s.files = files })
	}
}

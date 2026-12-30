// Package modelfile finds out what a model in the glTF format has in it: the names of its
// animations, and the files that belong to it. It needs no graphics, so that what only checks,
// edits or packs a game can use it.
package modelfile

import (
	"bytes"
	"cmp"
	"fmt"
	"io/fs"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/qmuntal/gltf"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
)

// IsModel says if a path is that of a model.
func IsModel(file string) bool {
	return filekind.Of(file) == api.RefModel
}

// Content is what is in the file of a model, by name.
type Content struct {
	// Files are those that a .gltf file needs beside it, relative to its folder. A .glb file
	// has everything in itself, but may name others too.
	Files []string
	// Animations are in the order of the file, each with a name of its own.
	Animations []string
}

// Read returns what is in the file of a model.
func Read(data []byte) (c Content, err error) {
	defer func() {
		if problem := recover(); problem != nil { // the library trusts the numbers in a file
			c, err = Content{}, fmt.Errorf("the file is broken: %v", problem)
		}
	}()
	doc := new(gltf.Document)
	// Without a file system, only what is in the file itself is read.
	err = gltf.NewDecoderFS(bytes.NewReader(data), nothing{}).Decode(doc)
	if c = Of(doc); len(c.Files) > 0 {
		return c, nil
	}
	return c, err
}

type nothing struct{}

func (nothing) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// Of returns what is in a document.
func Of(doc *gltf.Document) (c Content) {
	add := func(uri string) {
		if uri == "" || strings.HasPrefix(uri, "data:") {
			return
		}
		if plain, err := url.PathUnescape(uri); err == nil {
			uri = plain
		}
		if !slices.Contains(c.Files, uri) {
			c.Files = append(c.Files, uri)
		}
	}
	for _, b := range doc.Buffers {
		add(b.URI)
	}
	for _, i := range doc.Images {
		add(i.URI)
	}
	for i, a := range doc.Animations {
		first := cmp.Or(a.Name, fmt.Sprintf("animation %d", i+1))
		name := first
		for n := 2; slices.Contains(c.Animations, name); n++ {
			name = fmt.Sprintf("%s %d", first, n)
		}
		c.Animations = append(c.Animations, name)
	}
	return c
}

// Known remembers what is in the models of a game, and reads one again when its file changes.
// The zero value is ready to use.
type Known struct {
	models map[string]known
}

type known struct {
	changed time.Time
	size    int64
	content Content
	err     error
}

// Of returns what is in the model at a path.
func (k *Known) Of(game fs.FS, file string) (Content, error) {
	info, err := fs.Stat(game, file)
	if err != nil {
		delete(k.models, file)
		return Content{}, err
	}
	last, ok := k.models[file]
	if ok && last.changed.Equal(info.ModTime()) && last.size == info.Size() {
		return last.content, last.err
	}
	now := known{changed: info.ModTime(), size: info.Size()}
	data, err := fs.ReadFile(game, file)
	if err != nil {
		return Content{}, err
	}
	now.content, now.err = Read(data)
	if k.models == nil {
		k.models = map[string]known{}
	}
	k.models[file] = now
	return now.content, now.err
}

// Has says if the model that an animation is in has it.
func (k *Known) Has(game fs.FS, animation api.ModelAnimationRef) bool {
	c, _ := k.Of(game, animation.Model().String())
	return slices.Contains(c.Animations, animation.Name())
}

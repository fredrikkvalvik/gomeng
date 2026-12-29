// Package modelfile finds the files that belong to a model in the glTF format. It needs no
// graphics, so that what only checks or packs a game can use it.
package modelfile

import (
	"bytes"
	"fmt"
	"io/fs"
	"net/url"
	"slices"
	"strings"

	"github.com/qmuntal/gltf"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
)

// IsModel says if a path is that of a model.
func IsModel(file string) bool {
	return filekind.Of(file) == api.FileModel
}

// Named returns the files that a .gltf file needs beside it, relative to its folder. A
// .glb file has everything in itself, but may name others too.
func Named(data []byte) (names []string, err error) {
	defer func() {
		if problem := recover(); problem != nil { // the library trusts the numbers in a file
			names, err = nil, fmt.Errorf("the file is broken: %v", problem)
		}
	}()
	doc := new(gltf.Document)
	// Without a file system, only what is in the file itself is read.
	err = gltf.NewDecoderFS(bytes.NewReader(data), nothing{}).Decode(doc)
	if names := Of(doc); len(names) > 0 {
		return names, nil
	}
	return nil, err
}

type nothing struct{}

func (nothing) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// Of returns the files that a document names, each once.
func Of(doc *gltf.Document) (names []string) {
	add := func(uri string) {
		if uri == "" || strings.HasPrefix(uri, "data:") {
			return
		}
		if plain, err := url.PathUnescape(uri); err == nil {
			uri = plain
		}
		if !slices.Contains(names, uri) {
			names = append(names, uri)
		}
	}
	for _, b := range doc.Buffers {
		add(b.URI)
	}
	for _, i := range doc.Images {
		add(i.URI)
	}
	return names
}

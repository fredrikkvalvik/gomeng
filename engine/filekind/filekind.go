// Package filekind says which files a game can use for what. It is the one place that
// knows the endings of their names.
package filekind

import (
	"path"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// All returns the kinds that a field can hold the path of, in the order in which the
// editor shows them.
func All() []string { return []string{api.FileImage, api.FileModel, api.FileSound, api.FileFont} }

// Of says by its name of which kind a file is. It is empty for one that no field can hold.
func Of(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".png":
		return api.FileImage
	case ".wav", ".ogg":
		return api.FileSound
	case ".glb", ".gltf":
		return api.FileModel
	case ".ttf", ".otf":
		return api.FileFont
	}
	return ""
}

// Path returns where the file is that a field of a kind names, in the game's directory.
func Path(kind, name string) string {
	switch kind {
	case api.FileTemplate:
		return path.Join("templates", name+".toml")
	case api.FileScene:
		return path.Join("scenes", name+".toml")
	}
	return name
}

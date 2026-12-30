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
func All() []string { return []string{api.RefImage, api.RefModel, api.RefSound, api.RefFont} }

// Of says by its name of which kind a file is. It is empty for one that no field can hold.
func Of(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".png":
		return api.RefImage
	case ".wav", ".ogg":
		return api.RefSound
	case ".glb", ".gltf":
		return api.RefModel
	case ".ttf", ".otf":
		return api.RefFont
	}
	return ""
}

// Path returns where the file is that a field of a kind names, in the game's directory.
func Path(kind, name string) string {
	switch kind {
	case api.RefTemplate:
		return path.Join("templates", name+".toml")
	case api.RefScene:
		return path.Join("scenes", name+".toml")
	}
	return name
}

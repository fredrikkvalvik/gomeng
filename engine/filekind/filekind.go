// Package filekind says which files a game can use for what. It is the one place that
// knows the endings of their names.
package filekind

import (
	"path"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

const (
	// SceneDir is where a game has its scenes.
	SceneDir paths.InGame = "scenes"
	// TemplateDir is where a game has its templates.
	TemplateDir paths.InGame = "templates"
	// AssetDir is where a game has its images, models, sounds and fonts.
	AssetDir paths.InGame = "assets"
	// ScriptDir is where a game has its scripts.
	ScriptDir paths.InGame = "scripts"

	sceneExt = ".toml" // also of templates
)

// All returns the kinds that a field can hold the path of, in the order in which the
// editor shows them.
func All() []api.RefType {
	return []api.RefType{api.RefImage, api.RefModel, api.RefSound, api.RefFont}
}

// Of says by its path of which kind a file is. It is NoRef for one that no field can hold.
func Of(file paths.InGame) api.RefType {
	switch ext := strings.ToLower(path.Ext(string(file))); ext {
	case sceneExt:
		if file.IsIn(SceneDir) {
			return api.RefScene
		} else if file.IsIn(TemplateDir) {
			return api.RefTemplate
		}
	case ".png":
		return api.RefImage
	case ".wav", ".ogg":
		return api.RefSound
	case ".glb", ".gltf":
		return api.RefModel
	case ".ttf", ".otf":
		return api.RefFont
	}
	return api.NoRef
}

// FileOf returns the file that a reference points to. It is for those that point to one.
func FileOf(to api.Reference) paths.InGame {
	return Path(to.RefersTo().What, api.NewRefName(to.String()))
}

// Path returns the file that a field of a kind names.
func Path(kind api.RefType, name api.RefName) paths.InGame {
	switch kind {
	case api.RefTemplate:
		return paths.NewInGame(string(name) + sceneExt).In(TemplateDir)
	case api.RefScene:
		return paths.NewInGame(string(name) + sceneExt).In(SceneDir)
	default:
		return paths.NewInGame(string(name))
	}
}

// NameOf returns what fields call a file. It is the reverse of Path.
func NameOf(file paths.InGame) api.RefName {
	switch Of(file) {
	case api.RefTemplate:
		return api.NewRefName(strings.TrimSuffix(string(file.From(TemplateDir)), sceneExt))
	case api.RefScene:
		return api.NewRefName(strings.TrimSuffix(string(file.From(SceneDir)), sceneExt))
	default:
		return api.NewRefName(string(file))
	}
}

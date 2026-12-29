package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

type (
	// ImageFile is the path of a PNG file in the game's directory.
	ImageFile = api.ImageFile
	// SoundFile is the path of a WAV or OGG file in the game's directory.
	SoundFile = api.SoundFile
	// ModelFile is the path of a .glb or .gltf file in the game's directory.
	ModelFile = api.ModelFile
	// FontFile is the path of a TTF or OTF file in the game's directory.
	FontFile = api.FontFile
	// TemplateName is the name of a template, as Spawn takes it.
	TemplateName = api.TemplateName
	// SceneName is the name of a scene, as SwitchScene takes it.
	SceneName = api.SceneName
)

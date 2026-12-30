package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// These point to a file, which is chosen in the editor. Code passes them on.
type (
	// ImageRef points to a PNG file.
	ImageRef = api.ImageRef
	// SoundRef points to a WAV or OGG file.
	SoundRef = api.SoundRef
	// ModelRef points to a .glb or .gltf file.
	ModelRef = api.ModelRef
	// FontRef points to a TTF or OTF file.
	FontRef = api.FontRef
	// TemplateRef points to a template, as Spawn takes it.
	TemplateRef = api.TemplateRef
	// SceneRef points to a scene, as SwitchScene takes it.
	SceneRef = api.SceneRef
)

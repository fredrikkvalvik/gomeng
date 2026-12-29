package api

// These types say which kind of file a text stands for. The editor offers the files of
// that kind for a field, and package filekind says which those are.
type (
	// ImageFile is the path of a PNG file in the game's directory, or empty.
	ImageFile string
	// SoundFile is the path of a WAV or OGG file in the game's directory, or empty.
	SoundFile string
	// ModelFile is the path of a .glb or .gltf file in the game's directory, or empty.
	ModelFile string
	// FontFile is the path of a TTF or OTF file in the game's directory, or empty.
	FontFile string
	// TemplateName is the name of a file in templates, without .toml, or empty.
	TemplateName string
	// SceneName is the name of a file in scenes, without .toml, or empty.
	SceneName string
)

// PixelFont is a FontFile that comes with the engine, for pixel art. Its letters are
// 8 or 10 pixels high.
const PixelFont = "pixel"

// The kinds of files.
const (
	FileImage    = "image"
	FileModel    = "model"
	FileSound    = "sound"
	FileFont     = "font"
	FileTemplate = "template"
	FileScene    = "scene"
)

// FileKind lets the engine know the kind.
func (ImageFile) FileKind() string    { return FileImage }
func (SoundFile) FileKind() string    { return FileSound }
func (ModelFile) FileKind() string    { return FileModel }
func (FontFile) FileKind() string     { return FileFont }
func (TemplateName) FileKind() string { return FileTemplate }
func (SceneName) FileKind() string    { return FileScene }

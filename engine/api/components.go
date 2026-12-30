package api

// These are the components that scripts can read and change, besides Sprite.

// Panel draws a frame that other things can be in, centred on the entity. An
// image is stretched to its size, except for the edges, which stay as they are.
// Without an image or a color it looks like the Theme says.
type Panel struct {
	Size   Vec2     `least:"0"`       // zero for that of the entity's Stack, or else of the image
	Image  ImageRef `optional:"true"` // path of a PNG file in the game's directory
	Edge   int      `least:"0"`       // how much of the image is edge, in pixels; zero for a third
	Color  string   // without an image; written like that of a Text
	Border string   // the color of a thin border, for a panel with a Color
}

// Music plays a file over and over while its scene runs. If the next scene has
// the same music, it goes on; otherwise one fades into the other.
type Music struct {
	File   SoundRef // path of a WAV or OGG file in the game's directory
	Volume float64  `least:"0" most:"1"`
}

// Text shows words, centred on the entity from top to bottom.
type Text struct {
	Text  string
	Size  float64 `least:"0"` // the height of a line, in pixels; zero for the Theme's
	Color string  // as #rrggbb, or #rrggbbaa to see through it; empty for the Theme's
	Align string  // left, center or right
	Font  FontRef `optional:"true"` // path of a TTF or OTF file in the game's directory; empty for the Theme's
	Width float64 `least:"0"`       // where lines wrap, in pixels; zero for never
}

// Camera makes the screen centre on the entity.
type Camera struct {
	Zoom float64 `above:"0"` // 2 shows everything twice as large
}

// Fixed keeps the entity, and everything that moves with it, in its place on
// the screen, wherever the camera is.
type Fixed struct{}

// Area makes the entity react to the mouse. It takes what happens on it, so
// that nothing behind it does.
type Area struct {
	Size Vec2 `least:"0"` // centred on the entity; zero for what its components cover
}

// Realtime makes the entity, and everything that moves with it, ignore the speed
// of the game, so that it goes on in a pause.
type Realtime struct{}

// Projection lays the positions of what moves with the entity on a grid that is seen at
// an angle, as in an isometric game. Pictures stay upright. It counts for the children
// of the entity, and for its Tilemap. A Tilemap that lies on such a grid passes it on to
// its own children; what is below anything else is flat again.
type Projection struct {
	// Right and Down say where a step of 1 to the right and 1 down goes on the picture.
	Right Vec2
	Down  Vec2
}

// DepthSort draws everything that moves with the entity by how far down the screen it
// is: what is further down is in front. Layers count before that. The place of an entity
// counts, and what moves with it stays with it. A Tilemap is sorted row by row.
type DepthSort struct{}

// Button is a Panel that can be pressed. That sends Pressed. It changes
// its look by itself.
type Button struct {
	Size     Vec2     `least:"0"` // zero for that of the image
	Image    ImageRef `optional:"true"`
	Pointed  ImageRef `optional:"true"` // the image while the pointer is on it; empty for Image
	Held     ImageRef `optional:"true"` // the image while it is held down; empty for Pointed
	Off      ImageRef `optional:"true"` // the image while it is disabled; empty for a faint Image
	Edge     int      `least:"0"`
	Color    string
	Border   string
	Disabled bool // it cannot be pressed
}

// Window takes what the user does while it is shown: only the entity and what
// moves with it get keys and the mouse. If several are shown, the topmost does.
type Window struct{}

// Menu lets the user move between the buttons on and below the entity with the
// arrow keys and Tab, and press them with Enter. The keys of the actions left, right, up,
// down and confirm do the same. If several are shown, the keys work in the topmost, and
// only in the open Window if there is one.
type Menu struct{}

// Theme says how what is on and below the entity looks, where that does not say
// so itself. One in the global scene counts for the whole game. What a Theme
// leaves empty comes from the next one up.
type Theme struct {
	PanelImage    ImageRef `optional:"true"`
	PanelEdge     int
	ButtonImage   ImageRef `optional:"true"`
	ButtonPointed ImageRef `optional:"true"`
	ButtonHeld    ImageRef `optional:"true"`
	ButtonOff     ImageRef `optional:"true"`
	ButtonEdge    int
	ButtonSound   SoundRef `optional:"true"` // path of a WAV or OGG file, for when a button is pressed
	Font          FontRef  `optional:"true"`
	TextSize      float64  `least:"0"`
	TextColor     string
}

// Stack places the children of the entity one after the other, centred on it.
// It skips the ones that are hidden, have nothing to see, or have an Anchor.
type Stack struct {
	Direction string  // column or row
	Gap       float64 // pixels between two children
	Padding   float64 // pixels around all of them
	Align     string  // start, center or end: where children go that are smaller than the largest
}

// Anchor keeps the entity at a side of its parent, just inside of it. Without a
// parent, that is a side of the screen, wherever the camera is.
type Anchor struct {
	Side   string // such as top left, bottom or center
	Offset Vec2   // how far from there, in pixels
}

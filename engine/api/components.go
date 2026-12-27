package api

// Panel draws a frame that other things can be in, centred on the entity. An
// image is stretched to its size, except for the edges, which stay as they are.
// Without an image or a color it looks like the Theme says. It is a component, and
// scripts can read and change it.
type Panel struct {
	Size   Vec2   // zero for that of the entity's Stack, or else of the image
	Image  string // path of a PNG file in the game's directory
	Edge   int    // how much of the image is edge, in pixels; zero for a third
	Color  string // without an image; written like that of a Text
	Border string // the color of a thin border, for a panel with a Color
}

// Music plays a file over and over while its scene runs. If the next scene has
// the same music, it goes on; otherwise one fades into the other. It is a
// component, and scripts can read and change it.
type Music struct {
	File   string  // path of a WAV or OGG file in the game's directory
	Volume float64 // from 0 to 1
}

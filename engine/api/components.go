package api

// These are the components that scripts can read and change, besides Sprite.

// Panel draws the background of a menu or a message, centered on the entity. An
// image is stretched to its size, except for the edges, which stay as they are.
// Without an image or a color it looks like the Theme says.
type Panel struct {
	Size   Vec2     `least:"0"`       // width and height, in pixels; 0 for those of the entity's Stack, or else of the image
	Image  ImageRef `optional:"true"` // a PNG file in the game's folder; empty for a plain Color, or for the look of the Theme
	Edge   int      `least:"0"`       // how much of each side of the image is not stretched, in pixels; 0 for a third
	Color  HexColor // the color of a panel without an image
	Border HexColor // the color of a thin line around a panel with a Color
}

// Text shows words, centered on the entity from top to bottom.
type Text struct {
	Text  string
	Size  float64   `least:"0"` // the height of a line, in pixels; 0 for the size of the Theme
	Color HexColor  // of the letters; empty for the color of the Theme
	Align TextAlign // which side the lines keep to: left, center or right
	Font  FontRef   `optional:"true"` // a TTF or OTF file in the game's folder; empty for the font of the Theme
	Width float64   `least:"0"`       // how long a line can get before it wraps, in pixels; 0 to never wrap
}

// TextAlign is which side the lines of a Text keep to. That side is at the position of the
// entity.
type TextAlign string

const (
	TextLeft   TextAlign = "left"
	TextCenter TextAlign = "center"
	TextRight  TextAlign = "right"
)

// Choices are what a TextAlign can be.
func (a TextAlign) Choices() []string {
	return []string{string(TextLeft), string(TextCenter), string(TextRight)}
}

// Camera makes the screen follow the entity, which stays in the middle.
type Camera struct {
	Zoom float64 `above:"0"` // how large everything is drawn: 2 is twice as large, 0.5 half as large
}

// Fixed keeps the entity, and everything that moves with it, in its place on
// the screen, wherever the camera is.
type Fixed struct{}

// Area makes the entity react to the mouse. It takes what happens on it, so
// that nothing behind it does.
type Area struct {
	Size Vec2 `least:"0"` // width and height, in pixels; 0 for as much as the entity shows
}

// Realtime makes the entity, and everything that moves with it, ignore the speed
// of the game, so that it goes on in a pause.
type Realtime struct{}

// Projection shows what moves with the entity from an angle, as in an isometric game: their
// positions are on a grid that is seen that way. Pictures stay upright. It counts for the
// children of the entity, and for its Tilemap. A Tilemap that lies on such a grid passes it
// on to its own children; what is below anything else is flat again.
type Projection struct {
	Right Vec2 // where a step of 1 to the right on the grid goes on the screen
	Down  Vec2 // where a step of 1 down on the grid goes on the screen
}

// DepthSort draws everything that moves with the entity by how far down the screen it
// is: what is further down is in front. Layers count before that. The place of an entity
// counts, and what moves with it stays with it. A Tilemap is sorted row by row.
type DepthSort struct{}

// Button can be pressed, and tells a script. The user does that with the mouse or in a Menu,
// and the script gets the message Pressed. A button looks like a Panel, and changes its look by
// itself.
type Button struct {
	Size     Vec2     `least:"0"`       // width and height, in pixels; 0 for those of the image
	Image    ImageRef `optional:"true"` // a PNG file in the game's folder; empty for a plain Color, or for the look of the Theme
	Pointed  ImageRef `optional:"true"` // the image while the pointer is on the button; empty for the same as Image
	Held     ImageRef `optional:"true"` // the image while the button is held down; empty for the same as Pointed
	Off      ImageRef `optional:"true"` // the image while the button is Disabled; empty for a faint Image
	Edge     int      `least:"0"`       // how much of each side of the images is not stretched, in pixels; 0 for a third
	Color    HexColor // the color of a button without an image
	Border   HexColor // the color of a thin line around a button with a Color
	Disabled bool     // the button is there, but cannot be pressed
}

// Window stops the user from doing anything behind the entity while it is shown, such as a
// question that waits for an answer. Only the entity and what moves with it get keys and the
// mouse. If several are shown, the topmost does.
type Window struct{}

// Menu lets the user move between the buttons on and below the entity with the
// arrow keys and Tab, and press them with Enter. The keys of the actions left, right, up,
// down and confirm do the same. If several are shown, the keys work in the topmost, and
// only in the open Window if there is one.
type Menu struct{}

// Theme says how the panels, buttons and texts on and below the entity look, where they do
// not say so themselves. One in the global scene counts for the whole game. What a Theme
// leaves empty comes from the next one up.
type Theme struct {
	PanelImage    ImageRef `optional:"true"` // the image of every Panel that has none, and no Color
	PanelEdge     int      // how much of each side of PanelImage is not stretched, in pixels; 0 for a third
	ButtonImage   ImageRef `optional:"true"` // the image of every Button that has none, and no Color
	ButtonPointed ImageRef `optional:"true"` // the image of those buttons while the pointer is on them
	ButtonHeld    ImageRef `optional:"true"` // the image of those buttons while they are held down
	ButtonOff     ImageRef `optional:"true"` // the image of those buttons while they are Disabled
	ButtonEdge    int      // how much of each side of the button images is not stretched, in pixels; 0 for a third
	Font          FontRef  `optional:"true"` // the font of every Text that has none: a TTF or OTF file in the game's folder
	TextSize      float64  `least:"0"`       // the height of a line in every Text with Size 0, in pixels
	TextColor     HexColor // the color of every Text that has none
}

// Stack places the children of the entity in a row or a column, centered on it.
// It skips the ones that are hidden, have nothing to see, or have an Anchor.
type Stack struct {
	Direction Direction  // which way the children go: column for down, row for to the right
	Gap       float64    // the space between two children, in pixels
	Padding   float64    // the space around all children together, in pixels
	Align     StackAlign // where a child goes that is smaller than the largest: start, center or end
}

// Direction is which way the children of a Stack go.
type Direction string

const (
	DirectionColumn Direction = "column" // down
	DirectionRow    Direction = "row"    // to the right
)

// Choices are what a Direction can be.
func (d Direction) Choices() []string {
	return []string{string(DirectionColumn), string(DirectionRow)}
}

// StackAlign is where a child of a Stack goes that is smaller than the largest.
type StackAlign string

const (
	StackStart  StackAlign = "start" // to the left in a column, and to the top in a row
	StackCenter StackAlign = "center"
	StackEnd    StackAlign = "end"
)

// Choices are what a StackAlign can be.
func (a StackAlign) Choices() []string {
	return []string{string(StackStart), string(StackCenter), string(StackEnd)}
}

// Anchor keeps the entity at a side of its parent, just inside of it. Without a
// parent, that is a side of the screen, wherever the camera is.
type Anchor struct {
	Side   Side // the side or corner of the parent, or of the screen, that the entity stays at
	Offset Vec2 // how far the entity is from that side, in pixels
}

// Side is a side or a corner, or the middle.
type Side string

const (
	SideTopLeft     Side = "top left"
	SideTop         Side = "top"
	SideTopRight    Side = "top right"
	SideLeft        Side = "left"
	SideCenter      Side = "center"
	SideRight       Side = "right"
	SideBottomLeft  Side = "bottom left"
	SideBottom      Side = "bottom"
	SideBottomRight Side = "bottom right"
)

// Choices are what a Side can be, row by row from the top left.
func (s Side) Choices() []string {
	return []string{
		string(SideTopLeft), string(SideTop), string(SideTopRight),
		string(SideLeft), string(SideCenter), string(SideRight),
		string(SideBottomLeft), string(SideBottom), string(SideBottomRight),
	}
}

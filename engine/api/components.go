package api

// These are the components that scripts can read and change, besides Sprite.

// Panel draws the background of a menu or a message, centered on the entity. Without an Image
// or a Color, it gets its look from the Theme.
type Panel struct {
	Size   Vec2     `least:"0"`       // width and height, in pixels; 0 for the size of the Stack on the entity, or of the image if there is no Stack
	Image  ImageRef `optional:"true"` // a PNG file, stretched to the Size; empty to use the Color or the Theme
	Edge   int      `least:"0"`       // how much of each side of the image is not stretched, in pixels; 0 for a third of the image
	Color  HexColor // the fill color of a panel without an Image; empty to use the Theme
	Border HexColor // the color of a thin outline; only used with a Color
}

// Text shows one or more lines of text, centered vertically on the entity.
type Text struct {
	Text  string    // the words to show, on one or more lines
	Size  float64   `least:"0"` // the size of the font, in pixels; 0 to use the Theme
	Color HexColor  // the color of the letters; empty to use the Theme
	Align TextAlign // how the lines are aligned; left starts them at the entity, right ends them there
	Font  FontRef   `optional:"true"` // a TTF or OTF file; empty to use the Theme
	Width float64   `least:"0"`       // the width at which lines wrap, in pixels; 0 to never wrap
}

// TextAlign is how the lines of a Text are aligned.
type TextAlign string

const (
	TextLeft   TextAlign = "left"   // lines start at the entity
	TextCenter TextAlign = "center" // the middle of each line is at the entity
	TextRight  TextAlign = "right"  // lines end at the entity
)

// Choices are what a TextAlign can be.
func (a TextAlign) Choices() []string {
	return []string{string(TextLeft), string(TextCenter), string(TextRight)}
}

// Camera makes the screen follow the entity, which stays in the middle. If there are several,
// the first one in the scene is used.
type Camera struct {
	Zoom float64 `above:"0"` // how large everything is drawn; 2 is twice as large, 0.5 is half as large
}

// Fixed keeps the entity and its children in place on the screen when the camera moves. Their
// positions are then in pixels, from the top left corner of the screen or from the parent.
type Fixed struct{}

// Area makes the entity react to the mouse. Entities behind it do not react there.
type Area struct {
	Size Vec2 `least:"0"` // width and height, in pixels; 0 to use the shape of everything the entity shows
}

// Realtime keeps the entity and its children running at normal speed when the game is paused
// or changes speed. Physics still follows the speed of the game.
type Realtime struct{}

// Projection places the children and the Tilemap of the entity on a slanted grid, as in an
// isometric game. Images stay upright. Only direct children are on the grid, and the children
// of a Tilemap that is on it.
type Projection struct {
	Right Vec2 // where a step of 1 unit to the right on the grid ends on the screen, in units
	Down  Vec2 // where a step of 1 unit down on the grid ends on the screen, in units
}

// DepthSort draws children that are lower on the screen in front of children that are higher.
// The Layer still comes first, and each child is drawn together with its own children. A
// Tilemap is sorted row by row.
type DepthSort struct{}

// Button can be clicked, and then sends the message Pressed to a script on it or on a parent.
// In a Menu, the keyboard can press it too. Without an Image or a Color, it gets its look from
// the Theme.
type Button struct {
	Size     Vec2     `least:"0"`       // width and height, in pixels; 0 for the size of the image
	Image    ImageRef `optional:"true"` // a PNG file, stretched to the Size; empty to use the Color or the Theme
	Pointed  ImageRef `optional:"true"` // the image while the mouse is on the button or a Menu has it selected; empty for the same as Image
	Held     ImageRef `optional:"true"` // the image while the mouse holds the button down; empty for the same as Pointed
	Off      ImageRef `optional:"true"` // the image while the button is Disabled; empty for a faded Image
	Edge     int      `least:"0"`       // how much of each side of the images is not stretched, in pixels; 0 for a third of the image
	Color    HexColor // the fill color of a button without an Image; empty to use the Theme
	Border   HexColor // the color of a thin outline; only used with a Color
	Disabled bool     // the button cannot be pressed, and looks faded or shows the image Off
}

// Window blocks input to the rest of the game while the entity is visible, as a dialog does.
// Only the entity and its children get the mouse and the keyboard. If several are visible, only
// the one on top gets them.
type Window struct{}

// Menu lets the player choose between the buttons on the entity and its children with the
// keyboard. The arrow keys and Tab select, and Enter presses; the keys of the actions left,
// right, up, down and confirm work too. If several are visible, only the one on top gets the
// keys.
type Menu struct{}

// Theme sets the look of every Panel, Button and Text on the entity and its children that has
// no look of its own. In the global scene, it applies to the whole game. The closest Theme
// comes first.
type Theme struct {
	PanelImage    ImageRef `optional:"true"` // the image of every Panel without an Image or a Color; empty to use the next Theme above
	PanelEdge     int      // how much of each side of PanelImage is not stretched, in pixels; 0 for a third of the image
	ButtonImage   ImageRef `optional:"true"` // the image of every Button without an Image or a Color; empty to use the next Theme above
	ButtonPointed ImageRef `optional:"true"` // the image while the mouse is on the button or a Menu has it selected; empty for the same as ButtonImage
	ButtonHeld    ImageRef `optional:"true"` // the image while the mouse holds the button down; empty for the same as ButtonPointed
	ButtonOff     ImageRef `optional:"true"` // the image while the button is Disabled; empty for a faded ButtonImage
	ButtonEdge    int      // how much of each side of the button images is not stretched, in pixels; 0 for a third of the image
	Font          FontRef  `optional:"true"` // the font of every Text without a Font, a TTF or OTF file; empty to use the next Theme above
	TextSize      float64  `least:"0"`       // the size of the font in every Text with Size 0, in pixels; 0 to use the next Theme above
	TextColor     HexColor // the color of every Text without a Color; empty to use the next Theme above
}

// Stack arranges the children of the entity in a row or a column, centered on it. It sets their
// Position. Children that are hidden, show nothing or have an Anchor are skipped.
type Stack struct {
	Direction Direction  // column goes from top to bottom, row from left to right
	Gap       float64    // the space between the children, in pixels
	Padding   float64    // the space around all children together, in pixels
	Align     StackAlign // where smaller children go; start is left or top, end is right or bottom
}

// Direction is how a Stack arranges its children.
type Direction string

const (
	DirectionColumn Direction = "column" // from top to bottom
	DirectionRow    Direction = "row"    // from left to right
)

// Choices are what a Direction can be.
func (d Direction) Choices() []string {
	return []string{string(DirectionColumn), string(DirectionRow)}
}

// StackAlign is where a Stack places children that are smaller than the largest one.
type StackAlign string

const (
	StackStart  StackAlign = "start"  // on the left of a column, at the top of a row
	StackCenter StackAlign = "center" // in the middle
	StackEnd    StackAlign = "end"    // on the right of a column, at the bottom of a row
)

// Choices are what a StackAlign can be.
func (a StackAlign) Choices() []string {
	return []string{string(StackStart), string(StackCenter), string(StackEnd)}
}

// Anchor keeps the entity at a side or corner of its parent, or of the screen if it has no
// parent. It sets the Position, so that the entity is just inside that side.
type Anchor struct {
	Side   Side // the side or corner to stay at
	Offset Vec2 // how far to move the entity from there, in pixels; X to the right and Y down
}

// Side is where an Anchor keeps the entity, at a side, a corner or the center.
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

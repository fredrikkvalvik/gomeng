package api

// These are the messages an entity with an Area gets when the user does
// something with the mouse. Positions are relative to the parent of the entity
// that gets the message, like its own Position. For a 3D entity they are those that
// something 2D on it could have. Place is where that is in the 3D world, and zero for what
// is not there.

// PointerEntered means that the pointer has come onto the entity.
type PointerEntered struct {
	Position Vec2
	Place    Vec3
}

// PointerLeft means that the pointer is no longer on the entity.
type PointerLeft struct{}

// Clicked means that the user pressed and released the button on the entity.
type Clicked struct {
	Position Vec2
	Place    Vec3
}

// DragStarted means that the user has pressed the button on the entity and
// begins to move it. Dragged follows at once.
type DragStarted struct {
	Position Vec2 // where the button was pressed
	Place    Vec3
}

// Dragged means that the pointer has moved with the button down. The entity
// that was dragged first gets these wherever the pointer is.
//
// In the 3D world, Place stays at the height at which the entity was taken. Seen from the
// side, where height is what the pointer changes, it stays as far from the camera instead.
// Where the pointer leads nowhere, such as in the sky, it stays where it was.
type Dragged struct {
	Position Vec2
	Place    Vec3
	Move     Vec2   // how far the pointer has come since the last one
	Over     string // the ID of the entity with an Area below the dragged one, or empty
}

// DragEnded means that the button was released after a drag.
type DragEnded struct {
	Position Vec2
	Place    Vec3   // as in Dragged
	Over     string // as in Dragged; that entity gets Dropped
}

// Dropped means that the user has dropped another entity on this one.
type Dropped struct {
	Entity   string // the ID of what was dropped
	Position Vec2
	Place    Vec3
}

// Pressed means that the user has pressed a Button, with the mouse or in a Menu.
// If no script on the button handles it, the closest parent that does gets it.
type Pressed struct {
	Button string // the name of its entity
	Entity string // the ID of that
}

// Selected means that the user has come to another Button of a Menu, or that the
// Menu has just been shown. It goes where Pressed would.
type Selected struct {
	Button string // the name of its entity
	Entity string // the ID of that
}

// Pointer is where the mouse is.
type Pointer struct {
	Position Vec2   // counted from the same place as the Position of the script's entity
	Inside   bool   // it is on the game's screen
	Over     string // the ID of the entity whose Area or Button has the pointer, or empty
	Ray      Ray    // the line from the 3D camera through the pointer; its Way is zero without a camera
}

// Scrolled means that the user has turned the wheel. It goes to the same scripts
// as KeyPressed.
type Scrolled struct {
	Move Vec2 // Y is above 0 when the wheel is turned towards the user, to see what is further down
}

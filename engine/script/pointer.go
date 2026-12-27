package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// These are the messages an entity with an Area gets when the user does
// something with the mouse. Positions are relative to the parent of the entity
// that gets the message, like its own Position. An entity can be dragged if one
// of its scripts handles DragStarted, Dragged or DragEnded.
type (
	// PointerEntered means that the pointer has come onto the entity.
	PointerEntered = api.PointerEntered
	// PointerLeft means that the pointer is no longer on the entity.
	PointerLeft = api.PointerLeft
	// Clicked means that the user pressed and released the button on the entity.
	Clicked = api.Clicked
	// DragStarted means that the user begins to drag the entity.
	DragStarted = api.DragStarted
	// Dragged means that the pointer has moved with the button down.
	Dragged = api.Dragged
	// DragEnded means that the button was released after a drag.
	DragEnded = api.DragEnded
	// Dropped means that the user has dropped another entity on this one.
	Dropped = api.Dropped
	// Pressed means that the user has pressed a Button, with the mouse or in a
	// Menu. If no script on the button handles it, the closest parent that does
	// gets it.
	Pressed = api.Pressed
	// Selected means that the user has come to another Button of a Menu, or that
	// the Menu has just been shown. It goes where Pressed would.
	Selected = api.Selected
)

// Pointer is where the mouse is, and what it is on.
type Pointer = api.Pointer

// Scrolled means that the user has turned the wheel of the mouse. It goes to the
// same scripts as KeyPressed.
type Scrolled = api.Scrolled

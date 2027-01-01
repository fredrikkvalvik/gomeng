package api

import (
	"maps"
	"slices"
)

// ActionTable is the name of the DataTable that every game has its actions in.
const ActionTable TableName = "actions"

// Action is something that the user can do in a game, such as jumping, with the keys for
// it. Scripts have an ActionRef to its entry in data/actions.toml.
type Action struct {
	Inputs []Key // the keys and mouse buttons that do it, such as Space or MouseLeft
}

// The actions that every game has, also if its data does not mention them. A Menu uses
// them.
var (
	ActionLeft    = RefTo[ActionRef]("left")
	ActionRight   = RefTo[ActionRef]("right")
	ActionUp      = RefTo[ActionRef]("up")
	ActionDown    = RefTo[ActionRef]("down")
	ActionConfirm = RefTo[ActionRef]("confirm")
	ActionBack    = RefTo[ActionRef]("back")
)

var usualActions = map[ActionRef][]Key{
	ActionLeft:    {"ArrowLeft", "A"},
	ActionRight:   {"ArrowRight", "D"},
	ActionUp:      {"ArrowUp", "W"},
	ActionDown:    {"ArrowDown", "S"},
	ActionConfirm: {"Enter", "Space"},
	ActionBack:    {"Escape"},
}

// Actions knows which keys the actions of a game have.
type Actions struct {
	inputs  map[ActionRef][]Key
	unknown func(action ActionRef)
}

// NewActions returns the actions that every game has. It calls unknown whenever somebody
// asks for one that is not there.
func NewActions(unknown func(action ActionRef)) *Actions {
	return &Actions{inputs: maps.Clone(usualActions), unknown: unknown}
}

// Set gives an action its keys, in place of those that it has.
func (a *Actions) Set(action ActionRef, inputs []Key) { a.inputs[action] = inputs }

// Knows says if there is such an action.
func (a *Actions) Knows(action ActionRef) bool {
	_, ok := a.inputs[action]
	return ok
}

// Inputs returns the keys of an action. An empty reference has none.
func (a *Actions) Inputs(action ActionRef) []Key {
	if action.IsSet() && !a.Knows(action) {
		a.unknown(action)
	}
	return a.inputs[action]
}

// Has says if a key belongs to an action.
func (a *Actions) Has(action ActionRef, key Key) bool { return slices.Contains(a.Inputs(action), key) }

// Press returns the message for a key that was pressed, which knows what the key means.
func (a *Actions) Press(key Key) KeyPressed { return KeyPressed{Key: key, actions: a} }

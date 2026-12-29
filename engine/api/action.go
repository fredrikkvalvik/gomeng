package api

import (
	"maps"
	"slices"
)

// ActionTable is the name of the DataTable that every game has its actions in.
const ActionTable = "actions"

// Action is something that the user can do in a game, such as jumping, with the keys for
// it. Scripts know it by its key in data/actions.toml.
type Action struct {
	Inputs []Key
}

// The actions that every game has, also if its data does not mention them. A Menu uses
// them.
const (
	ActionLeft    = "left"
	ActionRight   = "right"
	ActionUp      = "up"
	ActionDown    = "down"
	ActionConfirm = "confirm"
	ActionBack    = "back"
)

var usualActions = map[string][]Key{
	ActionLeft:    {"ArrowLeft", "A"},
	ActionRight:   {"ArrowRight", "D"},
	ActionUp:      {"ArrowUp", "W"},
	ActionDown:    {"ArrowDown", "S"},
	ActionConfirm: {"Enter", "Space"},
	ActionBack:    {"Escape"},
}

// Actions knows which keys the actions of a game have.
type Actions struct {
	inputs  map[string][]Key
	unknown func(action string)
}

// NewActions returns the actions that every game has. It calls unknown whenever somebody
// asks for one that is not there.
func NewActions(unknown func(action string)) *Actions {
	return &Actions{inputs: maps.Clone(usualActions), unknown: unknown}
}

// Set gives an action its keys, in place of those that it has.
func (a *Actions) Set(action string, inputs []Key) { a.inputs[action] = inputs }

// Knows says if there is such an action.
func (a *Actions) Knows(action string) bool {
	_, ok := a.inputs[action]
	return ok
}

// Inputs returns the keys of an action.
func (a *Actions) Inputs(action string) []Key {
	if !a.Knows(action) {
		a.unknown(action)
	}
	return a.inputs[action]
}

// Has says if a key belongs to an action.
func (a *Actions) Has(action string, key Key) bool { return slices.Contains(a.Inputs(action), key) }

// Press returns the message for a key that was pressed, which knows what the key means.
func (a *Actions) Press(key Key) KeyPressed { return KeyPressed{Key: key, actions: a} }

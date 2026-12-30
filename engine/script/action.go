package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// Action is something that the user can do in a game, with the keys for it. Every game has
// them as data. Ask with Context.Held, Context.Direction and KeyPressed.Is.
type Action = api.Action

// ActionRef points to an Action.
type ActionRef = api.ActionRef

// The actions that every game has, also if its data does not mention them. All others are
// fields of the scripts that use them.
var (
	ActionLeft    = api.ActionLeft
	ActionRight   = api.ActionRight
	ActionUp      = api.ActionUp
	ActionDown    = api.ActionDown
	ActionConfirm = api.ActionConfirm
	ActionBack    = api.ActionBack
)

func init() {
	RegisterData(api.ActionTable, func() Action { return Action{} })
}

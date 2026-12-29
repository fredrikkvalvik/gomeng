package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// Action is something that the user can do in a game, with the keys for it. Every game has
// them as data. Ask with Context.Held, Context.Direction and KeyPressed.Is.
type Action = api.Action

func init() {
	RegisterData(api.ActionTable, func() Action { return Action{} })
}

package scene

import "github.com/fredrikkvalvik/gomeng/engine/api"

// State is a scene in the middle of a game, as plain data. Without Scripts it
// is a scene that starts from the beginning.
type State struct {
	Document Document
	Scripts  []ScriptState
}

// ScriptState is a script that has started.
type ScriptState struct {
	Entity    string // an ID
	Component int    // index in Entity.Components
	Snapshot  api.Snapshot
}

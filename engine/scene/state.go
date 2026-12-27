package scene

import "github.com/fredrikkvalvik/gomeng/engine/api"

// State is a scene in the middle of a game, as plain data. With only a File and
// a Document, it is a scene that starts from the beginning.
type State struct {
	File     string // where the scene is from, relative to the game's directory
	Document Document
	Scripts  []ScriptState
	Made     []string // the IDs of the entities that scripts have made
	Strayed  bool     // scripts have made or removed entities
}

// GameState is everything that runs in a game, as plain data.
type GameState struct {
	Editing string // the file of the scene that is open in the editor
	Current State
	// Global is the scene that stays when others come and go. Without it, a game
	// that has one starts it from its file.
	Global *State
}

// ScriptState is a script that has started.
type ScriptState struct {
	Entity    string // an ID
	Component int    // index in Entity.Components
	Snapshot  api.Snapshot
}

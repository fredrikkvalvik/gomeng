package scene

import "github.com/fredrikkvalvik/gomeng/engine/api"

// State is a scene in the middle of a game, as plain data. With only a File and
// a Document, it is a scene that starts from the beginning.
type State struct {
	File     string // where the scene is from, relative to the game's directory
	Run      string // tells this run of the scene from others; empty for a new one
	Document Document
	Scripts  []ScriptState
	Made     []string // the IDs of the entities that scripts have made
	Strayed  bool     // scripts have made or removed entities
	Loops    []LoopState
	Groups   map[string]float64 // the volumes of groups of sounds
}

// LoopState is a sound that plays over and over.
type LoopState struct {
	ID     string
	Entity string // the ID of the one it belongs to
	Sound  api.Sound
	At     float64 // seconds into the file
	Level  float64 // how far it has faded in, from 0 to 1
}

// GameState is everything that runs in a game, as plain data.
type GameState struct {
	Version int    // the api.GameSettings.Version of the game that saved it
	Editing string // the file of the scene that is open in the editor
	Current State
	// Global is the scene that stays when others come and go. Without it, a game
	// that has one starts it from its file.
	Global *State
	// Speed is how fast the game goes, or nil for the normal speed. A plain 0
	// would be a pause.
	Speed *Speed
	// Systems is what the systems of the game keep, by the names of their types with the
	// paths of their packages.
	Systems map[string][]byte
}

// Speed is in a struct because gob does not tell a pointer to 0 from nil.
type Speed struct{ Times float64 }

// ScriptState is a script that has started.
type ScriptState struct {
	Entity    string // an ID
	Component int    // index in Entity.Components
	Snapshot  api.Snapshot
}

package scene

import (
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// State is a scene in the middle of a game, as plain data. With only a File and
// a Document, it is a scene that starts from the beginning.
type State struct {
	File     paths.InGame // where the scene is from
	Run      string       // tells this run of the scene from others; empty for a new one
	Document Document
	Scripts  []ScriptState
	Made     []api.EntityID // the entities that scripts have made
	Strayed  bool           // scripts have made or removed entities
	Meshes   []MeshState    // what scripts show with a MeshShape, which no file has
}

// MeshState is a mesh that a script has made, and where it is seen.
type MeshState struct {
	Mesh api.Mesh
	On   []MeshPlace
}

// MeshPlace is a MeshShape on an entity.
type MeshPlace struct {
	Entity    api.EntityID
	Component int // index in Entity.Components
}

// GameState is everything that runs in a game, as plain data.
type GameState struct {
	Editing paths.InGame // the file of the scene that is open in the editor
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
	Entity    api.EntityID
	Component int // index in Entity.Components
	Snapshot  api.Snapshot
}

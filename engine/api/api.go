// Package api holds the types that cross between the engine and scripts.
// It is always compiled code. In dev builds, interpreted scripts reach it
// through the symbol table in engine/scripting, so keep it small and list any
// new exported name there.
package api

// Vec2 is a 2D point or direction, in pixels.
type Vec2 struct{ X, Y float64 }

// Context is how a script talks to the engine and to the entity it is on.
type Context interface {
	Position() Vec2
	SetPosition(p Vec2)
	Log(msg string)
}

// Field is one exported field of a script, as the inspector sees it.
type Field struct {
	Name string
	Type string
	JSON string // the value, encoded as JSON
}

// Snapshot is everything that survives a script reload or a game restart.
type Snapshot struct {
	Script string  // the name from Script.ScriptName
	Fields []Field // exported fields
	State  []byte  // from Stateful.SaveState; nil when not implemented
}

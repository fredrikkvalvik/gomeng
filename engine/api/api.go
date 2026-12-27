// Package api holds the types that cross between the engine and scripts.
// It is always compiled code. In dev builds, interpreted scripts reach it
// through the symbol table in engine/scripting, so keep it small and list any
// new exported name there.
package api

// Vec2 is a 2D point or direction, in pixels.
type Vec2 struct{ X, Y float64 }

// Entity is an entity in the running game. Keep its ID, not the Entity itself,
// from one update to the next: it may be gone by then.
type Entity interface {
	// ID returns the entity's ID, which never changes.
	ID() string
	Name() string
	// Position is relative to the parent, if the entity has one.
	Position() Vec2
	SetPosition(p Vec2)
	// Rotation is in degrees, clockwise.
	Rotation() float64
	SetRotation(degrees float64)
	Scale() Vec2
	SetScale(s Vec2)
	// Layer says what is on top: higher layers are. It is added to the parent's.
	Layer() int
	SetLayer(layer int)
	// Text is what the entity's Text component shows, or empty if it has none.
	Text() string
	SetText(text string)
	// Hidden says if the entity itself is hidden. What moves with a hidden entity
	// is not seen either.
	Hidden() bool
	SetHidden(hidden bool)
	// Disabled says if the entity's Button cannot be pressed.
	Disabled() bool
	SetDisabled(disabled bool)

	// Child returns the first entity with a name that moves with this one, or
	// false if there is none.
	Child(name string) (Entity, bool)
}

// Context is how a script talks to the engine. It is also the entity that the
// script is on.
//
// Entities come and go at the end of the update, when all scripts have run and
// all messages have arrived. Until then, a new one cannot be found, and one that
// is being removed can still be used.
type Context interface {
	Entity

	Log(msg string)

	// Entity returns the entity with an ID, or false if there is none.
	Entity(id string) (Entity, bool)
	// Find returns the first entity with a name, or false if there is none.
	Find(name string) (Entity, bool)

	// Spawn makes a copy of a template, the file templates/<template>.toml, at a
	// position in the scene. It returns the ID the copy will have, which can be
	// sent messages at once. If there is no such template, the ID is empty.
	Spawn(template string, position Vec2) (id string)
	// SpawnUnder is like Spawn, but the copy moves with a parent, and the position
	// is relative to that. If the parent is gone by the end of the update, no copy
	// is made.
	SpawnUnder(parent, template string, position Vec2) (id string)
	// Destroy removes an entity and everything that moves with it.
	Destroy(id string)
	// SwitchScene goes to another scene, by the name of its file without .toml.
	// The global scene stays as it is. Switching to the same scene starts it
	// over.
	SwitchScene(name string)
}

// Snapshot is everything that survives a script reload or a game restart.
type Snapshot struct {
	Script string  // the name from Script.ScriptName
	Fields []Field // exported fields
	State  []byte  // from Stateful.SaveState; nil when not implemented
}

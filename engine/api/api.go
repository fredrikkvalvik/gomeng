// Package api holds the types that cross between the engine and scripts.
// It is always compiled code. In dev builds, interpreted scripts reach it
// through the symbol table in engine/scripting, so keep it small and list any
// new exported name there.
package api

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// Color is a color with how much of it there is to see, each from 0 to 1.
type Color struct{ R, G, B, A float64 }

// ParseColor reads a color as it is in files, such as #ffcc00, or #ffcc0080 for half of it to
// see. Scripts use script.ParseColor.
func ParseColor(text string) (Color, error) {
	digits, marked := strings.CutPrefix(text, "#")
	parts, err := hex.DecodeString(digits)
	if !marked || err != nil || len(parts) != 3 && len(parts) != 4 {
		return Color{}, fmt.Errorf("a color must look like #ffcc00, not %q", text)
	}
	parts = append(parts, 0xff)
	return Color{float64(parts[0]) / 255, float64(parts[1]) / 255, float64(parts[2]) / 255, float64(parts[3]) / 255}, nil
}

// Mix returns the color that is a part t of the way to another.
func (c Color) Mix(to Color, t float64) Color {
	return Color{c.R + (to.R-c.R)*t, c.G + (to.G-c.G)*t, c.B + (to.B-c.B)*t, c.A + (to.A-c.A)*t}
}

// Entity is an entity in the running game. Keep its Ref, not the Entity itself,
// from one update to the next: it may be gone by then.
type Entity interface {
	// Ref points to the entity, and never changes.
	Ref() EntityRef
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
	// Component returns a copy of the entity's component of the type that like has,
	// or false if there is none. Scripts use Get.
	Component(like any) (any, bool)
	// SetComponent makes the entity's component of that type the same as c, if
	// there is nothing wrong with it. Scripts use Set.
	SetComponent(c any)
	// Map is the entity's Tilemap, or false if it has none.
	Map() (Map, bool)
	// Tint is a color that everything the entity shows is multiplied with, and what
	// moves with it too. White leaves things as they are, and a lower A makes them
	// fade.
	Tint() Color
	SetTint(c Color)
	// Hidden says if the entity itself is hidden. What moves with a hidden entity
	// is not seen either.
	Hidden() bool
	SetHidden(hidden bool)
	// Disabled says if the entity's Button cannot be pressed.
	Disabled() bool
	SetDisabled(disabled bool)
	// SelectButton moves the selection of a Menu to the entity's Button.
	SelectButton()

	// Parent returns what the entity moves with, or false if that is nothing.
	Parent() (Entity, bool)
	// Children returns the entities whose parent this is, in the order of the scene.
	Children() []Entity

	// Covers returns two corners of what the entity shows, the top left and the
	// bottom right, without its children. They count from the same place as its
	// Position, and are both the same as that if it shows nothing. On a Projection only
	// their distance counts: it is the size on the picture.
	Covers() (first, last Vec2)
	// Covers3D is like Covers for a 3D entity, and for its shapes and models: it returns
	// the least and the most of each number of the places in them. They count from the
	// same place as the Position of its Transform3D.
	Covers3D() (first, last Vec3)

	// Game is for script.Find, script.All and script.Loaded.
	Game() Game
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

	// Entity returns what a reference points to, or false if that is gone or nothing.
	Entity(ref EntityRef) (Entity, bool)

	// Spawn makes a copy of a template, the file templates/<template>.toml, at a
	// position in the scene. It returns a reference to what the others in the
	// copy move with, which can be sent messages at once. It is empty if there is no such
	// template.
	Spawn(template TemplateRef, position Vec2) EntityRef
	// SpawnUnder is like Spawn, but the copy moves with a parent, and the position
	// is relative to that. If the parent is gone by the end of the update, no copy
	// is made.
	SpawnUnder(parent EntityRef, template TemplateRef, position Vec2) EntityRef
	// Spawn3D and SpawnUnder3D are for templates that have a Transform3D.
	Spawn3D(template TemplateRef, place Vec3) EntityRef
	SpawnUnder3D(parent EntityRef, template TemplateRef, place Vec3) EntityRef
	// Destroy removes an entity and everything that moves with it.
	Destroy(entity EntityRef)
	// SwitchScene goes to another scene, by the name of its file without .toml.
	// The global scene stays as it is. Switching to the same scene starts it
	// over. The speed goes back to 1.
	SwitchScene(name SceneRef)
	// Quit ends the game at the end of the update, as closing its window does.
	Quit()

	// Speed is how fast the time of the game goes: 1 is normal, and 0 is a pause.
	Speed() float64
	// SetSpeed changes that, up to 10. In a pause, scripts do not update and their timers and
	// animations stand still, but messages and the mouse work. What has a Realtime
	// component, and what moves with it, does not notice.
	SetSpeed(speed float64)
}

// View is what a camera shows. Its rotation does not count.
type View struct {
	Center Vec2 // in the scene, wherever the camera's parent is
	Size   Vec2 // in units
	// Pixel is how large a pixel of a SmallScreen is, in units, or 0 if the game has
	// none and nothing has to be on whole pixels. It is for placing a camera exactly.
	// Game logic should not depend on it.
	Pixel float64
}

// Snapshot is everything that survives a script reload or a game restart.
type Snapshot struct {
	Script string  // the name from Script.ScriptName
	Fields []Field // exported fields
	State  []byte  // from Stateful.SaveState; nil when not implemented
	Timers []Timer // what it waits for
}

// Timer is a message that a script gets later.
type Timer struct {
	Left    float64 // seconds
	Type    string
	Message Value
}

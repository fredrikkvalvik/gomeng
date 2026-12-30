// Package api holds the types that cross between the engine and scripts.
// It is always compiled code. In dev builds, interpreted scripts reach it
// through the symbol table in engine/scripting, so keep it small and list any
// new exported name there.
package api

// Color is a color with how much of it there is to see, each from 0 to 1.
type Color struct{ R, G, B, A float64 }

// Mix returns the color that is a part t of the way to another.
func (c Color) Mix(to Color, t float64) Color {
	return Color{c.R + (to.R-c.R)*t, c.G + (to.G-c.G)*t, c.B + (to.B-c.B)*t, c.A + (to.A-c.A)*t}
}

// Entity is an entity in the running game. Keep its Ref, not the Entity itself,
// from one update to the next: it may be gone by then.
type Entity interface {
	// Ref points to the entity, and never changes.
	Ref() EntityRef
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

	// InGroup says if the entity is in a group, such as enemy.
	InGroup(group string) bool
	JoinGroup(group string)
	LeaveGroup(group string)

	// Parent returns what the entity moves with, or false if that is nothing.
	Parent() (Entity, bool)
	// Children returns the entities whose parent this is, in the order of the scene.
	Children() []Entity
	// Child returns the first entity with a name that moves with this one, or
	// false if there is none.
	Child(name string) (Entity, bool)

	// Covers returns two corners of what the entity shows, the top left and the
	// bottom right, without its children. They count from the same place as its
	// Position, and are both the same as that if it shows nothing. On a Projection only
	// their distance counts: it is the size on the picture.
	Covers() (first, last Vec2)
	// Covers3D is like Covers for a 3D entity, and for its shapes and models: it returns
	// the least and the most of each number of the places in them. They count from the
	// same place as the Position of its Transform3D.
	Covers3D() (first, last Vec3)

	// Game is for packages with a system: see script.Loaded.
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
	// Find returns the entity with a name, or false if there is none. It is for
	// what there is one of. If there are more, it returns the first and warns.
	Find(name string) (Entity, bool)
	// Group returns all entities in a group. Do not keep them: ask again in the
	// next update, or keep their Refs.
	Group(group string) []Entity

	// KeyHeld says if a key is down now. Behind an open Window none is, and a key
	// that was pressed in a Window counts for the others only when it is pressed
	// again.
	KeyHeld(key Key) bool
	// Held says if the user holds a key of an action, such as jumping. The game lists its
	// actions in data/actions.toml. As for keys, an open Window matters, and a click on a
	// Button is no action.
	Held(action ActionRef) bool
	// Axis turns two actions into a number: -1 for the first, 1 for the second, and 0 for
	// neither or both.
	Axis(less, more ActionRef) float64
	// Direction turns four actions into a direction, which is never longer than 1.
	Direction(left, right, up, down ActionRef) Vec2
	// Pointer says where the mouse is.
	Pointer() Pointer
	// At returns everything that can be seen or touched at a position, the topmost
	// first. The position is one that the script's own entity could have. The 3D world is
	// behind everything else.
	At(position Vec2) []Entity
	// View is the part of the scene that the 2D camera shows now.
	View() View
	// OnScreen returns where a place in the 3D world is on the game's screen, in pixels as
	// for something Fixed, but it can be beside the screen. It returns false for what is
	// behind the camera, and without a camera that fills the screen.
	OnScreen(place Vec3) (Vec2, bool)
	// Ray returns the line into the 3D world that is seen at a point on the game's screen,
	// in pixels as for something Fixed. That of the mouse is in Pointer. It returns false
	// without a camera that fills the screen.
	Ray(at Vec2) (Ray, bool)
	// Hits returns everything in the 3D world that a line meets, the closest first. An
	// entity counts with what it shows, and with its Area. What is hidden does not count.
	Hits(ray Ray) []Hit
	// Convert turns a position as one entity has it into the same place as another
	// has it. The entities can have different parents, and one can be
	// Fixed to the screen while the other is in the world. It returns false if one of
	// them is gone, or if something is flat, so that there is no answer.
	//
	// What is flat in the 3D world has a position as well: on its plane, where the camera
	// sees it. There is no answer without a camera, or if it looks past the plane.
	Convert(position Vec2, from, to EntityRef) (Vec2, bool)
	// Convert3D turns a place as one 3D entity has it into the same place as another has
	// it. An empty reference stands for something without a parent, so that is how
	// to get a place in the world.
	Convert3D(place Vec3, from, to EntityRef) (Vec3, bool)
	// Inside turns a position of the script's own entity into the same place as its
	// children have it, and its Map. So it says which cell was clicked. It returns
	// false if the entity is flat.
	Inside(position Vec2) (Vec2, bool)
	// SelectButton moves to a button in a Menu, by its entity.
	SelectButton(button EntityRef)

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

	// SaveGame saves everything that runs, at the end of the update, under a name
	// of a to z, digits, - and _. Animations jump to their end first. The game needs
	// an ID in its settings.
	SaveGame(name string)
	// LoadGame goes on with a saved game, at the end of the update. If that fails, all
	// scripts get a GameNotLoaded.
	LoadGame(name string)
	// HasGame says if there is a saved game with that name.
	HasGame(name string) bool
	DeleteGame(name string)
	// StoreValue keeps a value until the next time the game runs. Scripts use Store.
	StoreValue(name string, v Value)
	// StoredValue returns it, or false if there is none. Scripts use Recall.
	StoredValue(name string) (Value, bool)

	// Speed is how fast the time of the game goes: 1 is normal, and 0 is a pause.
	Speed() float64
	// SetSpeed changes that, up to 10. In a pause, scripts do not update and their timers and
	// animations stand still, but messages and the mouse work. What has a Realtime
	// component, and what moves with it, does not notice.
	SetSpeed(speed float64)

	// Play plays a sound once, from the path of a WAV or OGG file in the game's
	// directory.
	Play(path SoundRef)
	// PlaySound plays a sound with settings, and returns its ID. The ID is empty if
	// there are so many sounds already that this one would not be heard.
	PlaySound(sound Sound) (id string)
	// Sound returns a copy of a sound that plays, or false if it is over.
	Sound(id string) (Sound, bool)
	// SetSound changes the volume, pitch, side, group and fade of a sound that plays.
	SetSound(id string, sound Sound)
	// StopSound ends a sound, as slowly as its Fade says.
	StopSound(id string)
	// GroupVolume returns what the scene has set with SetGroupVolume, or 1.
	GroupVolume(group string) float64
	// SetGroupVolume changes how loud all sounds in a group are, from 0 to 1, over some
	// seconds. A Music is in the group "music". It counts for as long as the scene
	// runs.
	SetGroupVolume(group string, volume, seconds float64)
	// Volume returns the player's setting for how loud everything is, from 0 to 1:
	// music for the group "music", and sounds for all else.
	Volume() (sounds, music float64)
	// SetVolume changes that. It is remembered until the next time the game runs.
	SetVolume(sounds, music float64)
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

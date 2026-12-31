package api

// These are the parts of the engine itself that packages can use. Game.System finds them like
// a system, by the type of the interface.

// Running says how the scenes run.
type Running interface {
	// Speed is how fast time goes for an entity: that of the game, or 1 if the entity is
	// Realtime. It is 0 for what stands still in a pause. An empty reference stands for
	// the game.
	Speed(of EntityRef) float64
	// Run names the run of the scene that an entity is in. When the scene starts over, its
	// entities have the same references, but the run is another one. It is empty if the
	// entity is gone. An empty reference stands for the current scene.
	Run(of EntityRef) string
	// IsGlobal says if an entity is in the global scene, which stays when others come and
	// go.
	IsGlobal(entity EntityRef) bool
}

// Disk keeps bytes until the next time the game runs, in files on the player's computer. A
// name is a folder and a file in it, such as "sound/volume", each with only the letters a to
// z, digits, - and _. A package has a folder with its own name.
//
// Each method says if it has worked. If not, the log says why. A name that cannot be one stops
// the script. The game needs a PlayerFolder in its settings. In previews and tests, nothing gets to the
// player's own files.
type Disk interface {
	// Write replaces what is there under a name.
	Write(name string, content []byte) bool
	// Read returns what was written, or false if there is nothing.
	Read(name string) ([]byte, bool)
	// Delete makes sure that there is nothing.
	Delete(name string) bool
}

// Audio knows the files of sounds. What is to be heard is up to the systems: see Voice.
type Audio interface {
	// Length returns how many seconds a WAV or OGG file of the game has. It is false if it
	// cannot be played, and then the log says why, or if there is none.
	Length(file SoundRef) (seconds float64, ok bool)
}

// Input is what the user holds down now, and where the mouse is, as an entity can know it: an
// open Window keeps that from what is not in it. The package input has it for scripts.
type Input interface {
	// Held says if a key of an action is down. A click on a Button is no action.
	Held(on EntityRef, action ActionRef) bool
	// KeyHeld says if a key is down. If there is no such key, the script stops.
	KeyHeld(on EntityRef, key Key) bool
	Pointer(on EntityRef) Pointer
}

// Screen is what the player sees, and where it is. The package view has it for scripts, and
// says what each of these does.
type Screen interface {
	View() View
	// At is for a position as the entity on has it, and so is Inside.
	At(on EntityRef, position Vec2) []Entity
	Inside(on EntityRef, position Vec2) (Vec2, bool)
	Convert(position Vec2, from, to EntityRef) (Vec2, bool)
	Convert3D(place Vec3, from, to EntityRef) (Vec3, bool)
	OnScreen(place Vec3) (Vec2, bool)
	Ray(at Vec2) (Ray, bool)
	Hits(ray Ray) []Hit
}

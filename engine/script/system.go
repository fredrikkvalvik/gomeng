package script

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/icon"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// These are for packages that bring a system of their own.
type (
	// System is any state that the engine keeps for each game that runs, such as the physics
	// of all entities. What it does depends on which of these methods it has:
	//
	//	// AfterScripts lets dt seconds of the game pass, after every update of the scripts.
	//	// In a pause it is not called.
	//	AfterScripts(game script.Game, dt float64)
	//
	//	// AfterUpdate lets dt seconds of the player's time pass, once at the end of every
	//	// update, also in a pause.
	//	AfterUpdate(game script.Game, dt float64)
	//
	//	// Hear gets what the engine tells the scripts when it happens, such as a Pressed,
	//	// also if no script handles it. It is about the entity on, which can be empty. What
	//	// scripts and systems send does not come here.
	//	Hear(game script.Game, on script.EntityRef, message any)
	//
	//	// Sounds returns what is to be heard now. The engine asks after every update, and
	//	// plays what all systems say. In previews it does not ask.
	//	Sounds() []script.Voice
	//
	//	// Pictures returns what is to be seen now, besides the entities. The engine asks at
	//	// the end of every update, also in previews, and draws what all systems say.
	//	Pictures() []script.Picture
	//
	//	// Pictures3D is Pictures for the 3D world.
	//	Pictures3D() []script.Picture3D
	//
	//	// Overlays lists what the user of the editor can see over the game. The engine asks
	//	// once, and calls the Draw of those that are turned on. In a finished game it does
	//	// not.
	//	Overlays() []script.Overlay
	//
	// If it is Stateful too, what it keeps survives a reload of the scripts.
	System = api.System
	// Loader makes a system for every game that runs. NewHost takes it.
	Loader = api.Loader
	// InGame is what is in a running game: the Context of a script, an Entity or the Game
	// itself. Functions of packages take it if they are about the game.
	InGame = api.InGame
	// Subject is the Context of a script or any Entity. Functions of packages take it if they
	// are about that entity.
	Subject = api.Subject
	// Game is the running game as systems see it.
	Game = api.Game
	// Voice is a sound that is to be heard, for the Sounds of a system. The package sound
	// makes them.
	Voice = api.Voice
	// Picture is something to be seen that is no entity, for the Pictures of a system.
	Picture = api.Picture
	// Picture3D is a Picture in the 3D world, for the Pictures3D of a system.
	Picture3D = api.Picture3D
)

// These are parts of the engine that packages can use. Loaded finds them, as it finds systems:
//
//	speed := script.Loaded[script.Running](game).Speed(on)
type (
	// Running says how the scenes run.
	Running = api.Running
	// Disk keeps bytes until the next time the game runs. The package saves is made of it.
	Disk = api.Disk
	// Audio knows the files of sounds.
	Audio = api.Audio
	// Input is what the user holds down now. The package input has it for scripts.
	Input = api.Input
	// Screen is what the player sees, and where it is. The package view has it for scripts.
	Screen = api.Screen
)

// NewLoader returns what a game gives to NewHost to have a system. make is called once for
// every game that runs, and again when the scripts reload.
func NewLoader[T System](make func() T) Loader {
	return api.NewLoader(reflect.TypeFor[T](), func() System { return make() })
}

// Loaded returns the system of a type, or a part of the engine, in the game that something is
// in. If the game does not load it, the script stops.
func Loaded[T System](in InGame) T {
	found, ok := in.Game().System(reflect.TypeFor[T]()).(T)
	if !ok {
		typ := reflect.TypeFor[T]()
		if typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		panic(fmt.Sprintf("the game does not load the system %v: give it to script.NewHost in Host", typ))
	}
	return found
}

// ComponentOption says something more about a component, for RegisterComponent.
type ComponentOption func(*api.ComponentType)

// WithIcon gives a component an icon in the editor.
func WithIcon(i icon.Icon) ComponentOption {
	return func(c *api.ComponentType) { c.Icon = i.Name() }
}

// RegisterComponent makes a struct available as a component. Call it from init, once per
// type, in a package that calls Compile. Its name in files and in the editor is that of the
// package and the type, such as physics2d.Body. fresh returns what a new one begins with.
//
// The fields are numbers, texts, true or false, Vec2, Vec3 and the names of files. Tags can
// say between which values a number is: least, above and most, and whole.
//
//	Weight float64 `above:"0" most:"100"`
//
// Options such as WithIcon say more about it.
func RegisterComponent[T any](fresh func() T, options ...ComponentOption) {
	typ := reflect.TypeFor[T]()
	start := fresh()
	fields, err := value.ComponentFields(typ)
	var starts []api.Field
	if err == nil {
		starts, err = value.Fields(&start)
	}
	if err != nil {
		panic(fmt.Sprintf("script: component %v: %v", typ, err))
	}
	described := api.ComponentType{Name: api.MustComponentName(typ.String()), Fields: fields, Fresh: starts, In: value.NameOf(typ)}
	for _, option := range options {
		option(&described)
	}
	api.RegisterComponent(api.Component{
		ComponentType: described,
		Type:          typ,
		Path:          typ.PkgPath(),
		Make: func() any {
			c := fresh()
			return &c
		},
	})
}

// Compile lists the functions and types of a package that scripts use, and makes the package
// stay compiled in dev builds. Call it from init. A type is given as a value of it, such as
// Settings{}. The functions can have types of Go, of this package and of packages that call
// Compile, but not a Context: they take a Subject or an InGame.
//
// Such a package has components and systems, but no scripts. It registers its data as a game
// does, and names the references to that, see Ref.
func Compile(all ...any) { api.Compile(all...) }

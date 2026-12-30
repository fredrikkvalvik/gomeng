package script

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// These are for packages that bring a system of their own.
type (
	// System gives components a meaning, for all entities at once. If it is Stateful too,
	// what it keeps survives a reload of the scripts, and is in saved games.
	System = api.System
	// Loader makes a system for every game that runs. NewHost takes it.
	Loader = api.Loader
	// Subject is the Context of a script or any Entity. Functions of a package that stays
	// compiled take this instead of a Context.
	Subject = api.Subject
	// Game is the running game as systems see it.
	Game = api.Game
)

// NewLoader returns what a game gives to NewHost to have a system. make is called once for
// every game that runs, and again when the scripts reload.
func NewLoader[T System](make func() T) Loader {
	return api.NewLoader(reflect.TypeFor[T](), func() System { return make() })
}

// Loaded returns the system of a type in the game that something is in, which is a Subject
// or a Game. If the game does not load it, the script stops.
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

// RegisterComponent makes a struct available as a component. Call it from init, once per
// type, in a package that calls Compile. Its name in files and in the editor is that of the
// package and the type, such as physics2d.Body. fresh returns what a new one begins with.
//
// The fields are numbers, texts, true or false, Vec2, Vec3 and the names of files. Tags can
// say between which values a number is: least, above and most, and whole.
//
//	Weight float64 `above:"0" most:"100"`
func RegisterComponent[T any](fresh func() T) {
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
	api.RegisterComponent(api.Component{
		ComponentType: api.ComponentType{Name: typ.String(), Fields: fields, Fresh: starts},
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
// Compile, but not a Context: they take a Subject.
func Compile(all ...any) { api.Compile(all...) }

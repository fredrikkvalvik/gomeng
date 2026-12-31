package api

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
)

// System is any state that the engine keeps for each game that runs, such as the physics of
// all entities. What it does depends on which of these methods it has:
//
//	// AfterScripts lets dt seconds of the game pass, after every update of the scripts. In
//	// a pause it is not called.
//	AfterScripts(game Game, dt float64)
//
//	// AfterUpdate lets dt seconds of the player's time pass, once at the end of every
//	// update, also in a pause.
//	AfterUpdate(game Game, dt float64)
//
//	// Hear gets what the engine tells the scripts when it happens, such as a Pressed, also
//	// if no script handles it. It is about the entity on, which can be empty. What scripts
//	// and systems send does not come here.
//	Hear(game Game, on EntityRef, message any)
//
//	// Sounds returns what is to be heard now. The engine asks after every update, and plays
//	// what all systems say. In previews it does not ask.
//	Sounds() []Voice
//
//	// Pictures returns what is to be seen now, besides the entities. The engine asks at the
//	// end of every update, also in previews, and draws what all systems say.
//	Pictures() []Picture
//
//	// Pictures3D is Pictures for the 3D world.
//	Pictures3D() []Picture3D
//
//	// Overlays lists what the user of the editor can see over the game. The engine asks once,
//	// and calls the Draw of those that are turned on. In a finished game it does not.
//	Overlays() []Overlay
//
// One that has SaveState and LoadState, like a script, keeps its state over a reload.
type System any

// Loader makes a system for every game that runs. Previews and tests have games of their
// own.
type Loader struct {
	typ  reflect.Type
	make func() System
}

// NewLoader returns a loader for systems of a type. Packages use script.NewLoader.
func NewLoader(typ reflect.Type, make func() System) Loader { return Loader{typ, make} }

// Type is that of the systems. It finds them.
func (l Loader) Type() reflect.Type { return l.typ }

// Name is that of the type, with the path of its package.
func (l Loader) Name() string { return NameOf(l.typ) }

// NameOf returns the name of a type, or of what it points to, with the path of its package.
func NameOf(typ reflect.Type) string {
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	return typ.PkgPath() + "." + typ.Name()
}

// Make returns a new system.
func (l Loader) Make() System { return l.make() }

// InGame is what is in a running game: the Context of a script, an Entity or the Game itself.
// Functions of packages take it if they are about the game.
type InGame interface{ Game() Game }

// Subject is the Context of a script or any Entity. Functions of packages take it if they are
// about that entity.
type Subject interface {
	InGame
	Ref() EntityRef
}

// Game is the running game as systems see it.
type Game interface {
	// Entity returns what a reference points to, or false if that is gone or nothing.
	Entity(ref EntityRef) (Entity, bool)
	// Send gives a message to the scripts on an entity. It arrives in the next update,
	// before they do anything else, unless the scene of the entity ends before that. Nothing
	// has to handle it.
	Send(to EntityRef, message any)
	// Each calls do with all that is wanted, until it returns false: first in the current
	// scene, then in the global one. component is nil for a script. Use script.All.
	Each(wanted Wanted, do func(on Entity, component any) (more bool))
	// One returns the first of them, or false if there is none. It warns if its scene has
	// more. Use script.Find.
	One(wanted Wanted) (Entity, bool)
	// Add makes an entity that has only a script, by its name. Use the Add of a Preview.
	Add(script string, position Vec2) EntityRef
	// System returns the system of a type that the game loads, or the part of the engine
	// that is the interface of that type, such as Running. It is nil if there is none.
	// Packages use script.Loaded.
	System(typ reflect.Type) System
	// Game returns the game itself, so that it is an InGame too.
	Game() Game
}

// Wanted is what to look for among entities: a script, or else a component.
type Wanted struct {
	Script    string // the ScriptName
	Component any    // a value of its type
}

// InGameWrapper and SubjectWrapper let the interpreted Context of a script be an InGame and a
// Subject. Their form is that of Yaegi.
type (
	InGameWrapper struct {
		IValue any
		WGame  func() Game
	}
	SubjectWrapper struct {
		IValue any
		WRef   func() EntityRef
		WGame  func() Game
	}
)

func (w InGameWrapper) Game() Game { return w.WGame() }

func (w SubjectWrapper) Ref() EntityRef { return w.WRef() }

func (w SubjectWrapper) Game() Game { return w.WGame() }

// Component is what a package has registered.
type Component struct {
	ComponentType
	Type reflect.Type // of the struct
	Path string       // of the package
	// Make returns a pointer to a new one.
	Make func() any
}

var components []Component

// RegisterComponent makes a type of component available. Packages use
// script.RegisterComponent.
func RegisterComponent(c Component) {
	for _, other := range components {
		if other.Name == c.Name {
			panic(fmt.Sprintf("script: two components are named %s: in %s and in %s", c.Name, other.Path, c.Path))
		}
	}
	components = append(components, c)
}

// Components returns the components of all packages in the program.
func Components() []Component { return components }

// ComponentTypes describes them, for the editor.
func ComponentTypes() []ComponentType {
	var types []ComponentType
	for _, c := range components {
		types = append(types, c.ComponentType)
	}
	return types
}

// compiled has what packages have given to Compile, and compiledPaths those packages.
var (
	compiled      []any
	compiledPaths = map[string]bool{}
)

// Compile lists the functions and types of a package that stays compiled in dev builds.
// Packages use script.Compile.
func Compile(all ...any) {
	var paths []string
	for _, one := range all {
		path, _, err := Exported(one)
		if err != nil {
			panic("script.Compile: " + err.Error())
		}
		paths = append(paths, path)
	}
	compiled = append(compiled, all...)
	for _, path := range paths {
		compiledPaths[path] = true
	}
}

// Compiled returns everything that has been given to Compile.
func Compiled() []any { return compiled }

// Exported returns the package and the name of a function or a type, which is given as one
// value of it, or as a nil pointer if it is an interface.
func Exported(one any) (path, name string, err error) {
	v := reflect.ValueOf(one)
	switch {
	case !v.IsValid():
		return "", "", fmt.Errorf("nil has no type")
	case v.Kind() == reflect.Func && v.Type().Name() == "":
		if v.IsNil() {
			return "", "", fmt.Errorf("a nil function has no name")
		}
		path, name := nameOfFunc(v)
		if !isExported(name) {
			return "", "", fmt.Errorf("%s.%s is not a function with a name that others can use", path, name)
		}
		return path, name, nil
	}
	typ := TypeGiven(one)
	if typ.PkgPath() == "" || !isExported(typ.Name()) {
		return "", "", fmt.Errorf("%v is not a type with a name that others can use", typ)
	}
	return typ.PkgPath(), typ.Name(), nil
}

// nameOfFunc returns the package that a function is written in, and its name there.
func nameOfFunc(f reflect.Value) (path, name string) {
	full := runtime.FuncForPC(f.Pointer()).Name() // example.com/a/b.Name
	folder := strings.LastIndex(full, "/") + 1
	last, name, _ := strings.Cut(full[folder:], ".")
	// Go writes the dots in the last part of a path like this.
	return full[:folder] + strings.ReplaceAll(last, "%2e", "."), name
}

// IsCompiled says if a package calls Compile. Ask when all packages have registered what they
// bring.
func IsCompiled(path string) bool { return compiledPaths[path] }

// IsFromCompiled says if a function is written in a package that calls Compile. Interpreted code
// must not ask, because the functions that it gives to compiled code stay in memory.
func IsFromCompiled(function any) bool {
	path, _ := nameOfFunc(reflect.ValueOf(function))
	return IsCompiled(path)
}

// TypeGiven returns the type that a value stands for in Compile.
func TypeGiven(one any) reflect.Type {
	typ := reflect.TypeOf(one)
	if typ.Kind() == reflect.Pointer {
		return typ.Elem()
	}
	return typ
}

// isExported says if a name begins with a capital, and is not of a method, of a function in
// another or of something generic.
func isExported(name string) bool {
	return name != "" && name[0] >= 'A' && name[0] <= 'Z' && !strings.ContainsAny(name, ".[(")
}

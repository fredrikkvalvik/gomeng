//go:build dev

package scripting

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/traefik/yaegi/v2/vm"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filewatch"
)

// These are what interpreted code gets instead of the functions in api. It only calls them
// if it is in the wrong place, or in a package that was not there when the game was built.

func refuseLoader(reflect.Type, func() api.System) api.Loader {
	panic("a system belongs in a package that calls script.Compile")
}

func refuseComponent(c api.Component) {
	panic(fmt.Sprintf("the running game does not have the component %s: start the game again, or put it in a package that calls script.Compile", c.Name))
}

func refuseCompile(...any) { panic(notBuilt) }

const notBuilt = "the scripts use a compiled package that the running game does not have: start the game again"

// modesFor says how the packages run that the scripts of the game in dir use. What only
// compiled packages use is not interpreted either: it can be large, and it may do what
// interpreted code cannot.
func modesFor(dir string) (map[string]vm.Mode, error) {
	compiled, err := compiledPackages()
	if err != nil {
		return nil, err
	}
	modes := maps.Clone(compiled)
	code := filewatch.CodeOf(context.Background(), dir)
	for _, path := range code.Compiled {
		if modes[path] != vm.ModeNative {
			return nil, errors.New(notBuilt)
		}
	}
	for _, path := range code.Beneath {
		modes[path] = vm.ModeNative
	}
	return modes, nil
}

// Guard runs compiled code that may have functions of the scripts, such as a system that got
// one in its settings. If one of those fails, that is a panic here, as in a release build.
// Without this, the interpreter ends the goroutine, and with it the game.
//
//go:noinline
func Guard(run func()) { run() }

var guardName = runtime.FuncForPC(reflect.ValueOf(Guard).Pointer()).Name()

// failed gets the panics of scripts that the engine has not called itself: in a Guard, and
// in goroutines of their own.
func failed(problem any) {
	callers := make([]uintptr, 200)
	frames := runtime.CallersFrames(callers[:runtime.Callers(1, callers)])
	for more := true; more; {
		var frame runtime.Frame
		if frame, more = frames.Next(); frame.Function == guardName {
			panic(problem)
		}
	}
	slog.Error("script failed in a goroutine", "error", problem)
}

// compiledPackages gives the interpreter the packages that called script.Compile, and says
// which packages it does not interpret.
var compiledPackages = sync.OnceValues(func() (map[string]vm.Mode, error) {
	modes := map[string]vm.Mode{apiPath: vm.ModeNative}
	packages := map[string]*vm.Package{}
	for _, one := range api.Compiled() {
		path, name, err := api.Exported(one)
		if err != nil {
			return nil, err
		}
		p := packages[path]
		if p == nil {
			p = &vm.Package{Path: path, Funcs: map[string]reflect.Value{}, Types: map[string]reflect.Type{}, Vars: map[string]reflect.Value{}}
			packages[path], modes[path] = p, vm.ModeNative
		}
		if v := reflect.ValueOf(one); v.Kind() == reflect.Func && v.Type().Name() == "" {
			p.Funcs[name] = v
		} else {
			p.Types[name] = api.TypeGiven(one)
		}
	}
	own := ownModules()
	for _, one := range api.Compiled() {
		if err := checkShared(one, func(typ reflect.Type) bool {
			_, compiled := modes[typ.PkgPath()]
			return compiled || !own(typ.PkgPath())
		}); err != nil {
			return nil, err
		}
	}
	for _, p := range packages {
		vm.RegisterNativePackage(p)
	}
	return modes, nil
})

// ownModules returns what says if a package is in a module, and not one of Go itself.
func ownModules() func(path string) bool {
	info, ok := debug.ReadBuildInfo()
	return func(path string) bool {
		if !ok {
			return false
		}
		in := func(m *debug.Module) bool { return path == m.Path || strings.HasPrefix(path, m.Path+"/") }
		if in(&info.Main) {
			return true
		}
		for _, m := range info.Deps {
			if in(m) {
				return true
			}
		}
		return false
	}
}

// checkShared looks at the types that scripts meet when they use something of a compiled
// package. Those of an interpreted package exist twice, and the scripts have the other one.
func checkShared(one any, shared func(reflect.Type) bool) error {
	path, name, err := api.Exported(one)
	if err != nil {
		return err
	}
	seen := map[reflect.Type]bool{}
	var look func(typ reflect.Type) error
	look = func(typ reflect.Type) error {
		if typ == nil || seen[typ] {
			return nil
		}
		seen[typ] = true
		if typ.PkgPath() != "" {
			if shared(typ) {
				return nil // if scripts use it, it is listed itself
			}
			if typ.String() == "script.Context" {
				return fmt.Errorf("%s.%s has a script.Context: a compiled package takes a script.Subject or a script.InGame", path, name)
			}
			return fmt.Errorf("%s.%s has a %v: its package must call script.Compile too", path, name, typ)
		}
		return lookInside(typ, look)
	}
	typ := api.TypeGiven(one)
	seen[typ] = true
	if err := lookInside(typ, look); err != nil {
		return err
	}
	// The methods of a pointer are all there are.
	if typ.Name() != "" && typ.Kind() != reflect.Interface {
		typ = reflect.PointerTo(typ)
	}
	for method := range typ.Methods() {
		if err := look(method.Type); err != nil {
			return err
		}
	}
	return nil
}

// lookInside calls look with the types that a type is made of.
func lookInside(typ reflect.Type, look func(reflect.Type) error) error {
	var parts []reflect.Type
	switch typ.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Chan:
		parts = append(parts, typ.Elem())
	case reflect.Map:
		parts = append(parts, typ.Key(), typ.Elem())
	case reflect.Func:
		for in := range typ.Ins() {
			parts = append(parts, in)
		}
		for out := range typ.Outs() {
			parts = append(parts, out)
		}
	case reflect.Struct:
		for f := range typ.Fields() {
			if f.IsExported() {
				parts = append(parts, f.Type)
			}
		}
	}
	for _, part := range parts {
		if err := look(part); err != nil {
			return err
		}
	}
	return nil
}

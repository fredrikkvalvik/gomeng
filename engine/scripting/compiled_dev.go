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
	"sync"

	"github.com/traefik/yaegi/v2/vm"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filewatch"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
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
func modesFor(dir paths.OnDisk) (map[string]vm.Mode, error) {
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
	if err := checkPackages(); err != nil {
		return nil, err
	}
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
	for _, p := range packages {
		vm.RegisterNativePackage(p)
	}
	return modes, nil
})

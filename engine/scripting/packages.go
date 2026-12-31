package scripting

import (
	"fmt"
	"reflect"
	"runtime/debug"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

const apiPath = "github.com/fredrikkvalvik/gomeng/engine/api"

// checkPackages finds what cannot go from the packages that call script.Compile to scripts that
// are interpreted. Release builds refuse it too, so that both say the same about a package.
func checkPackages() error {
	own := ownModules()
	shared := func(typ reflect.Type) bool { return api.IsCompiled(typ.PkgPath()) || !own(typ.PkgPath()) }
	for _, one := range api.Compiled() {
		path, name, err := api.Exported(one)
		if err != nil {
			return err
		}
		if err := checkShared(path+"."+name, api.TypeGiven(one), shared); err != nil {
			return err
		}
	}
	brought := script.Bring()
	if len(brought.Scripts) > 0 {
		return fmt.Errorf("the script %s is in a package that calls script.Compile, which has systems and components: put it in another package", brought.Scripts[0])
	}
	for _, d := range brought.Data {
		if err := checkShared(api.NameOf(d.Type), d.Type, shared); err != nil {
			return err
		}
	}
	return nil
}

// ownModules returns what says if a package is in a module, and not one of Go itself.
func ownModules() func(path string) bool {
	info, ok := debug.ReadBuildInfo()
	return func(path string) bool {
		if path == apiPath || !ok {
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

// checkShared looks at the types that scripts meet when they use a function or a type of a
// compiled package. Those of an interpreted package exist twice, and the scripts have the
// other one.
func checkShared(name string, given reflect.Type, shared func(reflect.Type) bool) error {
	seen := map[reflect.Type]bool{given: true}
	var look func(typ reflect.Type) error
	look = func(typ reflect.Type) error {
		if typ == nil || seen[typ] {
			return nil
		}
		seen[typ] = true
		if typ.PkgPath() != "" {
			switch {
			case shared(typ):
				return nil // if scripts use it, it is listed itself
			case typ.String() == "script.Context":
				return fmt.Errorf("%s has a script.Context: a compiled package takes a script.Subject or a script.InGame", name)
			case isRef(typ):
				return fmt.Errorf("%s has a %v: give that a name in its package, as in type ThingRef struct{ script.Ref[Thing] }", name, typ)
			}
			return fmt.Errorf("%s has a %v: its package must call script.Compile too", name, typ)
		}
		return lookInside(typ, look)
	}
	if err := lookInside(given, look); err != nil {
		return err
	}
	// The methods of a pointer are all there are.
	typ := given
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

// isRef says if a type is a script.Ref without a name of its own.
func isRef(typ reflect.Type) bool { return strings.HasPrefix(typ.String(), "script.Ref[") }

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
			// A named reference has a Ref in it. Scripts call only the methods of that.
			if f.IsExported() && !(f.Anonymous && isRef(f.Type)) {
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

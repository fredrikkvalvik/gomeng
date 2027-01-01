// Package script is what game scripts import.
//
// The same source runs in both modes: Yaegi interprets it in dev builds, and
// it is compiled in release builds.
package script

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Vec2 is a 2D point or direction. Positions are in units of the world, or in
// pixels of the game's screen on what is Fixed.
type Vec2 = api.Vec2

// Vec3 is a place or a direction in three dimensions. X goes to the right, Y up, and Z
// towards the viewer. One unit is a metre.
type Vec3 = api.Vec3

// Ray is a line that begins somewhere in the 3D world and goes on in one direction.
type Ray = api.Ray

// Hit is an entity that a Ray meets.
type Hit = api.Hit

// Script is a behaviour attached to an entity.
type Script interface {
	// ScriptName identifies the script type in scenes and saves. Renaming the
	// Go type is safe; changing this name is not.
	ScriptName() string
}

// Starter is implemented by scripts that need to run code once, before the
// first Update. It is not called again after a reload.
type Starter interface {
	Start(ctx Context)
}

// Updater is implemented by scripts that do something all the time. dt is the seconds since
// the last call.
type Updater interface {
	Update(ctx Context, dt float64)
}

// Stateful is implemented by scripts with state beyond their exported fields.
// The data can be in any format; Encode and Decode are the easy choice.
type Stateful interface {
	SaveState() ([]byte, error)
	LoadState(data []byte) error
}

// Encode turns a value into bytes with gob. Gob skips unexported fields.
func Encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(v)
	return buf.Bytes(), err
}

// Decode fills the value v points to from bytes made by Encode.
func Decode(data []byte, v any) error {
	return gob.NewDecoder(bytes.NewReader(data)).Decode(v)
}

var registry = map[api.ScriptName]func() Script{}

// nameOf returns the name of a script, which is plain text only where a game says it.
func nameOf(s Script) api.ScriptName { return api.NewScriptName(s.ScriptName()) }

// Register makes a script type available. Call it from init, once per script.
func Register(create func() Script) {
	made := create()
	name := nameOf(made)
	if !name.IsSet() {
		panic("script: ScriptName is empty")
	}
	if _, has := reflect.TypeOf(made).MethodByName("Update"); has {
		if _, ok := made.(Updater); !ok {
			panic(fmt.Sprintf("script: Update of %s must be Update(ctx script.Context, dt float64)", name))
		}
	}
	checkOverlay(made)
	if other, taken := registry[name]; taken {
		panic(fmt.Sprintf("script: two scripts are named %s: %s and %s", name, fullName(reflect.TypeOf(other()).Elem()), fullName(reflect.TypeOf(made).Elem())))
	}
	if typ := reflect.TypeOf(made); typ.Kind() == reflect.Pointer {
		if t, taken := dataTables[typ.Elem()]; taken {
			panic(bothKinds(typ.Elem(), name, t.name))
		}
	}
	registry[name] = create
}

// fullName returns the name of a type with the path of its package, to find it by.
func fullName(typ reflect.Type) string {
	if typ.PkgPath() == "" {
		return typ.String()
	}
	return typ.PkgPath() + "." + typ.Name()
}

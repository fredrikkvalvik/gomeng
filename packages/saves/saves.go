// Package saves keeps values until the next time the game runs, such as a record, what the
// player has unlocked, or how far they have come:
//
//	type Progress struct {
//		Level int
//		Gold  int
//	}
//
//	saves.Store(ctx, "progress", Progress{Level: 3, Gold: 120})
//
//	var p Progress
//	if saves.Recall(ctx, "progress", &p) {
//		...
//	}
//
// The game says itself what matters, and makes its scene from that. Each name is a file on the
// player's computer. The game needs a PlayerFolder in its settings.
//
// It is made of script.Disk, which another package can use to keep things in its own way.
package saves

// It does not call script.Compile: compiled code cannot look into the types of scripts, which
// are interpreted in dev builds.

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

const (
	folder = "values/"
	// format is the version of the files. Raise it when old ones can no longer be read.
	format = 1
)

// Store keeps a value under a name of a to z, digits, - and _. Of a struct, only the exported
// fields are kept. It says if that worked. If not, the log says why. Another name, or a value
// that cannot be stored, stops the script.
func Store(in script.InGame, name string, v any) bool {
	plain, err := value.Of(v)
	if err != nil {
		panic(fmt.Sprintf("saves: %T cannot be stored: %v", v, err))
	}
	var file bytes.Buffer
	out := gob.NewEncoder(&file)
	if err := errors.Join(out.Encode(format), out.Encode(plain)); err != nil {
		panic(fmt.Sprintf("saves: %T cannot be stored: %v", v, err))
	}
	return script.Loaded[script.Disk](in).Write(folder+name, file.Bytes())
}

// Recall fills what into points to with the value that was stored under a name, and says if
// there was one. Fields that the stored value does not have, or that no longer fit it, stay as
// they are, so a newer version of the game can add some.
func Recall(in script.InGame, name string, into any) bool {
	if p := reflect.ValueOf(into); p.Kind() != reflect.Pointer || p.IsNil() {
		panic(fmt.Sprintf("saves: Recall needs a pointer to fill, not %T", into))
	}
	file, ok := script.Loaded[script.Disk](in).Read(folder + name)
	if !ok {
		return false
	}
	v, err := decode(file)
	if err == nil {
		err = fill(into, v)
	}
	if err != nil {
		slog.Error("stored value not used", "name", name, "error", err)
	}
	return err == nil
}

// Delete forgets the value under a name, if there is one.
func Delete(in script.InGame, name string) {
	script.Loaded[script.Disk](in).Delete(folder + name)
}

func decode(file []byte) (v api.Value, err error) {
	in, found := gob.NewDecoder(bytes.NewReader(file)), 0
	if err := in.Decode(&found); err != nil {
		return v, err
	}
	if found != format {
		return v, fmt.Errorf("it has format %d, but this version of the game reads %d", found, format)
	}
	err = in.Decode(&v)
	return v, err
}

func fill(into any, v api.Value) error {
	if v.Kind != api.KindStruct || reflect.TypeOf(into).Elem().Kind() != reflect.Struct {
		return value.Into(v, into)
	}
	for _, f := range v.Fields {
		_ = value.SetField(into, f.Name, f.Value) // it is from an older version of the game
	}
	return nil
}

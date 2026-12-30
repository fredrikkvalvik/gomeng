package engine

import (
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// part returns the part of the engine that is an interface in engine/api, for packages. It is
// nil for any other type.
func (g *game) part(typ reflect.Type) any {
	switch typ {
	case reflect.TypeFor[api.Running]():
		return running{g}
	case reflect.TypeFor[api.Disk]():
		return diskPart{g}
	case reflect.TypeFor[api.Audio]():
		return audioPart{g}
	}
	return nil
}

var (
	_ api.Running = running{}
	_ api.Disk    = diskPart{}
	_ api.Audio   = audioPart{}
)

// running is how the scenes run, as packages see it.
type running struct{ game *game }

func (r running) Speed(of api.EntityRef) float64 {
	if e := r.game.Entity(of.String()); e != nil && e.IsRealtime() {
		return 1
	}
	return r.game.speed
}

func (r running) Run(of api.EntityRef) string {
	if w := r.game.worldOf(of.String()); w != nil {
		return w.run
	}
	return ""
}

func (r running) IsGlobal(entity api.EntityRef) bool {
	w := r.game.worldOf(entity.String())
	return w != nil && w == r.game.global
}

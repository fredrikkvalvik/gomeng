package engine

import (
	"fmt"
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
	case reflect.TypeFor[api.Input]():
		return inputPart{g}
	}
	return nil
}

var (
	_ api.Running = running{}
	_ api.Disk    = diskPart{}
	_ api.Audio   = audioPart{}
	_ api.Input   = inputPart{}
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

// inputPart is what the user does, as packages see it.
type inputPart struct{ game *game }

func (p inputPart) Held(on api.EntityRef, action api.ActionRef) bool {
	e := p.game.Entity(on.String())
	return e != nil && p.game.does(action, e)
}

func (p inputPart) KeyHeld(on api.EntityRef, key api.Key) bool {
	e := p.game.Entity(on.String())
	if e == nil {
		return false
	}
	if !key.IsKey() {
		p.game.warnOnce(fmt.Sprintf("there is no key %q", key), e)
	}
	return p.game.holds(key, e)
}

func (p inputPart) Pointer(on api.EntityRef) api.Pointer {
	e := p.game.Entity(on.String())
	if e == nil {
		return api.Pointer{}
	}
	return p.game.pointerFor(e)
}

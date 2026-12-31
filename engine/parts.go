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
	case reflect.TypeFor[api.Screen]():
		return screenPart{g}
	}
	return nil
}

var (
	_ api.Running = running{}
	_ api.Disk    = diskPart{}
	_ api.Audio   = audioPart{}
	_ api.Input   = inputPart{}
	_ api.Screen  = screenPart{}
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
	if !of.IsSet() && r.game.current != nil {
		return r.game.current.run
	}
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
	if !key.IsKey() {
		panic(fmt.Sprintf("there is no key %q", key))
	}
	e := p.game.Entity(on.String())
	return e != nil && p.game.holds(key, e)
}

func (p inputPart) Pointer(on api.EntityRef) api.Pointer {
	e := p.game.Entity(on.String())
	if e == nil {
		return api.Pointer{}
	}
	return p.game.pointerFor(e)
}

// screenPart is what the player sees, as packages see it.
type screenPart struct{ game *game }

func (p screenPart) At(on api.EntityRef, position api.Vec2) []api.Entity {
	p.game.arrange()
	e := p.game.Entity(on.String())
	if e == nil {
		return nil
	}
	at, ok := p.game.toScreen(e, position)
	if !ok {
		return nil
	}
	var found []api.Entity
	for h := range p.game.under(p.game.lens(), at, p.game.pointable) {
		found = append(found, scriptEntity{h.entity, p.game})
	}
	return found
}

func (p screenPart) OnScreen(place api.Vec3) (api.Vec2, bool) {
	s, ok := p.game.mainSight()
	if !ok {
		return api.Vec2{}, false
	}
	return s.onScreen(place)
}

func (p screenPart) Ray(at api.Vec2) (api.Ray, bool) {
	s, ok := p.game.mainSight()
	if !ok {
		return api.Ray{}, false
	}
	return s.ray(at), true
}

func (p screenPart) Hits(ray api.Ray) []api.Hit {
	ray.Way = ray.Way.Unit()
	s, _ := p.game.mainSight()
	if p.game.arrange(); !p.game.in3D || ray.Way == (api.Vec3{}) {
		return nil
	}
	var hits []api.Hit
	for _, h := range p.game.inWorld(ray, s, p.game.order(p.game.lens()), p.game.pointable) {
		hits = append(hits, api.Hit{Entity: scriptEntity{h.entity, p.game}, Place: h.place, Distance: h.distance})
	}
	return hits
}

func (p screenPart) View() api.View { return p.game.view() }

func (p screenPart) Convert(position api.Vec2, from, to api.EntityRef) (api.Vec2, bool) {
	return p.game.convert(position, from.String(), to.String())
}

func (p screenPart) Convert3D(place api.Vec3, from, to api.EntityRef) (api.Vec3, bool) {
	return p.game.convert3D(place, from.String(), to.String())
}

func (p screenPart) Inside(on api.EntityRef, position api.Vec2) (api.Vec2, bool) {
	e := p.game.Entity(on.String())
	if e == nil {
		return api.Vec2{}, false
	}
	return p.game.inside(position, e)
}

package engine

import (
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// scriptEntity is an entity as scripts see it.
type scriptEntity struct {
	entity *scene.Entity
	game   *game
}

func (e scriptEntity) Ref() api.EntityRef { return entityRef(e.entity.ID()) }

// entityRef is for scripts. The engine itself uses IDs.
func entityRef(id string) api.EntityRef { return api.RefTo[api.EntityRef](id) }

func (e scriptEntity) Name() string { return e.entity.Name }

func (e scriptEntity) Position() api.Vec2 { return e.entity.Transform.Position }

func (e scriptEntity) SetPosition(p api.Vec2) {
	if by := e.entity.PlacedBy(); by != "" {
		e.game.warnOnce("a script moves an entity, but "+by+" places it", e.entity)
		return
	}
	e.entity.Transform.Position = p
}

func (e scriptEntity) Rotation() float64 { return e.entity.Transform.Rotation }

func (e scriptEntity) SetRotation(degrees float64) {
	if e.in3D() {
		return
	}
	e.entity.Transform.Rotation = degrees
	e.game.arranged = false
}

// in3D warns a script that wants to change a 3D entity in 2D.
func (e scriptEntity) in3D() bool {
	if !e.entity.Is3D() {
		return false
	}
	e.game.warnOnce("a script turns or scales an entity in 2D, but its Transform3D places it", e.entity)
	return true
}

func (e scriptEntity) Scale() api.Vec2 { return e.entity.Transform.Scale }

func (e scriptEntity) SetScale(s api.Vec2) {
	if e.in3D() {
		return
	}
	e.entity.Transform.Scale = s
	e.game.arranged = false
}

func (e scriptEntity) Layer() int { return e.entity.Transform.Layer }

func (e scriptEntity) SetLayer(layer int) { e.entity.Transform.Layer = layer }

func (e scriptEntity) Text() string {
	if texts := scene.ComponentsOf[scene.Text](e.entity); len(texts) > 0 {
		return texts[0].Text
	}
	return ""
}

func (e scriptEntity) SetText(text string) {
	texts := scene.ComponentsOf[scene.Text](e.entity)
	if len(texts) == 0 {
		e.game.warnOnce("a script sets the text of an entity that has no Text component", e.entity)
		return
	}
	if texts[0].Text != text {
		texts[0].Text = text
		e.game.arranged = false
	}
}

// component returns the entity's component whose struct has the same type as like,
// or nil.
func (e scriptEntity) component(like any) *scene.Component {
	for _, c := range e.entity.Components {
		if c.Data != nil && reflect.TypeOf(c.Data).Elem() == reflect.TypeOf(like) {
			return c
		}
	}
	return nil
}

func (e scriptEntity) Component(like any) (any, bool) {
	c := e.component(like)
	if c == nil {
		return nil, false
	}
	return reflect.ValueOf(c.Data).Elem().Interface(), true
}

func (e scriptEntity) SetComponent(to any) {
	c := e.component(to)
	if c == nil {
		e.game.warnOnce(fmt.Sprintf("a script changes the %T of an entity that has none", to), e.entity)
		return
	}
	now := reflect.ValueOf(c.Data).Elem()
	if now.Interface() == to {
		return
	}
	wanted := reflect.New(now.Type())
	wanted.Elem().Set(reflect.ValueOf(to))
	next := &scene.Component{Type: c.Type, Data: wanted.Interface()}
	err := e.game.check(next)
	if lack := e.game.fetch(next); isNew(e.game.fetch(c), lack) {
		err = errors.Join(err, lack)
	}
	if err != nil {
		e.game.warnOnce(strings.ToLower(c.Type)+" not changed: "+err.Error(), e.entity)
		return
	}
	now.Set(wanted.Elem())
	e.game.arranged = false
}

func (e scriptEntity) Map() (api.Map, bool) {
	maps := scene.ComponentsOf[scene.Tilemap](e.entity)
	if len(maps) == 0 {
		return nil, false
	}
	return scriptMap{maps[0], e}, true
}

func (e scriptEntity) Tint() api.Color { return colorOf(e.entity.Transform.Tint) }

func (e scriptEntity) SetTint(c api.Color) { e.entity.Transform.Tint = textOf(c) }

func (e scriptEntity) Hidden() bool { return e.entity.Transform.Hidden }

func (e scriptEntity) SetHidden(hidden bool) {
	e.entity.Transform.Hidden = hidden
	e.game.arranged = false
}

func (e scriptEntity) Disabled() bool {
	buttons := scene.ComponentsOf[scene.Button](e.entity)
	return len(buttons) > 0 && buttons[0].Disabled
}

func (e scriptEntity) SetDisabled(disabled bool) {
	buttons := scene.ComponentsOf[scene.Button](e.entity)
	if len(buttons) == 0 {
		e.game.warnOnce("a script disables or enables an entity that has no Button component", e.entity)
		return
	}
	buttons[0].Disabled = disabled
}

func (e scriptEntity) InGroup(group string) bool { return e.entity.Transform.InGroup(group) }

func (e scriptEntity) JoinGroup(group string) {
	if t := &e.entity.Transform; !t.InGroup(group) {
		t.Groups = append(slices.Clone(t.Groups), group)
	}
}

func (e scriptEntity) LeaveGroup(group string) {
	if t := &e.entity.Transform; t.InGroup(group) {
		t.Groups = slices.DeleteFunc(slices.Clone(t.Groups), func(other string) bool { return other == group })
	}
}

// warnOnce warns about something that would otherwise be said on every update.
func (g *game) warnOnce(problem string, e *scene.Entity) {
	if key := e.ID() + problem; !g.warned[key] {
		g.warned[key] = true
		g.logger().Warn(problem, "entity", e)
	}
}

func (e scriptEntity) Parent() (api.Entity, bool) { return e.game.forScripts(e.entity.Parent()) }

func (e scriptEntity) Children() []api.Entity {
	return e.game.all(func(other *scene.Entity) bool { return other.Parent() == e.entity })
}

func (e scriptEntity) Covers() (first, last api.Vec2) {
	area := e.game.coversBeside(e.entity)
	return area.Min, area.Max
}

func (e scriptEntity) Covers3D() (first, last api.Vec3) {
	places := scene.ComponentsOf[scene.Transform3D](e.entity)
	if len(places) == 0 {
		return first, last
	}
	first = places[0].Position
	box, some := scene.Box{Min: first, Max: first}, false
	if b, ok := e.game.bodyOf(e.entity); ok {
		for _, t := range b.things {
			around := e.entity.Beside3D().Mul(t.Solid.Place).Around(t.Around)
			if !some {
				box, some = around, true
			}
			box = box.With(around)
		}
	}
	return box.Min, box.Max
}

func (e scriptEntity) Child(name string) (api.Entity, bool) {
	child := e.game.find(func(other *scene.Entity) bool {
		return other.Name == name && other != e.entity && other.MovesWith(e.entity)
	})
	return e.game.forScripts(child)
}

// forScripts returns an entity as scripts see it, and false if it is nil.
func (g *game) forScripts(e *scene.Entity) (api.Entity, bool) { return scriptEntity{e, g}, e != nil }

// scriptContext is the Context of one script on an entity.
type scriptContext struct {
	scriptEntity
	script string
}

func (c scriptContext) Log(msg string) { c.game.logger().Info(msg, "script", c.script, "entity", c) }

func (c scriptContext) Entity(ref api.EntityRef) (api.Entity, bool) {
	return c.game.forScripts(c.game.Entity(ref.String()))
}

func (c scriptContext) Find(name string) (api.Entity, bool) {
	var found *scene.Entity
	for _, w := range c.game.searched() {
		for _, e := range w.scene.Entities() {
			if e.Name != name {
				continue
			}
			if found != nil {
				c.game.warnOnce(fmt.Sprintf("a script looks for the one %q, but there are several", name), c.entity)
				return c.game.forScripts(found)
			}
			found = e
		}
		if found != nil {
			break // one in the current scene stands in for one in the global scene
		}
	}
	return c.game.forScripts(found)
}

func (c scriptContext) Group(group string) []api.Entity {
	return c.game.all(func(e *scene.Entity) bool { return e.Transform.InGroup(group) })
}

func (c scriptContext) KeyHeld(key api.Key) bool {
	if !key.IsKey() {
		c.game.warnOnce(fmt.Sprintf("there is no key %q", key), c.entity)
	}
	return c.game.holds(key, c.entity)
}

func (c scriptContext) Pointer() api.Pointer { return c.game.pointerFor(c.entity) }

func (c scriptContext) At(position api.Vec2) []api.Entity {
	c.game.arrange()
	at, ok := c.game.toScreen(c.entity, position)
	if !ok {
		return nil
	}
	var found []api.Entity
	for h := range c.game.under(c.game.lens(), at, c.game.pointable) {
		found = append(found, scriptEntity{h.entity, c.game})
	}
	return found
}

func (c scriptContext) OnScreen(place api.Vec3) (api.Vec2, bool) {
	s, ok := c.game.mainSight()
	if !ok {
		return api.Vec2{}, false
	}
	return s.onScreen(place)
}

func (c scriptContext) Ray(at api.Vec2) (api.Ray, bool) {
	s, ok := c.game.mainSight()
	if !ok {
		return api.Ray{}, false
	}
	return s.ray(at), true
}

func (c scriptContext) Hits(ray api.Ray) []api.Hit {
	ray.Way = ray.Way.Unit()
	s, _ := c.game.mainSight()
	if c.game.arrange(); !c.game.in3D || ray.Way == (api.Vec3{}) {
		return nil
	}
	var hits []api.Hit
	for _, h := range c.game.inWorld(ray, s, c.game.order(c.game.lens()), c.game.pointable) {
		hits = append(hits, api.Hit{Entity: scriptEntity{h.entity, c.game}, Place: h.place, Distance: h.distance})
	}
	return hits
}

func (c scriptContext) View() api.View { return c.game.view() }

func (c scriptContext) Convert(position api.Vec2, from, to api.EntityRef) (api.Vec2, bool) {
	return c.game.convert(position, c.game.Entity(from.String()), c.game.Entity(to.String()))
}

func (c scriptContext) Convert3D(place api.Vec3, from, to api.EntityRef) (api.Vec3, bool) {
	return c.game.convert3D(place, from.String(), to.String())
}

func (c scriptContext) Inside(position api.Vec2) (api.Vec2, bool) {
	return c.game.inside(position, c.entity)
}

func (c scriptContext) SelectButton(button api.EntityRef) {
	if err := c.game.selectButton(button.String()); err != nil {
		c.game.warnOnce("nothing selected: "+err.Error(), c.entity)
	}
}

func (c scriptContext) Spawn(template api.TemplateRef, position api.Vec2) api.EntityRef {
	return c.SpawnUnder(api.EntityRef{}, template, position)
}

func (c scriptContext) SpawnUnder(parent api.EntityRef, template api.TemplateRef, position api.Vec2) api.EntityRef {
	return c.spawned(c.game.spawn(parent.String(), template, position))
}

func (c scriptContext) Spawn3D(template api.TemplateRef, place api.Vec3) api.EntityRef {
	return c.SpawnUnder3D(api.EntityRef{}, template, place)
}

func (c scriptContext) SpawnUnder3D(parent api.EntityRef, template api.TemplateRef, place api.Vec3) api.EntityRef {
	return c.spawned(c.game.spawn3D(parent.String(), template, place))
}

func (c scriptContext) spawned(id string, err error) api.EntityRef {
	if err != nil {
		c.game.logger().Error("entity not made", "script", c.script, "entity", c, "error", err)
	}
	return entityRef(id)
}

func (c scriptContext) Destroy(entity api.EntityRef) {
	c.game.wishes.destroy = append(c.game.wishes.destroy, entity.String())
}

func (c scriptContext) SwitchScene(name api.SceneRef) { c.game.wishes.scene = name }

func (c scriptContext) Quit() { c.game.wishes.quit = true }

func (c scriptContext) SaveGame(name string) { c.game.wishes.save = name }

func (c scriptContext) LoadGame(name string) { c.game.wishes.load = name }

func (c scriptContext) HasGame(name string) bool { return c.game.saves.has(name) }

func (c scriptContext) DeleteGame(name string) {
	if err := c.game.saves.delete(name); err != nil {
		c.game.logger().Error("saved game not deleted", "script", c.script, "entity", c, "error", err)
	}
}

func (c scriptContext) StoreValue(name string, v api.Value) {
	if err := c.game.saves.store(name, v); err != nil {
		c.game.warnOnce("value "+name+" not stored: "+err.Error(), c.entity)
	}
}

func (c scriptContext) StoredValue(name string) (api.Value, bool) {
	v, ok, err := c.game.saves.recall(name)
	if err != nil {
		c.game.warnOnce("value "+name+" not read: "+err.Error(), c.entity)
	}
	return v, ok
}

func (c scriptContext) Speed() float64 { return c.game.speed }

func (c scriptContext) SetSpeed(speed float64) { c.game.speed = min(max(speed, 0), mostSpeed) }

func (c scriptContext) Play(path api.SoundRef) { c.PlaySound(api.Sound{File: path, Volume: 1}) }

func (c scriptContext) PlaySound(sound api.Sound) string {
	id, err := c.game.sounds.play(sound, c.world(), c.entity.ID(), c.game.groupVolume(sound.Group))
	if err != nil {
		c.game.warnOnce("sound not played: "+err.Error(), c.entity)
	}
	return id
}

func (c scriptContext) Sound(id string) (api.Sound, bool) {
	v := c.game.sounds.find(id)
	if v == nil {
		return api.Sound{}, false
	}
	return v.sound, true
}

func (c scriptContext) SetSound(id string, sound api.Sound) {
	v := c.game.sounds.find(id)
	if v == nil {
		return
	}
	if err := c.game.sounds.change(v, sound); err != nil {
		c.game.warnOnce("sound not changed: "+err.Error(), c.entity)
	}
}

func (c scriptContext) StopSound(id string) {
	if v := c.game.sounds.find(id); v != nil {
		v.leave()
	}
}

func (c scriptContext) GroupVolume(group string) float64 {
	if v := c.world().groups[group]; v != nil {
		return v.target
	}
	return 1
}

func (c scriptContext) SetGroupVolume(group string, volume, seconds float64) {
	groups := c.world().groups
	if groups[group] == nil {
		groups[group] = &groupVolume{now: 1}
	}
	v := groups[group]
	v.target, v.left = min(max(volume, 0), 1), max(seconds, 0)
}

// world returns the scene that the script runs in.
func (c scriptContext) world() *world {
	if w := c.game.worldOf(c.entity.ID()); w != nil {
		return w
	}
	return c.game.current // the entity is being removed
}

func (c scriptContext) Volume() (sounds, music float64) {
	return c.game.sounds.soundVolume, c.game.sounds.musicVolume
}

func (c scriptContext) SetVolume(sounds, music float64) { c.game.sounds.setVolume(sounds, music) }

// LogValue lets a script be logged by the entity it is on.
func (c scriptContext) LogValue() slog.Value { return slog.AnyValue(c.entity) }
